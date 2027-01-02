package syncer

import (
	"errors"
	"net"
	"strings"
	"sync/atomic"
	"testing"

	"github.com/emersion/go-imap/v2"
	"github.com/emersion/go-imap/v2/imapclient"
	"github.com/emersion/go-imap/v2/imapserver"
	"github.com/emersion/go-imap/v2/imapserver/imapmemserver"
)

type sharedVersionSession struct {
	imapserver.Session
	disconnect func(string) error
}

func (s sharedVersionSession) Select(name string, opts *imap.SelectOptions) (*imap.SelectData, error) {
	if opts == nil || !opts.ReadOnly {
		return nil, errors.New("禁止写入")
	}
	data, err := s.Session.Select(name, opts)
	if err == nil {
		data.UIDValidity = 1
	}
	return data, err
}
func (s sharedVersionSession) Status(name string, opts *imap.StatusOptions) (*imap.StatusData, error) {
	if err := s.disconnect("目录状态"); err != nil {
		return nil, err
	}
	data, err := s.Session.Status(name, opts)
	if err == nil {
		data.UIDValidity = 1
	}
	return data, err
}

func (s sharedVersionSession) Fetch(w *imapserver.FetchWriter, set imap.NumSet, opts *imap.FetchOptions) error {
	if opts.Envelope {
		if err := s.disconnect("跨目录信封"); err != nil {
			return err
		}
	}
	return s.Session.Fetch(w, set, opts)
}

func TestImportReaderSharedFolderVersion(t *testing.T) {
	for _, stage := range []string{"唯一结果", "多份副本", "目录状态", "跨目录信封", "持续断开", "重连失败"} {
		t.Run(stage, func(t *testing.T) {
			duplicate := stage == "多份副本"
			mem := imapmemserver.New()
			user := imapmemserver.NewUser("qq", "pass")
			for _, name := range []string{"INBOX", "客户", "项目"} {
				if err := user.Create(name, nil); err != nil {
					t.Fatal(err)
				}
				if name == "INBOX" {
					continue
				}
				mid := "history1@example.test"
				if name == "项目" && !duplicate {
					mid = "other@example.test"
				}
				raw := "From: sender@example.test\r\nMessage-ID: <" + mid + ">\r\nSubject: Test\r\n\r\nBody"
				if _, err := user.Append(name, strings.NewReader(raw), &imap.AppendOptions{}); err != nil {
					t.Fatal(err)
				}
			}
			mem.AddUser(user)
			var drops, attempts atomic.Int32
			srv := imapserver.New(&imapserver.Options{Caps: imap.CapSet{imap.CapIMAP4rev1: {}}, InsecureAuth: true, NewSession: func(c *imapserver.Conn) (imapserver.Session, *imapserver.GreetingData, error) {
				return sharedVersionSession{mem.NewSession(), func(phase string) error {
					if stage == "持续断开" || (phase == stage || stage == "重连失败") && drops.Add(1) == 1 {
						_ = c.NetConn().Close()
						return errors.New("连接已断开")
					}
					return nil
				}}, nil, nil
			}})
			ln, err := net.Listen("tcp4", "127.0.0.1:0")
			if err != nil {
				t.Fatal(err)
			}
			t.Cleanup(func() { _ = ln.Close(); _ = srv.Close() })
			go func() { _ = srv.Serve(ln) }()
			r := recoveryReader(t, func() (*imapclient.Client, error) {
				if attempts.Add(1) > 1 && stage == "重连失败" {
					return nil, errors.New("邮箱连接不可用")
				}
				return dialFixtureIMAP(ln.Addr().String())
			})
			count := 0
			r.Read(t.Context(), []ImportLookup{recoveryLookup(1)}, func(i int, m *ImportOriginal) {
				if (m == nil) != duplicate || m != nil && m.FolderPath() != "客户" {
					t.Fatal("同版本目录中的编号归属错误", duplicate)
				}
				count++
			})
			want, dials := 1, int32(2)
			switch stage {
			case "唯一结果", "多份副本":
				dials = 1
			case "持续断开", "重连失败":
				want = 0
			}
			if count != want || attempts.Load() != dials {
				t.Fatal("回调或连接次数错误", count, attempts.Load())
			}
		})
	}
}

func TestImportReaderBatchFallbackAndPriority(t *testing.T) {
	var rejected atomic.Int32
	dial := newHistoryIMAP(t, 3, historyIMAPBehavior{fetch: func(_ *imapserver.Conn, w *imapserver.FetchWriter, s imapserver.Session, set imap.NumSet, opts *imap.FetchOptions) error {
		if ids, ok := set.(imap.UIDSet); ok && len(opts.BodySection) > 0 {
			if keys, ok := ids.Nums(); ok && len(keys) > 1 {
				rejected.Add(1)
				return &imap.Error{Type: imap.StatusResponseTypeNo, Text: "单次只能读取一封"}
			}
		}
		return s.Fetch(w, set, opts)
	}})
	r := recoveryReader(t, dial)
	refs := []ImportLookup{recoveryLookup(1), recoveryLookup(2), recoveryLookup(3)}
	refs[0].FormatOnly = true
	var calls int
	r.Read(t.Context(), refs, func(i int, m *ImportOriginal) {
		if m == nil || i != (calls+1)%3 || m.uid != imap.UID(i+1) {
			t.Fatal("正文或附件优先级错误", i, calls)
		}
		calls++
	})
	if calls != 3 || rejected.Load() != 1 {
		t.Fatal(calls, rejected.Load())
	}
}
