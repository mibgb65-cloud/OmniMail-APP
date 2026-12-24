package syncer

import (
	"strconv"
	"sync"
	"sync/atomic"
	"time"

	"github.com/emersion/go-imap/v2"
	"omnimail/internal/events"
)

var nextDownloadID atomic.Uint64

// 每轮同步独立累计实际读取量，跨批次保留，重试产生的流量也计入。
type imapDownload struct {
	bus     *events.Bus
	state   events.SyncTransferPayload
	batches chan *downloadBatch
	stopped chan struct{}
}

// 每批独立计数，超时后即使旧连接尚未退出，也不会把进度记到下一批。
type downloadBatch struct {
	folder    string
	total     int
	received  byteCounter
	completed sync.Map
	count     atomic.Int32
}

func newIMAPDownload(bus *events.Bus, account, scope string) *imapDownload {
	if bus == nil {
		return nil
	}
	d := &imapDownload{
		bus: bus, batches: make(chan *downloadBatch), stopped: make(chan struct{}),
		state: events.SyncTransferPayload{ID: strconv.FormatUint(nextDownloadID.Add(1), 10), AccountID: account, Scope: scope},
	}
	go d.run()
	return d
}

func (d *imapDownload) begin(folder string, total int) *downloadBatch {
	if d == nil || total == 0 {
		return nil
	}
	b := &downloadBatch{folder: folder, total: total}
	d.batches <- b
	return b
}

func (b *downloadBatch) complete(uid imap.UID) {
	if b == nil {
		return
	}
	if _, duplicate := b.completed.LoadOrStore(uid, true); !duplicate {
		b.count.Add(1)
	}
}

func (d *imapDownload) close() {
	if d != nil {
		close(d.batches)
		<-d.stopped
	}
}

func (d *imapDownload) run() {
	defer close(d.stopped)
	batch, ok := <-d.batches
	if !ok {
		return
	}
	ticker := time.NewTicker(500 * time.Millisecond)
	defer ticker.Stop()
	last := time.Now()
	var base, previous int64
	publish := func() {
		d.state.Folder, d.state.BatchTotal = batch.folder, batch.total
		d.state.BatchDone = int(batch.count.Load())
		d.state.DownloadedBytes = base + batch.received.n.Load()
		now := time.Now()
		if elapsed := now.Sub(last); elapsed >= 250*time.Millisecond {
			d.state.BytesPerSecond = int64(float64(d.state.DownloadedBytes-previous) / elapsed.Seconds())
			last, previous = now, d.state.DownloadedBytes
		}
		d.bus.Emit(events.SyncTransfer, d.state)
	}
	publish()
	for {
		select {
		case <-ticker.C:
			publish()
		case next, ok := <-d.batches:
			publish()
			if !ok {
				d.state.Finished = true
				d.state.BytesPerSecond = 0
				d.bus.Emit(events.SyncTransfer, d.state)
				return
			}
			base, batch = d.state.DownloadedBytes, next
			publish()
		}
	}
}
