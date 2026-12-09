package chatview

import (
	"context"
	"database/sql"
	"errors"
	"slices"
	"strings"
	"testing"
	"time"
)

func TestDigestBackfillKeysetAndByteBudget(t *testing.T) {
	db := newPagingTestDB(t)
	// 跨账户/文件夹的同秒邮件，不能依赖时间索引中隐含的 ID 排列。
	execPagingSQL(t, db, `INSERT INTO messages
		(id,account_id,thread_id,folder,sender_email,body_html_sanitized,received_at,sent_at)
		VALUES ('e','a','thread','inbox','alice@example.test',CAST(zeroblob(?) AS TEXT),10,9),
		       ('d','a','thread','archive','alice@example.test','',10,9),
		       ('c','a','thread','inbox','alice@example.test',CAST(zeroblob(?) AS TEXT),10,9),
		       ('b','a','thread','archive','alice@example.test',CAST(zeroblob(?) AS TEXT),10,9),
		       ('a','a','thread','inbox','alice@example.test','<p>旧消息</p>',10,8)`,
		digestBatchBytes+1, digestBatchBytes/2, digestBatchBytes/2)
	var all []string
	var before *digestKey
	for batch := 0; batch < 4; batch++ {
		snapshots, err := readDigestSnapshots(t.Context(), db, 10, before)
		if err != nil {
			t.Fatal(err)
		}
		if len(snapshots) == 0 {
			break
		}
		size := 0
		for _, s := range snapshots {
			all = append(all, s.id)
			size += len(s.text) + len(s.html) + len(s.snippet) + len(s.sender) + len(s.headers)
		}
		if (batch == 0 && (len(snapshots) != 1 || snapshots[0].id != "e" || size <= digestBatchBytes)) ||
			(batch != 0 && size > digestBatchBytes) {
			t.Fatalf("批 %d 未按预算分割：%d 字节，%d 条", batch, size, len(snapshots))
		}
		before = &snapshots[len(snapshots)-1].key
	}
	if !slices.Equal(all, []string{"e", "d", "c", "b", "a"}) {
		t.Fatalf("键集推进跳过或重复了消息：%v", all)
	}
	query, args := digestCandidatesSQL(&digestKey{receivedAt: 10, sentAt: 9, id: "c"}, 10)
	plan := explainChatQuery(t, db, query, args...)
	if !strings.Contains(plan, "SEARCH r USING COVERING INDEX idx_msg_chat_recent") {
		t.Fatalf("有游标时应按范围定位，不应从最新侧重新扫描：%s", plan)
	}
}

func TestDigestBackfillRetriesSameCursorOnSQLiteBusy(t *testing.T) {
	db := newPagingTestDB(t)
	path := ""
	if err := db.QueryRow(`SELECT file FROM pragma_database_list WHERE name='main'`).Scan(&path); err != nil {
		t.Fatal(err)
	}
	other, err := sql.Open("sqlite", path+"?_pragma=busy_timeout(0)")
	if err != nil {
		t.Fatal(err)
	}
	defer other.Close()
	tx, err := db.Begin()
	if err != nil {
		t.Fatal(err)
	}
	defer tx.Rollback()
	_, busy := other.Exec(`UPDATE accounts SET status='busy'`)
	if !isDigestLockBusy(busy) {
		t.Fatalf("未得到可重试的 SQLite 锁错误：%v", busy)
	}
	anchor := &digestKey{receivedAt: 10, sentAt: 9, id: "anchor"}
	var delays []time.Duration
	calls := 0
	runDigestBackfill(t.Context(), func(before *digestKey) (*digestKey, bool, error) {
		calls++
		if calls == 1 {
			return anchor, false, nil
		}
		if before != anchor {
			t.Fatal("重试跳过了尚未提交的游标")
		}
		if calls <= 4 {
			return nil, false, busy
		}
		return nil, false, nil
	}, digestRetryDelays[:], func(_ context.Context, delay time.Duration) bool {
		delays = append(delays, delay)
		return true
	})
	if !slices.Equal(delays, []time.Duration{300 * time.Millisecond, 150 * time.Millisecond, 2 * time.Second, 5 * time.Second, 15 * time.Second}) ||
		calls != 5 || isDigestLockBusy(context.Canceled) || isDigestLockBusy(errors.New("not sqlite")) {
		t.Fatalf("退避行为异常：调用 %d，延迟 %v", calls, delays)
	}
}

func TestDigestBackfillRescansAfterConcurrentChanges(t *testing.T) {
	anchor := &digestKey{id: "changed"}
	var seen []*digestKey
	runDigestBackfill(t.Context(), func(before *digestKey) (*digestKey, bool, error) {
		seen = append(seen, before)
		if before == nil {
			return anchor, true, nil
		}
		return nil, false, nil
	}, nil, func(context.Context, time.Duration) bool { return true })
	if !slices.Equal(seen, []*digestKey{nil, anchor, nil, anchor}) {
		t.Fatalf("并发失效应从最新端补扫一次：%v", seen)
	}
}

func TestDigestBackfillPreservesFreshWritesAndDeletes(t *testing.T) {
	db := newPagingTestDB(t)
	execPagingSQL(t, db, `INSERT INTO messages (id,account_id,thread_id,folder,body_text,sent_at,received_at)
		VALUES ('keep','a','thread','inbox','正文',2,2),('removed','a','thread','inbox','旧正文',1,1),
		       ('replaced','a','thread','inbox','旧正文',1,1)`)
	snapshots, err := readDigestSnapshots(t.Context(), db, 10, nil)
	if err != nil || len(snapshots) != 3 {
		t.Fatalf("读取快照失败：%d，%v", len(snapshots), err)
	}
	execPagingSQL(t, db, `INSERT INTO message_chat_digest(message_id,chat_preview) VALUES ('keep','入库摘要');
		DELETE FROM messages WHERE id IN ('removed','replaced');
		INSERT INTO messages (id,account_id,thread_id,folder,body_text,sent_at,received_at)
			VALUES ('replaced','a','thread','inbox','重新创建的正文',1,1)`)
	if n, err := writeDigestSnapshots(t.Context(), db, snapshots); err != nil || n != 0 {
		t.Fatalf("回填不应覆盖新摘要或复活旧数据：%d，%v", n, err)
	}
	var n int
	if err := db.QueryRow(`SELECT COUNT(*) FROM message_chat_digest WHERE message_id='keep' AND chat_preview='入库摘要'`).
		Scan(&n); err != nil || n != 1 {
		t.Fatalf("入库摘要未保留：%d，%v", n, err)
	}
}

func TestDigestBackfillSingleFlight(t *testing.T) {
	db := newPagingTestDB(t)
	ctx, cancel := context.WithCancel(t.Context())
	defer cancel()
	StartDigestBackfill(ctx, db)
	if _, ok := runningDigests.Load(db); !ok {
		t.Fatal("未注册回填任务")
	}
	alreadyCanceled, stop := context.WithCancel(ctx)
	stop()
	StartDigestBackfill(alreadyCanceled, db)
	if _, ok := runningDigests.Load(db); !ok {
		t.Fatal("重复启动不应清除仍在运行的任务")
	}
	cancel()
	for until := time.Now().Add(2 * time.Second); time.Now().Before(until); {
		if _, ok := runningDigests.Load(db); !ok {
			return
		}
		time.Sleep(5 * time.Millisecond)
	}
	t.Fatal("回填任务在空间取消后未释放单飞标记")
}
