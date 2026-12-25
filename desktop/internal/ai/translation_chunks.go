package ai

import (
	"context"
	"errors"
	"strings"
	"unicode/utf8"

	"omnimail/internal/config"
)

func segmentSplitLimit(provider, text string) int {
	if provider != config.TranslationProviderMyMemory || len(text) <= myMemoryMaxBytes {
		return safeSegmentRunes(provider)
	}
	// MyMemory 限制 UTF-8 字节数，不能在多字节字符中间截断。
	width := 1
	for _, r := range text {
		width = max(width, utf8.RuneLen(r))
	}
	return myMemoryMaxBytes / width
}

func translateSegmentInChunks(
	ctx context.Context,
	engine translationEngine,
	source, target, text string,
	maxRunes int,
	onProgress func(),
) (string, string, error) {
	pieces := splitLongSegment(text, maxRunes)
	type chunk struct {
		source, text string
		err          error
	}
	var out strings.Builder
	var failure error
	detected := source
	orderedTranslations(ctx, engine.chunkWorkers, len(pieces), func(ctx context.Context, i int) chunk {
		p := pieces[i]
		if p.text == "" || !canTranslateText(p.text) {
			return chunk{text: p.text}
		}
		src, translated, err := engine.single(ctx, source, target, p.text)
		if err == nil && onProgress != nil {
			onProgress()
		}
		return chunk{src, strings.TrimSpace(translated), err}
	}, func(i int, c chunk) bool {
		if c.err != nil {
			failure = c.err
			return false
		}
		if detected == "auto" && translationLanguages[c.source] != "" {
			detected = c.source
		}
		out.WriteString(c.text)
		out.WriteString(pieces[i].sep)
		return true
	})
	if failure != nil || ctx.Err() != nil {
		return "", "", errors.Join(failure, ctx.Err())
	}
	return detected, strings.TrimSpace(out.String()), nil
}
