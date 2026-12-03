package syncer

import (
	"context"
	"slices"
	"sync/atomic"
	"testing"

	"github.com/emersion/go-imap/v2"
	"github.com/emersion/go-imap/v2/imapserver"

	"omnimail/internal/accounts"
	"omnimail/internal/mailproto"
)

func expungeFixtureHistoryUIDs(dial imapReconnectFunc, uids ...imap.UID) error {
	cli, err := dial()
	if err != nil {
		return err
	}
	defer closeIMAPQuietly(cli, true)
	if _, err := cli.Select("INBOX", nil).Wait(); err != nil {
		return err
	}
	var set imap.UIDSet
	set.AddNum(uids...)
	if err := cli.Store(set, &imap.StoreFlags{Op: imap.StoreFlagsAdd, Flags: []imap.Flag{imap.FlagDeleted}}, nil).Close(); err != nil {
		return err
	}
	return cli.Expunge().Close()
}

func TestIMAPMissingPresenceFallsBackToSameBoundedUIDRange(t *testing.T) {
	var searches, fetches atomic.Int32
	dial := newHistoryIMAP(t, 20, historyIMAPBehavior{
		search: func(_ *imapserver.Conn, criteria *imap.SearchCriteria) error {
			searches.Add(1)
			if len(criteria.UID) != 1 || criteria.UID[0].String() != "3:9" {
				return &imap.Error{Type: imap.StatusResponseTypeNo, Code: imap.ResponseCodeNoPerm}
			}
			return &imap.Error{Type: imap.StatusResponseTypeBad, Text: "fixture rejects SEARCH"}
		},
		fetch: func(_ *imapserver.Conn, w *imapserver.FetchWriter, s imapserver.Session, set imap.NumSet, opts *imap.FetchOptions) error {
			if len(opts.BodySection) == 0 {
				fetches.Add(1)
				if set.String() != "3:9" {
					return &imap.Error{Type: imap.StatusResponseTypeBad, Text: "expected bounded FETCH"}
				}
			}
			return s.Fetch(w, set, opts)
		},
	})
	cli := dialHistoryFixture(t, dial)
	if _, err := cli.Select("INBOX", nil).Wait(); err != nil {
		t.Fatal(err)
	}
	found, err := verifyIMAPUIDs(cli, syncMailboxOptions{Ctx: context.Background()}, []imap.UID{9, 3, 5})
	if err != nil || searches.Load() != 1 || fetches.Load() != 1 || !found.Contains(3) || !found.Contains(9) || found.Contains(10) {
		t.Fatalf("复查不应查询完整邮箱：%v err=%v search=%d fetch=%d", found, err, searches.Load(), fetches.Load())
	}
}

func TestHistoryIMAPMissingBodiesUseOneRangeAndDoNotSkipPresentUIDs(t *testing.T) {
	var searches atomic.Int32
	dial := newHistoryIMAP(t, 12, historyIMAPBehavior{
		search: func(_ *imapserver.Conn, criteria *imap.SearchCriteria) error {
			searches.Add(1)
			if len(criteria.UID) != 1 || criteria.UID[0].String() != "2:8" {
				return &imap.Error{Type: imap.StatusResponseTypeBad, Text: "unexpected SEARCH scope"}
			}
			var present imap.UIDSet
			present.AddNum(5)
			criteria.UID = []imap.UIDSet{present}
			return nil
		},
		fetch: func(_ *imapserver.Conn, _ *imapserver.FetchWriter, _ imapserver.Session, _ imap.NumSet, _ *imap.FetchOptions) error {
			return nil
		},
	})
	cli := dialHistoryFixture(t, dial)
	if _, err := cli.Select("INBOX", nil).Wait(); err != nil {
		t.Fatal(err)
	}
	var skipped []imap.UID
	opts := syncMailboxOptions{Ctx: context.Background(), OnMissingUID: func(uid imap.UID) { skipped = append(skipped, uid) }}
	_, _, err := fetchBatchWithFallback(cli, nil, accounts.EmailAccountDTO{}, mailproto.DiscoveredMailbox{},
		[]imap.UID{8, 5, 2}, &imap.FetchItemBodySection{Peek: true}, opts)
	if err == nil || searches.Load() != 1 || !slices.Equal(skipped, []imap.UID{8, 2}) {
		t.Fatalf("只可跨过已消失的 UID：skipped=%v search=%d err=%v", skipped, searches.Load(), err)
	}
}

func TestIMAPBodyFailureBudgetResetsOnUIDValidityAndExcludesUnsafeErrors(t *testing.T) {
	s := &imapBodyFailures{validity: 1, counts: map[imap.UID]int{5: 2}}
	s.begin(2)
	s.counts = map[imap.UID]int{7: 2}
	opts := syncMailboxOptions{Ctx: context.Background()}
	if s.maySkip(nil, opts, "", 5, errIMAPEmptyBody) {
		t.Fatal("旧 UIDValidity 的失败不能继承")
	}
	for _, err := range []error{context.Canceled, context.DeadlineExceeded, &imap.Error{Type: imap.StatusResponseTypeNo, Code: imap.ResponseCodeNoPerm}} {
		if s.maySkip(nil, opts, "", 7, err) || s.next[7] != 0 {
			t.Fatalf("未确认的邮箱错误不应消耗跳过预算：%v", err)
		}
	}
}
