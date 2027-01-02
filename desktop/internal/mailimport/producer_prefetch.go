package mailimport

import (
	"context"
	"path/filepath"
	"sync"

	"omnimail/internal/mailproto"
)

type prefetchedEML struct {
	raw       []byte
	flags     localFlags
	parsed    *mailproto.ParsedEmail
	err       error
	size      int64
	preParsed bool
}

func prefetchableKind(kind SourceKind) bool {
	return kind == SourceEML || kind == SourceEMLX || kind == SourceFoxCache
}

func prefetchEMLFile(f DiscoveredFile) prefetchedEML {
	raw, flags, err := readSingleMessage(f)
	item := prefetchedEML{raw: raw, flags: flags, err: err, size: f.SizeBytes}
	if err == nil && f.FoxIndex != nil {
		item.preParsed = true
		item.parsed, _ = mailproto.ParseRawMessage(raw)
	}
	return item
}

// 按原顺序并行读取、解密和预解析邮件，限制在途数量与字节数，保持去重顺序并控制大附件内存。
func produceEMLFiles(ctx context.Context, files []DiscoveredFile, out chan<- rawWorkItem, fox *foxReader, workers int) {
	if len(files) == 0 {
		return
	}
	workers = min(max(workers, 1), 4)
	const maxWindowBytes = 64 << 20
	window := workers * 2
	type result struct {
		idx  int
		item prefetchedEML
	}
	jobs := make(chan int, window)
	results := make(chan result, window)
	done := make(chan struct{})
	var wg sync.WaitGroup
	for range workers {
		wg.Add(1)
		go func() {
			defer wg.Done()
			for {
				select {
				case <-done:
					return
				case idx, ok := <-jobs:
					if !ok {
						return
					}
					item := prefetchEMLFile(files[idx])
					select {
					case results <- result{idx: idx, item: item}:
					case <-done:
						return
					}
				}
			}
		}()
	}
	defer func() {
		close(done)
		close(jobs)
		wg.Wait()
	}()
	pending := make(map[int]prefetchedEML)
	nextDispatch, nextEmit, outstanding := 0, 0, 0
	var outstandingBytes int64
	for nextEmit < len(files) {
		if ctx.Err() != nil {
			return
		}
		for nextDispatch < len(files) && outstanding < window &&
			(outstanding == 0 || outstandingBytes+files[nextDispatch].SizeBytes <= maxWindowBytes) {
			select {
			case jobs <- nextDispatch:
				outstanding++
				outstandingBytes += files[nextDispatch].SizeBytes
				nextDispatch++
			case <-ctx.Done():
				return
			}
		}
		if item, ok := pending[nextEmit]; ok {
			delete(pending, nextEmit)
			produceEMLItem(ctx, files[nextEmit], item, out, fox)
			nextEmit++
			outstanding--
			outstandingBytes -= item.size
			continue
		}
		select {
		case res := <-results:
			pending[res.idx] = res.item
		case <-ctx.Done():
			return
		}
	}
}

func produceEMLItem(ctx context.Context, f DiscoveredFile, item prefetchedEML, out chan<- rawWorkItem, fox *foxReader) {
	label := filepath.Base(f.Path)
	if f.SubdirName != "" {
		label = f.SubdirName + "/" + label
	}
	work := rawWorkItem{
		sourceLabel: label,
		raw:         item.raw,
		flags:       item.flags,
		parsed:      item.parsed,
		preParsed:   item.preParsed,
		modTime:     f.ModTime,
		subdir:      f.SubdirName,
		fileDone:    true,
		fileBytes:   f.TotalSize(),
		readErr:     item.err,
	}
	if f.Root != "" && work.subdir == "" {
		work.subdir = "INBOX"
	}
	if f.FoxIndex != nil && (item.err == errFoxCache || item.err == nil) {
		fox.read(ctx, f, &work)
	}
	sendWork(ctx, out, work)
}
