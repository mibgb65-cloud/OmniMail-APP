package syncer

import (
	"context"
	"net"
	"slices"
	"strings"
	"time"

	"github.com/emersion/go-imap/v2"
	"github.com/emersion/go-imap/v2/imapclient"
	"omnimail/internal/accounts"
	"omnimail/internal/mailfolders/importpath"
	"omnimail/internal/mailproto"
	"omnimail/internal/oauth"
	"omnimail/internal/profilemgr"
)

// ImportLookup 的 UID 来自旧客户端，只有文件夹版本一致且信封匹配时才能沿用。
type ImportLookup struct {
	MessageID, Path string
	UID, Validity   uint32
	FormatOnly      bool
	Alternates      []ImportLocation
}

type ImportLocation struct {
	UID, Validity uint32
}

type importAccount struct {
	id, email, host, username, security string
	port                                int
}

type ImportReader struct {
	listed    time.Time
	owner     importAccount
	cli       *imapclient.Client
	catalog   importCatalog
	reconnect imapReconnectFunc
}

// 只用当前工作空间已连接的同地址邮箱。导入本机归档和手工指定其他目标时不建立连接。
func OpenImportReader(ctx context.Context, sess *profilemgr.Session, tm *oauth.TokenManager, account, address string) *ImportReader {
	if sess == nil || sess.Vault == nil || address == "" || ctx.Err() != nil {
		return nil
	}
	var mode string
	err := sess.DB.QueryRowContext(ctx, `SELECT auth_mode FROM accounts WHERE id=? AND email=? COLLATE NOCASE
 AND protocol='imap' AND status IN ('connected','syncing')`, account, address).Scan(&mode)
	if err != nil || mode == "oauth" && tm == nil {
		return nil
	}
	connectCtx, cancel := context.WithTimeout(ctx, 25*time.Second)
	defer cancel()
	cfg, acc, err := accounts.ResolveEndpointConfig(connectCtx, sess.DB, sess.Vault, tm, account)
	if err != nil || acc.Protocol != "imap" || (acc.Status != "connected" && acc.Status != "syncing") || !strings.EqualFold(acc.Email, address) {
		return nil
	}
	r := &ImportReader{owner: importAccount{account, acc.Email, cfg.ImapHost, cfg.Username, cfg.ImapSecurity, cfg.ImapPort}, reconnect: backfillIMAPDialer(ctx, cfg)}
	cli, err := dialIMAPIfActive(connectCtx, backfillIMAPDialer(connectCtx, cfg))
	if err != nil {
		return nil
	}
	r.cli = cli
	r.listed = time.Now()
	boxes, err := listIMAPFolders(ctx, cli)
	if err != nil {
		r.Close()
		return nil
	}
	r.catalog = newImportCatalog(boxes)
	return r
}

func (r *ImportReader) Close() {
	closeIMAPQuietly(r.cli, true)
	r.cli, r.reconnect = nil, nil
}

// Read 先补正文、附件和内嵌图片，再尝试恢复排版。每封邮件最多交付一次。
func (r *ImportReader) Read(ctx context.Context, refs []ImportLookup, visit func(int, *ImportOriginal)) {
	var content, formatting []int
	paths := make([]string, len(refs))
	for i, ref := range refs {
		if ctx.Err() != nil {
			return
		}
		if ref.MessageID == "" || mailproto.ArchiveMessageID(ref.MessageID) != ref.MessageID || strings.HasSuffix(strings.ToLower(ref.MessageID), "@omnimail.invalid") {
			visit(i, nil)
			continue
		}
		name, missing := r.catalog.match(&pstFolder{path: ref.Path, id: importpath.Role(ref.Path)})
		if len(missing) == 0 {
			paths[i] = name
		}
		if ref.FormatOnly {
			formatting = append(formatting, i)
		} else {
			content = append(content, i)
		}
	}
	versions := make(map[string]uint32)
	// 其他位置只能按对应的目录版本和 UID 匹配，不重复搜索同一个邮件编号。
	refs = slices.Clone(refs)
	for _, indices := range [][]int{content, formatting} {
		for len(indices) > 0 {
			var next []int
			ok := r.readGroup(ctx, refs, indices, paths, versions, func(i int, m *ImportOriginal) {
				ref := &refs[i]
				if m != nil || len(ref.Alternates) == 0 {
					visit(i, m)
					return
				}
				location := ref.Alternates[0]
				ref.Alternates = ref.Alternates[1:]
				ref.UID, ref.Validity = location.UID, location.Validity
				paths[i] = ""
				next = append(next, i)
			})
			if !ok {
				return
			}
			indices = next
		}
	}
}

func (r *ImportReader) examine(ctx context.Context, name string) (*imap.SelectData, error) {
	if r.cli == nil {
		return nil, net.ErrClosed
	}
	cli := r.cli
	selection, err := runIMAPWithTimeout(ctx, cli, imapControlCmdTimeout, "EXAMINE", func() (*imap.SelectData, error) {
		return cli.Select(name, &imap.SelectOptions{ReadOnly: true}).Wait()
	})
	if isConnectionLevelError(err) && r.reopen(ctx) {
		return r.examine(ctx, name)
	}
	return selection, err
}

func (r *ImportReader) readFolder(ctx context.Context, name string, refs []ImportLookup, indices []int, mode lookupMode, visit func(int, *ImportOriginal, uint32)) bool {
	selection, err := r.examine(ctx, name)
	if isConnectionLevelError(err) || ctx.Err() != nil {
		return false
	}
	if err != nil || selection == nil {
		selection = &imap.SelectData{}
	}
	validity := selection.UIDValidity
	for chunk := range slices.Chunk(indices, 64) {
		if ctx.Err() != nil {
			return false
		}
		if validity == 0 || selection.NumMessages == 0 {
			for _, i := range chunk {
				visit(i, nil, validity)
			}
			continue
		}
		if !r.readChunk(ctx, name, validity, refs, chunk, mode, visit) {
			return false
		}
	}
	return true
}

// 目录、信封和原件共用一次重连机会。
func (r *ImportReader) reopen(ctx context.Context) bool {
	if r.reconnect == nil || ctx.Err() != nil {
		return false
	}
	closeIMAPQuietly(r.cli, true)
	cli, err := dialIMAPIfActive(ctx, r.reconnect)
	r.cli, r.reconnect = cli, nil
	return err == nil && cli != nil
}

// 已经核对过的目录若换了版本，不能再沿用旧的信封和 UID。
func (r *ImportReader) retry(ctx context.Context, name string, validity uint32) bool {
	if !r.reopen(ctx) {
		return false
	}
	data, err := r.examine(ctx, name)
	return err == nil && data != nil && data.UIDValidity == validity
}
