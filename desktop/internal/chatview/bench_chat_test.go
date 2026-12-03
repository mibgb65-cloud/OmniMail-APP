package chatview

import (
	"database/sql"
	"reflect"
	"slices"
	"sync/atomic"
	"testing"

	"omnimail/internal/search"
)

func BenchmarkChatDisk10K(b *testing.B) {
	path := newChatBenchmarkDB(b, true)
	restoreIndexes := suspendBenchV16Indexes(b, path)
	oldDB, oldCounter := openChatBenchmarkDB(b, path, true)
	defer oldDB.Close()
	assertChatBenchFixture(b, oldDB)
	oldList := benchResult(b, func() (any, error) { return legacyBenchList(oldDB) })
	oldDetail := benchResult(b, func() (any, error) { return legacyBenchDetail(oldDB) }).(ChatConversationDetailDTO)
	oldUnread := benchResult(b, func() (any, error) { return legacyBenchUnread(oldDB) }).([]string)
	oldCounts := benchResult(b, func() (any, error) { return legacyBenchCounts(oldDB) })
	for _, tc := range []struct {
		name string
		run  func() (any, error)
	}{
		{"List_old", func() (any, error) { return legacyBenchList(oldDB) }},
		{"Detail_old", func() (any, error) { return legacyBenchDetail(oldDB) }},
		{"Unread_old", func() (any, error) { return legacyBenchUnread(oldDB) }},
		{"Counts_old", func() (any, error) { return legacyBenchCounts(oldDB) }},
	} {
		b.Run(tc.name, func(b *testing.B) { runChatBenchmark(b, oldCounter, tc.run) })
	}
	if err := oldDB.Close(); err != nil {
		b.Fatal(err)
	}
	restoreIndexes()
	db, counter := openChatBenchmarkDB(b, path, false)
	defer db.Close()
	assertChatBenchFixture(b, db)
	list := func() (any, error) { return ListConversations(db, ChatConversationQuery{Tab: "direct"}) }
	counts := func() (any, error) { return search.GetFolderCounts(db, "") }
	detail := func() (any, error) { return GetConversationDetail(db, benchPeer, nil, true) }
	unread := func() (any, error) { return CollectUnreadMailIDs(db, benchPeer, nil) }
	if !reflect.DeepEqual(oldList, benchResult(b, list)) || !reflect.DeepEqual(oldCounts, benchResult(b, counts)) {
		b.Fatal("基准夹具上的新旧默认列表或目录计数不等价")
	}
	first := benchResult(b, detail).(ChatConversationDetailDTO)
	page := assertChatBenchPaging(b, db, oldDetail, first)
	newUnread := benchResult(b, unread).([]string)
	expectedUnread := append(slices.Clone(oldUnread), "mail-09900")
	if !slices.Equal(slices.Sorted(slices.Values(newUnread)), slices.Sorted(slices.Values(expectedUnread))) {
		b.Fatalf("基准夹具应包含一份只由新路径返回的归档未读副本：旧 %d，新 %d", len(oldUnread), len(newUnread))
	}
	for _, tc := range []struct {
		name string
		run  func() (any, error)
	}{
		{"List_new", list},
		{"Detail_new", detail},
		{"Page_older_new", func() (any, error) { return GetConversationPage(db, page, true) }},
		{"HTML_new", func() (any, error) { return GetBubbleHTML(db, "mail-09995", true) }},
		{"Unread_new", unread},
		{"Counts_new", counts},
	} {
		b.Run(tc.name, func(b *testing.B) { runChatBenchmark(b, counter, tc.run) })
	}
}

func assertChatBenchFixture(b *testing.B, db *sql.DB) {
	b.Helper()
	var accounts, mails, longMails int
	err := db.QueryRow(`SELECT (SELECT COUNT(*) FROM accounts), (SELECT COUNT(*) FROM messages),
		(SELECT COUNT(*) FROM (SELECT body_html_sanitized FROM messages WHERE folder NOT IN ('drafts','trash','spam')
			ORDER BY received_at DESC,sent_at DESC,rowid DESC LIMIT 1500) WHERE length(CAST(body_html_sanitized AS BLOB))=65536)`).
		Scan(&accounts, &mails, &longMails)
	if err != nil || accounts != 30 || mails != benchMailCount || longMails != benchLongCount {
		b.Fatalf("夹具账户 %d、邮件 %d、最新 64 KiB HTML %d：%v", accounts, mails, longMails, err)
	}
}

func assertChatBenchPaging(b *testing.B, db *sql.DB, old, first ChatConversationDetailDTO) ChatConversationPageQuery {
	b.Helper()
	if len(old.Messages) != benchConversationCount || first.TotalMessageCount != benchConversationCount ||
		len(first.Messages) != 50 || !first.HasMoreOlder || first.NextBeforeCursor == "" {
		b.Fatalf("分页夹具不符：旧全量 %d、新总数 %d、新首屏 %d", len(old.Messages), first.TotalMessageCount, len(first.Messages))
	}
	htmlCount := 0
	for i, m := range first.Messages {
		if prev := old.Messages[len(old.Messages)-50+i]; m.ID != prev.ID || m.OutboxJobID != prev.OutboxJobID {
			b.Fatalf("首屏与旧详情末尾第 %d 条邮件或发件任务不一致", i)
		}
		if m.BodyHTML != "" {
			htmlCount++
			if !m.PreferRichHTML || m.BodyHTML != old.Messages[len(old.Messages)-50+i].BodyHTML {
				b.Fatalf("首屏第 %d 条 HTML 与旧详情不一致", i)
			}
		}
	}
	if htmlCount != 5 {
		b.Fatalf("首屏应内联 5 条富 HTML，实际 %d", htmlCount)
	}
	query := ChatConversationPageQuery{PeerKey: benchPeer, BeforeCursor: first.NextBeforeCursor}
	older, err := GetConversationPage(db, query, true)
	if err != nil || len(older.Messages) != 30 || !older.HasMoreOlder || older.TotalMessageCount != benchConversationCount {
		b.Fatalf("向前翻页不符：%d 条、共 %d 条：%v", len(older.Messages), older.TotalMessageCount, err)
	}
	for i, m := range older.Messages {
		if m.ID != old.Messages[len(old.Messages)-80+i].ID || m.BodyHTML != "" {
			b.Fatalf("旧详情与翻页第 %d 条邮件不一致", i)
		}
	}
	return query
}

func BenchmarkListConversationsMissingDigest(b *testing.B) {
	b.StopTimer()
	db, counter := openChatBenchmarkDB(b, newChatBenchmarkDB(b, false), false)
	defer db.Close()
	runChatBenchmark(b, counter, func() (any, error) {
		return ListConversations(db, ChatConversationQuery{Tab: "direct"})
	})
}

func runChatBenchmark(b *testing.B, counter *atomic.Int64, run func() (any, error)) {
	b.StopTimer()
	benchResult(b, run)
	counter.Store(0)
	b.ReportAllocs()
	b.ResetTimer()
	b.StartTimer()
	for b.Loop() {
		benchResult(b, run)
	}
	b.StopTimer()
	b.ReportMetric(float64(counter.Load())/float64(b.N), "SQL/op")
}

func benchResult(b *testing.B, run func() (any, error)) any {
	value, err := run()
	if err != nil {
		b.Fatal(err)
	}
	return value
}
