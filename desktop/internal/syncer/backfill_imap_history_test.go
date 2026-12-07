package syncer

import (
	"errors"
	"slices"
	"sync/atomic"
	"testing"

	"github.com/emersion/go-imap/v2"
	"github.com/emersion/go-imap/v2/imapclient"
	"github.com/emersion/go-imap/v2/imapserver"
)

func TestBackfillQQVisibleUIDFloorAvoidsInvalidRange(t *testing.T) {
	var searches atomic.Int32
	dial := newHistoryIMAP(t, 4, historyIMAPBehavior{search: func(*imapserver.Conn, *imap.SearchCriteria) error {
		searches.Add(1)
		return &imap.Error{Type: imap.StatusResponseTypeBad, Text: "invalid UID range"}
	}})
	cli := dialHistoryFixture(t, dial)
	if _, err := cli.Select("INBOX", nil).Wait(); err != nil {
		t.Fatal(err)
	}
	var deleted imap.UIDSet
	deleted.AddRange(1, 2)
	if err := cli.Store(deleted, &imap.StoreFlags{Op: imap.StoreFlagsAdd, Flags: []imap.Flag{imap.FlagDeleted}}, nil).Close(); err != nil {
		t.Fatal(err)
	}
	if err := cli.Expunge().Close(); err != nil {
		t.Fatal(err)
	}
	sess, mb := newHistorySession(t, 3, 4)
	var step backfillStep
	if err := runHistoryFixture(sess, mb, cli, dial, nil, step.merge); err != nil {
		t.Fatal(err)
	}
	got := readHistoryMailbox(t, sess, mb.ID)
	if searches.Load() != 0 || !got.Exhausted || got.OldestUID != 3 || got.TotalCount != 2 ||
		step.created != 0 || !step.advanced || !slices.Equal(step.folders, []string{"inbox"}) {
		t.Fatalf("可见 UID 已穷尽但未正确收敛：%+v，分片=%+v，搜索=%d", got, step, searches.Load())
	}
}

func TestBackfillIMAPSequenceFallbackAfterSearchDropAndUIDRejection(t *testing.T) {
	var dropped atomic.Bool
	var seqReads atomic.Int32
	dial := newHistoryIMAP(t, 8, historyIMAPBehavior{
		search: func(c *imapserver.Conn, _ *imap.SearchCriteria) error {
			if dropped.CompareAndSwap(false, true) {
				_ = c.NetConn().Close()
			}
			return &imap.Error{Type: imap.StatusResponseTypeBad, Text: "invalid UID range"}
		},
		fetch: func(_ *imapserver.Conn, w *imapserver.FetchWriter, s imapserver.Session, set imap.NumSet, opts *imap.FetchOptions) error {
			if seq, ok := set.(imap.SeqSet); ok && seq.Contains(8) {
				seqReads.Add(1)
			}
			if _, ok := set.(imap.UIDSet); ok && !opts.RFC822Size && len(opts.BodySection) == 0 {
				return &imap.Error{Type: imap.StatusResponseTypeBad, Text: "invalid UID range"}
			}
			return s.Fetch(w, set, opts)
		},
	})
	sess, mb := newHistorySession(t, 8, 8)
	var step backfillStep
	if err := runHistoryFixture(sess, mb, dialHistoryFixture(t, dial), dial, nil, step.merge); err != nil {
		t.Fatal(err)
	}
	got := readHistoryMailbox(t, sess, mb.ID)
	if !dropped.Load() || seqReads.Load() != 1 || step.created != 7 || !got.Exhausted || got.OldestUID != 1 {
		t.Fatalf("序号降级结果不正确：%+v，分片=%+v，序号查询=%d", got, step, seqReads.Load())
	}
}

func TestBackfillIMAPPartialSingleFetchRetainsContiguousCheckpoint(t *testing.T) {
	var singles atomic.Int32
	var dialCount atomic.Int32
	dial := newHistoryIMAP(t, 5, historyIMAPBehavior{fetch: func(c *imapserver.Conn, w *imapserver.FetchWriter,
		s imapserver.Session, set imap.NumSet, opts *imap.FetchOptions) error {
		if uids, ok := set.(imap.UIDSet); ok && len(opts.BodySection) > 0 {
			if len(uids) != 1 || uids[0].Start != uids[0].Stop {
				return &imap.Error{Type: imap.StatusResponseTypeBad, Text: "batch not supported"}
			}
			singles.Add(1)
			if uids.Contains(3) {
				_ = c.NetConn().Close()
				return errors.New("fixture disconnected")
			}
		}
		return s.Fetch(w, set, opts)
	}})
	limitedDial := func() (*imapclient.Client, error) {
		if dialCount.Add(1) > 2 {
			return nil, errors.New("fixture reconnect failed")
		}
		return dial()
	}
	sess, mb := newHistorySession(t, 5, 5)
	var step backfillStep
	err := runHistoryFixture(sess, mb, dialHistoryFixture(t, limitedDial), limitedDial, routeHistoryToArchive{}, step.merge)
	got := readHistoryMailbox(t, sess, mb.ID)
	if err == nil || got.OldestUID != 4 || got.Exhausted || got.LastUID != 99 || singles.Load() != 2 ||
		step.created != 1 || !step.advanced || !slices.Equal(step.folders, []string{"archive", "inbox"}) {
		t.Fatalf("中途断连越过未尝试 UID：%+v，分片=%+v，单封请求=%d，err=%v", got, step, singles.Load(), err)
	}
}

func TestBackfillIMAPSizeDropReselectsAndReportsEachChunk(t *testing.T) {
	var dropped atomic.Bool
	dial := newHistoryIMAP(t, 28, historyIMAPBehavior{fetch: func(c *imapserver.Conn, w *imapserver.FetchWriter,
		s imapserver.Session, set imap.NumSet, opts *imap.FetchOptions) error {
		if opts.RFC822Size && len(opts.BodySection) == 0 && dropped.CompareAndSwap(false, true) {
			_ = c.NetConn().Close()
			return errors.New("fixture size fetch disconnected")
		}
		return s.Fetch(w, set, opts)
	}})
	sess, mb := newHistorySession(t, 28, 28)
	var creates []int
	var oldest []uint32
	if err := runHistoryFixture(sess, mb, dialHistoryFixture(t, dial), dial, nil, func(step backfillStep) {
		creates = append(creates, step.created)
		oldest = append(oldest, readHistoryMailbox(t, sess, mb.ID).OldestUID)
	}); err != nil {
		t.Fatal(err)
	}
	if !dropped.Load() || !slices.Equal(creates, []int{25, 2}) || !slices.Equal(oldest, []uint32{3, 1}) ||
		!readHistoryMailbox(t, sess, mb.ID).Exhausted {
		t.Fatalf("预取重连/分片检查点错误，新增 %v，低水位 %v", creates, oldest)
	}
}

func TestBackfillIMAPShortBodyDoesNotMarkUnstoredUIDExhausted(t *testing.T) {
	dial := newHistoryIMAP(t, 5, historyIMAPBehavior{fetch: func(_ *imapserver.Conn, w *imapserver.FetchWriter,
		s imapserver.Session, set imap.NumSet, opts *imap.FetchOptions) error {
		if uids, ok := set.(imap.UIDSet); ok && len(opts.BodySection) > 0 && uids.Contains(3) {
			var short imap.UIDSet
			for _, uid := range []imap.UID{1, 2, 4} {
				if uids.Contains(uid) {
					short.AddNum(uid)
				}
			}
			if len(short) == 0 {
				return nil
			}
			return s.Fetch(w, short, opts)
		}
		return s.Fetch(w, set, opts)
	}})
	sess, mb := newHistorySession(t, 5, 5)
	var step backfillStep
	err := runHistoryFixture(sess, mb, dialHistoryFixture(t, dial), dial, nil, step.merge)
	got := readHistoryMailbox(t, sess, mb.ID)
	if err == nil || got.OldestUID != 4 || got.Exhausted || step.created != 1 {
		t.Fatalf("服务端仍有 UID 时不应因正文短返回越界：%+v，分片=%+v，err=%v", got, step, err)
	}
}

func TestBackfillIMAPWithoutCheckpointDoesNotUseSparseLocalMinimum(t *testing.T) {
	dial := newHistoryIMAP(t, 4, historyIMAPBehavior{})
	sess, mb := newHistorySession(t, 0, 4)
	mustHistoryExec(t, sess.DB, `INSERT INTO threads(id,account_id,subject,last_msg_at) VALUES ('t1','acc-qq','Sparse',1)`)
	mustHistoryExec(t, sess.DB, `INSERT INTO messages(id,account_id,thread_id,remote_mailbox_id,remote_uid,folder,sender_email,subject,sent_at,received_at)
		VALUES ('existing','acc-qq','t1',?,1,'inbox','synthetic@example.test','existing',1,1)`, mb.ID)
	var step backfillStep
	if err := runHistoryFixture(sess, mb, dialHistoryFixture(t, dial), dial, nil, step.merge); err != nil {
		t.Fatal(err)
	}
	if step.created != 3 || !readHistoryMailbox(t, sess, mb.ID).Exhausted {
		t.Fatalf("定向回填留下的低 UID 不等于连续检查点：%+v", step)
	}
}
