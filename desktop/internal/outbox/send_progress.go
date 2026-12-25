package outbox

import (
	"io"
	"time"

	"omnimail/internal/events"
)

// 每个发件任务拥有独立进度。只有传输层提供了实际写入量，才发布可量化的进度。
type sendProgress struct {
	bus   *events.Bus
	state events.SendProgressPayload
}

func (s *Scheduler) startSending(jobID string) *sendProgress {
	p := &sendProgress{bus: s.bus, state: events.SendProgressPayload{JobID: jobID}}
	p.emit("sending")
	return p
}

func (p *sendProgress) emit(stage string) {
	p.state.Stage = stage
	p.bus.Emit(events.SendProgress, p.state)
}

func (p *sendProgress) finish() {
	if p.state.Stage != "sent" {
		p.emit("finished")
	}
}

// 计量 SMTP DATA 接受的 MIME 字节。写完后还需要 Close 发送结束符并等待服务器回复。
func (p *sendProgress) writeBody(body io.Writer, raw mimePayload) error {
	p.state.TotalBytes = raw.size
	p.emit("uploading")
	if err := raw.copyTo(body, p); err != nil {
		return err
	}
	p.emit("confirming")
	return nil
}

type mimePayload struct {
	reader io.Reader
	size   int64
}

func smtpTransferTimeout(size int64) time.Duration {
	seconds := min(max(size, 0)/(256<<10), 240)
	return (60 + time.Duration(seconds)) * time.Second
}

// 读取至 Zstd 帧末尾并校验实际长度。遇到截断或损坏时，调用方直接关闭连接。
func (m mimePayload) copyTo(dst io.Writer, progress *sendProgress) error {
	w := &mimeTransferWriter{dst: dst, remaining: m.size, progress: progress}
	if _, err := io.Copy(w, &io.LimitedReader{R: m.reader, N: m.size + 1}); err != nil {
		return err
	}
	if w.remaining != 0 {
		return io.ErrUnexpectedEOF
	}
	return nil
}

type mimeTransferWriter struct {
	dst       io.Writer
	remaining int64
	progress  *sendProgress
	last      time.Time
}

func (w *mimeTransferWriter) Write(data []byte) (int, error) {
	if int64(len(data)) > w.remaining {
		return 0, io.ErrShortBuffer
	}
	n, err := w.dst.Write(data)
	w.remaining -= int64(n)
	if w.progress != nil {
		w.progress.state.WrittenBytes += int64(n)
		if w.remaining > 0 && time.Since(w.last) >= 100*time.Millisecond {
			w.progress.emit("uploading")
			w.last = time.Now()
		}
	}
	return n, err
}
