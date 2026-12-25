package syncer

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/emersion/go-imap/v2"
	"github.com/emersion/go-imap/v2/imapserver"

	"omnimail/internal/events"
)

func TestDownloadSamplesIncompleteLiteralAndStopsOnCancel(t *testing.T) {
	dial := newHistoryIMAP(t, 2, historyIMAPBehavior{fetch: func(c *imapserver.Conn, w *imapserver.FetchWriter, s imapserver.Session, set imap.NumSet, opts *imap.FetchOptions) error {
		if len(opts.BodySection) == 0 {
			return s.Fetch(w, set, opts)
		}
		msg := w.CreateMessage(1)
		msg.WriteUID(1)
		literal := msg.WriteBodySection(opts.BodySection[0], 65536)
		if _, err := literal.Write(make([]byte, 32768)); err != nil {
			return err
		}
		conn := c.NetConn()
		_ = conn.SetReadDeadline(time.Now().Add(5 * time.Second))
		_, err := conn.Read(make([]byte, 1))
		return err
	}})
	cli := dialHistoryFixture(t, dial)
	if _, err := cli.Select("INBOX", &imap.SelectOptions{ReadOnly: true}).Wait(); err != nil {
		t.Fatal(err)
	}
	ctx, cancel := context.WithTimeout(t.Context(), 4*time.Second)
	defer cancel()
	bus := events.NewBus()
	var updates []events.SyncTransferPayload
	var moving, paused bool
	bus.Subscribe(func(name string, payload any) {
		if name != events.SyncTransfer {
			return
		}
		p := payload.(events.SyncTransferPayload)
		updates = append(updates, p)
		if p.DownloadedBytes > 0 && p.BytesPerSecond > 0 {
			moving = true
		}
		if moving && !p.Finished && p.BytesPerSecond == 0 {
			paused = true
			cancel()
		}
	})
	d := newIMAPDownload(bus, "a", "sync")
	batch := d.begin("inbox", 1)
	msgs, stats, err := fetchSections(ctx, cli, []imap.UID{1}, []*imap.FetchItemBodySection{{Peek: true}}, 65536, 5*time.Second, batch)
	d.close()
	if !errors.Is(err, context.Canceled) || len(msgs) != 0 || !moving || !paused || len(updates) < 3 {
		t.Fatalf("未能在中途观察到下载、停顿和取消 %v %+v", err, updates)
	}
	last := updates[len(updates)-1]
	if !last.Finished || last.BatchDone != 0 || last.BatchTotal != 1 || last.DownloadedBytes != stats.received || last.DownloadedBytes >= 65536 {
		t.Fatal(last, stats)
	}
}

func TestDownloadCountsUniqueUIDsAndScopesBatches(t *testing.T) {
	bus := events.NewBus()
	var samples []events.SyncTransferPayload
	bus.Subscribe(func(name string, payload any) {
		if name == events.SyncTransfer {
			samples = append(samples, payload.(events.SyncTransferPayload))
		}
	})
	d := newIMAPDownload(bus, "account", "full")
	first := d.begin("inbox", 2)
	first.received.n.Add(800)
	first.complete(1)
	first.complete(1)
	second := d.begin("sent", 1)
	second.received.n.Add(300)
	second.complete(1)
	d.close()
	if len(samples) < 5 {
		t.Fatal(samples)
	}
	prev := samples[len(samples)-4]
	end := samples[len(samples)-1]
	if prev.Folder != "inbox" || prev.BatchDone != 1 || prev.DownloadedBytes != 800 || prev.BatchTotal != 2 || !end.Finished || end.BatchDone != 1 || end.Folder != "sent" || end.DownloadedBytes != 1100 || end.ID != prev.ID || end.Scope != "full" {
		t.Fatal(samples)
	}
}
