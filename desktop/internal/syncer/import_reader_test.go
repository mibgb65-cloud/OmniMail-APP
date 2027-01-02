package syncer

import (
	"context"
	"errors"
	"fmt"
	"strings"
	"sync/atomic"
	"testing"
	"time"

	"github.com/emersion/go-imap/v2"
	"github.com/emersion/go-imap/v2/imapclient"
	"github.com/emersion/go-imap/v2/imapserver"
)

func recoveryReader(t *testing.T, dial imapReconnectFunc) *ImportReader {
	t.Helper()
	cli := dialHistoryFixture(t, dial)
	boxes, err := listIMAPFolders(t.Context(), cli)
	if err != nil {
		t.Fatal(err)
	}
	r := &ImportReader{cli: cli, catalog: newImportCatalog(boxes), reconnect: dial}
	t.Cleanup(r.Close)
	return r
}

func recoveryLookup(index int) ImportLookup {
	return ImportLookup{MessageID: fmt.Sprintf("history%d@example.test", index), Path: "INBOX", UID: uint32(index), Validity: 1}
}

func TestImportReaderReconnect(t *testing.T) {
	for _, stage := range []string{"已断开", "信封", "搜索", "原件", "持续断开"} {
		t.Run(stage, func(t *testing.T) {
			var dropped, attempts atomic.Int32
			disconnect := func(c *imapserver.Conn) error { _ = c.NetConn().Close(); return errors.New("连接已断开") }
			dial := newHistoryIMAP(t, 2, historyIMAPBehavior{
				search: func(c *imapserver.Conn, _ *imap.SearchCriteria) error {
					if stage == "搜索" && dropped.Add(1) == 1 {
						return disconnect(c)
					}
					return nil
				},
				fetch: func(c *imapserver.Conn, w *imapserver.FetchWriter, s imapserver.Session, set imap.NumSet, opts *imap.FetchOptions) error {
					if (stage == "信封" && opts.Envelope || stage == "原件" && len(opts.BodySection) > 0) && dropped.Add(1) == 1 || stage == "持续断开" {
						return disconnect(c)
					}
					return s.Fetch(w, set, opts)
				},
			})
			r := recoveryReader(t, func() (*imapclient.Client, error) { attempts.Add(1); return dial() })
			if stage == "已断开" {
				_ = r.cli.Close()
			}
			refs := []ImportLookup{recoveryLookup(1), recoveryLookup(2)}
			if stage == "搜索" {
				refs[0].UID = 0
			}
			received := 0
			r.Read(t.Context(), refs, func(i int, m *ImportOriginal) {
				if m == nil || !strings.Contains(string(m.Raw), refs[i].MessageID) {
					t.Fatal("错误原件", i)
				}
				received++
			})
			want := 2
			if stage == "持续断开" {
				want = 0
			}
			if attempts.Load() != 2 || received != want {
				t.Fatal("重连次数或原件数量错误", attempts.Load(), received)
			}
		})
	}
}

func TestImportReaderStopsDuringDownload(t *testing.T) {
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	deferRelease := make(chan struct{})
	defer close(deferRelease)
	var attempts atomic.Int32
	dial := newHistoryIMAP(t, 2, historyIMAPBehavior{fetch: func(c *imapserver.Conn, w *imapserver.FetchWriter, s imapserver.Session, set imap.NumSet, opts *imap.FetchOptions) error {
		if len(opts.BodySection) > 0 {
			cancel()
			<-deferRelease
			return errors.New("取消读取")
		}
		return s.Fetch(w, set, opts)
	}})
	r := recoveryReader(t, func() (*imapclient.Client, error) { attempts.Add(1); return dial() })
	refs := []ImportLookup{recoveryLookup(1), recoveryLookup(2)}
	started := time.Now()
	r.Read(ctx, refs, func(i int, m *ImportOriginal) {
		if m != nil || i > 0 {
			t.Error("取消后继续读取")
		}
	})
	if ctx.Err() == nil || attempts.Load() != 1 || time.Since(started) > 3*time.Second {
		t.Fatal("取消后重连或等待超时")
	}
}

func TestImportReaderBatchesAndPeeks(t *testing.T) {
	var lookups, downloads, searches atomic.Int32
	dial := newHistoryIMAP(t, 65, historyIMAPBehavior{
		search: func(*imapserver.Conn, *imap.SearchCriteria) error { searches.Add(1); return nil },
		fetch: func(_ *imapserver.Conn, w *imapserver.FetchWriter, s imapserver.Session, set imap.NumSet, opts *imap.FetchOptions) error {
			if opts.Envelope {
				lookups.Add(1)
			} else if len(opts.BodySection) == 1 && opts.BodySection[0].Peek {
				downloads.Add(1)
			} else {
				t.Error("未使用 PEEK")
			}
			return s.Fetch(w, set, opts)
		},
	})
	r := recoveryReader(t, dial)
	refs := make([]ImportLookup, 65)
	for i := range refs {
		refs[i] = recoveryLookup(i + 1)
	}
	for _, bad := range []string{"archive.000@omnimail.invalid", "missing header", "bad\r\nheader@example.test", ""} {
		refs = append(refs, ImportLookup{MessageID: bad, Path: "INBOX"})
	}
	calls := 0
	r.Read(t.Context(), refs, func(i int, m *ImportOriginal) {
		if (m == nil) != (i >= 65) || m != nil && (m.uid != imap.UID(i+1) || m.validity != 1 || m.FolderPath() != "INBOX") {
			t.Fatal("错误原件", i)
		}
		calls++
	})
	if calls != len(refs) || lookups.Load() != 2 || downloads.Load() != 2 || searches.Load() != 0 {
		t.Fatal(calls, lookups.Load(), downloads.Load(), searches.Load())
	}
}

func TestImportReaderExcludesDeletedOrLargeMessages(t *testing.T) {
	r := &ImportReader{}
	ref := recoveryLookup(1)
	for _, env := range []importEnvelope{{message: ref.MessageID, deleted: true, size: 10}, {message: ref.MessageID, size: 100<<20 + 1}, {message: ref.MessageID, size: -1}} {
		msg, err := r.original(t.Context(), ref, "INBOX", 1, map[imap.UID]importEnvelope{1: env})
		if !errors.Is(err, errImportConflict) || msg != nil {
			t.Fatal("不应下载这份原件", err)
		}
	}
}

func TestImportReaderUsesAnotherLocationOnce(t *testing.T) {
	dial := newHistoryIMAP(t, 2, historyIMAPBehavior{search: func(*imapserver.Conn, *imap.SearchCriteria) error {
		t.Error("其他文件夹只能按已知位置查询")
		return nil
	}})
	r := recoveryReader(t, dial)
	refs := []ImportLookup{recoveryLookup(1), recoveryLookup(2)}
	for i := range refs {
		refs[i].Path = "旧文件夹"
		refs[i].UID = 8
		refs[i].Alternates = []ImportLocation{{UID: 5, Validity: 1}, {UID: 1, Validity: 1}}
	}
	var seen [2]int
	r.Read(t.Context(), refs, func(i int, m *ImportOriginal) {
		seen[i]++
		if (m != nil) != (i == 0) || m != nil && m.uid != 1 {
			t.Error("错误的备用位置", i)
		}
	})
	if seen != [2]int{1, 1} || refs[0].UID != 8 || len(refs[1].Alternates) != 2 {
		t.Fatal("重复回调或更改了来源", seen)
	}
}
