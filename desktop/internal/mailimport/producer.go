package mailimport

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"strings"
)

func produceSourceItems(ctx context.Context, files []DiscoveredFile, out chan<- rawWorkItem) {
	for _, f := range files {
		if ctx.Err() != nil {
			return
		}
		switch f.Kind {
		case SourcePST:
			producePSTFile(ctx, f, out)
		case SourceEML:
			produceEMLFile(ctx, f, out)
		case SourceMBOX:
			produceMBOXFile(ctx, f, out)
		}
	}
}

func produceEMLFile(ctx context.Context, f DiscoveredFile, out chan<- rawWorkItem) {
	label := filepath.Base(f.Path)
	if f.SubdirName != "" {
		label = f.SubdirName + "/" + label
	}
	if f.SizeBytes > MaxSingleMessageBytes {
		sendWork(ctx, out, rawWorkItem{
			sourceLabel: label,
			fileDone:    true,
			fileBytes:   f.SizeBytes,
			readErr:     errMBOXMessageTooLarge,
		})
		return
	}
	raw, err := os.ReadFile(f.Path)
	sendWork(ctx, out, rawWorkItem{
		sourceLabel: label,
		raw:         raw,
		modTime:     f.ModTime,
		subdir:      f.SubdirName,
		fileDone:    true,
		fileBytes:   f.SizeBytes,
		readErr:     err,
	})
}

func produceMBOXFile(ctx context.Context, f DiscoveredFile, out chan<- rawWorkItem) {
	base := filepath.Base(f.Path)
	if f.SubdirName != "" {
		base = f.SubdirName + "/" + base
	}
	subdir := f.SubdirName
	if subdir == "" {
		subdir = strings.TrimSuffix(filepath.Base(f.Path), filepath.Ext(f.Path))
	}
	fh, err := os.Open(f.Path)
	if err != nil {
		sendWork(ctx, out, rawWorkItem{
			sourceLabel: base,
			fileDone:    true,
			fileBytes:   f.SizeBytes,
			readErr:     err,
		})
		return
	}
	defer fh.Close()

	streamErr := StreamMBOX(ctx, fh, MaxSingleMessageBytes, func(idx int, raw []byte) error {
		label := fmt.Sprintf("%s#%d", base, idx)
		if raw == nil {
			sendWork(ctx, out, rawWorkItem{
				sourceLabel: label,
				readErr:     errMBOXMessageTooLarge,
			})
			return nil
		}
		sendWork(ctx, out, rawWorkItem{
			sourceLabel: label,
			raw:         raw,
			modTime:     f.ModTime,
			subdir:      subdir,
		})
		return nil
	})
	if streamErr != nil && ctx.Err() == nil {
		sendWork(ctx, out, rawWorkItem{
			sourceLabel: base,
			fileDone:    true,
			fileBytes:   f.SizeBytes,
			readErr:     streamErr,
		})
		return
	}
	sendWork(ctx, out, rawWorkItem{
		sourceLabel: base,
		fileDone:    true,
		fileBytes:   f.SizeBytes,
	})
}

func sendWork(ctx context.Context, ch chan<- rawWorkItem, item rawWorkItem) {
	select {
	case ch <- item:
	case <-ctx.Done():
	}
}
