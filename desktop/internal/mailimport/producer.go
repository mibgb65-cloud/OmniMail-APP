package mailimport

import (
	"context"
	"fmt"
	"path/filepath"
	"strings"

	"omnimail/internal/apperr"
	"omnimail/internal/mailfolders/importpath"
)

func produceSourceItems(ctx context.Context, files []DiscoveredFile, out chan<- rawWorkItem, fox *foxReader, workers int) {
	for i := 0; i < len(files); {
		if ctx.Err() != nil {
			return
		}
		f := files[i]
		if prefetchableKind(f.Kind) {
			end := i + 1
			for end < len(files) && prefetchableKind(files[end].Kind) {
				end++
			}
			produceEMLFiles(ctx, files[i:end], out, fox, workers)
			i = end
			continue
		}
		switch f.Kind {
		case SourcePST, SourceOST:
			producePSTFile(ctx, f, out)
		case SourceMasterDB:
			produceMasterDB(ctx, f, out, fox.hints)
		case SourceMBOX:
			produceMBOXFile(ctx, f, out)
		case SourceFOX, SourceBOX:
			produceFoxmail(ctx, f, out)
		}
		i++
	}
}

func produceEMLFile(ctx context.Context, f DiscoveredFile, out chan<- rawWorkItem, fox *foxReader) {
	produceEMLItem(ctx, f, prefetchEMLFile(f), out, fox)
}

// 单独的归档文件名通常是备份名或邮箱地址。只有明确的系统名称能作为目录。
func archiveFolder(f DiscoveredFile) string {
	if f.SubdirName != "" {
		return f.SubdirName
	}
	base := strings.TrimSuffix(filepath.Base(f.Path), filepath.Ext(f.Path))
	if role := importpath.Role(base); role != "" {
		return importpath.Name(role)
	}
	if f.Root != "" {
		return "INBOX"
	}
	return ""
}

func produceMBOXFile(ctx context.Context, f DiscoveredFile, out chan<- rawWorkItem) {
	base := filepath.Base(f.Path)
	if f.SubdirName != "" {
		base = f.SubdirName + "/" + base
	}
	subdir := archiveFolder(f)
	labelName := strings.TrimSuffix(filepath.Base(f.Path), filepath.Ext(f.Path))
	fh, err := f.Open()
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

	found := false
	streamErr := StreamMBOX(ctx, fh, MaxSingleMessageBytes, func(idx int, raw []byte) error {
		found = true
		label := fmt.Sprintf("%s#%d", base, idx)
		if raw == nil {
			sendWork(ctx, out, rawWorkItem{
				sourceLabel: label,
				readErr:     errMBOXMessageTooLarge,
			})
			return nil
		}
		sendWork(ctx, out, rawWorkItem{
			sourceLabel:  label,
			raw:          raw,
			flags:        readLocalFlags(f, raw),
			modTime:      f.ModTime,
			subdir:       subdir,
			archiveLabel: labelName,
		})
		return nil
	})
	if !found && streamErr == nil && f.Root != "" {
		streamErr = apperr.New(apperr.CodeInvalidInput, "MBOX 中未找到完整邮件")
	}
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
