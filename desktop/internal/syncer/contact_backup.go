package syncer

import (
	"context"
	"slices"
	"time"

	"github.com/emersion/go-imap/v2"
	"github.com/emersion/go-imap/v2/imapclient"
	"omnimail/internal/apperr"
	"omnimail/internal/contacts/backup"
	"omnimail/internal/oauth"
	"omnimail/internal/profilemgr"
)

var backupReadError = apperr.New(apperr.CodeInvalidInput, "无法读取这份备份，请刷新后重新选择")
var backupWriteError = apperr.New(apperr.CodeNetworkOffline, "邮箱未确认保存，请检查备份列表和文件夹权限")

type ContactBackup struct {
	UID      uint32 `json:"uid"`
	Validity uint32 `json:"validity"`
	SavedAt  int64  `json:"savedAt"`
}

// IMAP 操作与文件夹管理共用账号连接、代理、互斥和会话取消。
func SaveContacts(sess *profilemgr.Session, tm *oauth.TokenManager, account string, data []byte) error {
	if len(data) == 0 || len(data) > backup.MaxEncrypted {
		return backupWriteError
	}
	return withFolderClient(sess, tm, account, func(ctx context.Context, c *imapclient.Client) error {
		return runIMAPActionWithTimeout(ctx, c, 40*time.Second, "APPEND", func() error { return appendBackup(c, data) })
	})
}

func appendBackup(c *imapclient.Client, data []byte) error {
	dirs, err := c.List("", backupFolder, nil).Collect()
	if err != nil {
		return backupWriteError
	}
	if len(dirs) == 0 {
		if err = c.Create(backupFolder, nil).Wait(); err != nil {
			return backupWriteError
		}
	}
	return appendContactMessage(c, backupFolder, contactMessage(data))
}

func appendContactMessage(c *imapclient.Client, folder string, raw []byte) error {
	cmd := c.Append(folder, int64(len(raw)), &imap.AppendOptions{Flags: []imap.Flag{imap.FlagSeen}})
	_, err := cmd.Write(raw)
	if closeErr := cmd.Close(); err != nil || closeErr != nil {
		return backupWriteError
	}
	if _, err = cmd.Wait(); err != nil {
		return backupWriteError
	}
	return nil
}

func ContactBackups(sess *profilemgr.Session, tm *oauth.TokenManager, account string) ([]ContactBackup, error) {
	var out []ContactBackup
	err := withFolderClient(sess, tm, account, func(ctx context.Context, c *imapclient.Client) error {
		var err error
		out, err = runIMAPWithTimeout(ctx, c, imapControlCmdTimeout, "SEARCH", func() ([]ContactBackup, error) { return listBackups(c) })
		return err
	})
	return out, err
}

func listBackups(c *imapclient.Client) ([]ContactBackup, error) {
	dirs, err := c.List("", backupFolder, nil).Collect()
	if err != nil {
		return nil, backupReadError
	}
	if len(dirs) == 0 {
		return []ContactBackup{}, nil
	}
	box, err := c.Select(backupFolder, &imap.SelectOptions{ReadOnly: true}).Wait()
	if err != nil {
		return nil, backupReadError
	}
	match, err := c.UIDSearch(&imap.SearchCriteria{Header: []imap.SearchCriteriaHeaderField{{Key: backupHeader, Value: backupMarker}}, NotFlag: []imap.Flag{imap.FlagDeleted}}, nil).Wait()
	if err != nil {
		return nil, backupReadError
	}
	uids := match.AllUIDs()
	if len(uids) == 0 {
		return []ContactBackup{}, nil
	}
	slices.Sort(uids)
	uids = uids[max(0, len(uids)-20):]
	msgs, err := c.Fetch(imap.UIDSetNum(uids...), &imap.FetchOptions{UID: true, InternalDate: true, RFC822Size: true}).Collect()
	if err != nil {
		return nil, backupReadError
	}
	var result []ContactBackup
	for _, msg := range msgs {
		if msg.UID != 0 && slices.Contains(uids, msg.UID) && msg.RFC822Size > 0 && msg.RFC822Size <= maxBackupMail {
			result = append(result, ContactBackup{uint32(msg.UID), box.UIDValidity, msg.InternalDate.UnixMilli()})
		}
	}
	slices.SortFunc(result, func(a, b ContactBackup) int {
		if a.UID > b.UID {
			return -1
		}
		if a.UID < b.UID {
			return 1
		}
		return 0
	})
	return result, nil
}

func LoadContacts(sess *profilemgr.Session, tm *oauth.TokenManager, account string, version ContactBackup) ([]byte, error) {
	var data []byte
	err := withFolderClient(sess, tm, account, func(ctx context.Context, c *imapclient.Client) error {
		var err error
		data, err = runIMAPWithTimeout(ctx, c, 40*time.Second, "FETCH", func() ([]byte, error) { return readBackup(c, version) })
		return err
	})
	return data, err
}

func readBackup(c *imapclient.Client, v ContactBackup) ([]byte, error) {
	box, err := c.Select(backupFolder, &imap.SelectOptions{ReadOnly: true}).Wait()
	if err != nil || v.UID == 0 || v.Validity != box.UIDValidity {
		return nil, backupReadError
	}
	return readContactMessage(c, v.UID, backupMarker)
}

func readContactMessage(c *imapclient.Client, uid uint32, marker string) ([]byte, error) {
	part := &imap.FetchItemBodySection{Peek: true, Partial: &imap.SectionPartial{Size: maxBackupMail + 1}}
	options := &imap.FetchOptions{UID: true, RFC822Size: true, BodySection: []*imap.FetchItemBodySection{part}}
	msgs, err := c.Fetch(imap.UIDSetNum(imap.UID(uid)), options).Collect()
	if err != nil || len(msgs) != 1 || uint32(msgs[0].UID) != uid || msgs[0].RFC822Size > maxBackupMail {
		return nil, backupReadError
	}
	raw := msgs[0].FindBodySection(part)
	if int64(len(raw)) != msgs[0].RFC822Size {
		return nil, backupReadError
	}
	return readContactEnvelope(raw, marker)
}
