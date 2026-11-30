package ai

import (
	"context"
	"strings"
	"unicode"
	"unicode/utf8"
)

type textPiece struct {
	text string
	sep  string
}

func isSentenceEndRune(runes []rune, idx int) bool {
	switch runes[idx] {
	case '。', '？', '！', '；':
		return true
	case '.', '?', '!':
		return idx == len(runes)-1 || unicode.IsSpace(runes[idx+1])
	default:
		return false
	}
}

func isClauseEndRune(runes []rune, idx int) bool {
	switch runes[idx] {
	case '，', '、', '；', '：':
		return true
	case ',', ';', ':':
		return idx == len(runes)-1 || unicode.IsSpace(runes[idx+1])
	default:
		return false
	}
}

func tokenizeByBoundary(text string, match func([]rune, int) bool, splitNewline bool) []textPiece {
	runes := []rune(text)
	var out []textPiece
	start := 0
	for i := 0; i < len(runes); {
		hitNewline := splitNewline && (runes[i] == '\r' || runes[i] == '\n')
		hitPunct := !hitNewline && match(runes, i)
		if !hitNewline && !hitPunct {
			i++
			continue
		}
		bodyEnd := i
		if hitPunct {
			bodyEnd = i + 1
		}
		sepStart := bodyEnd
		j := sepStart
		for j < len(runes) && unicode.IsSpace(runes[j]) {
			if !splitNewline && (runes[j] == '\r' || runes[j] == '\n') {
				break
			}
			j++
		}
		out = append(out, textPiece{
			text: string(runes[start:bodyEnd]),
			sep:  string(runes[sepStart:j]),
		})
		start = j
		i = j
	}
	if start < len(runes) {
		out = append(out, textPiece{text: string(runes[start:])})
	}
	return out
}

func splitOversizedPiece(piece textPiece, maxRunes int) []textPiece {
	if utf8.RuneCountInString(piece.text) <= maxRunes {
		return []textPiece{piece}
	}
	clauses := tokenizeByBoundary(piece.text, isClauseEndRune, false)
	if len(clauses) > 1 {
		clauses[len(clauses)-1].sep += piece.sep
		var res []textPiece
		for _, cl := range clauses {
			res = append(res, splitByWordsAndRunes(cl, maxRunes)...)
		}
		return packTextPieces(res, maxRunes)
	}
	return splitByWordsAndRunes(piece, maxRunes)
}

func splitByWordsAndRunes(piece textPiece, maxRunes int) []textPiece {
	if utf8.RuneCountInString(piece.text) <= maxRunes {
		return []textPiece{piece}
	}
	words := tokenizeByBoundary(piece.text, func(r []rune, i int) bool {
		return i+1 < len(r) && !unicode.IsSpace(r[i]) && unicode.IsSpace(r[i+1])
	}, false)
	if len(words) > 1 {
		words[len(words)-1].sep += piece.sep
		var fine []textPiece
		for _, w := range words {
			fine = append(fine, hardCutRunes(w, maxRunes)...)
		}
		return packTextPieces(fine, maxRunes)
	}
	return hardCutRunes(piece, maxRunes)
}

func hardCutRunes(piece textPiece, maxRunes int) []textPiece {
	runes := []rune(piece.text)
	if len(runes) <= maxRunes {
		return []textPiece{piece}
	}
	var out []textPiece
	for start := 0; start < len(runes); start += maxRunes {
		end := min(start+maxRunes, len(runes))
		sep := ""
		if end == len(runes) {
			sep = piece.sep
		}
		out = append(out, textPiece{text: string(runes[start:end]), sep: sep})
	}
	return out
}

func packTextPieces(pieces []textPiece, maxRunes int) []textPiece {
	var packed []textPiece
	for _, p := range pieces {
		if p.text == "" {
			if len(packed) > 0 {
				packed[len(packed)-1].sep += p.sep
			} else if p.sep != "" {
				packed = append(packed, p)
			}
			continue
		}
		if len(packed) > 0 {
			prev := &packed[len(packed)-1]
			mergedLen := utf8.RuneCountInString(prev.text) + utf8.RuneCountInString(prev.sep) + utf8.RuneCountInString(p.text)
			if prev.text != "" && !strings.ContainsAny(prev.sep, "\r\n") && mergedLen <= maxRunes {
				prev.text += prev.sep + p.text
				prev.sep = p.sep
				continue
			}
		}
		packed = append(packed, p)
	}
	return packed
}

// splitLongSegment 将超长文本按「换行/句末标点 → 子句标点/空格 → rune 硬切」多级切分为 <= maxRunes 的子块并完整保留原分隔符。
func splitLongSegment(text string, maxRunes int) []textPiece {
	if maxRunes <= 0 {
		maxRunes = minSplitFallbackRunes
	}
	if utf8.RuneCountInString(text) <= maxRunes {
		return []textPiece{{text: text}}
	}
	sentences := tokenizeByBoundary(text, isSentenceEndRune, true)
	var fine []textPiece
	for _, s := range sentences {
		fine = append(fine, splitOversizedPiece(s, maxRunes)...)
	}
	return packTextPieces(fine, maxRunes)
}

func translateSegmentInChunks(
	ctx context.Context,
	engine translationEngine,
	source, target, text string,
	maxRunes int,
	onProgress func(),
) (string, string, error) {
	pieces := splitLongSegment(text, maxRunes)
	var out strings.Builder
	detected := source
	for _, p := range pieces {
		if p.text == "" || !canTranslateText(p.text) {
			out.WriteString(p.text)
			out.WriteString(p.sep)
			continue
		}
		src, translated, err := engine.single(ctx, detected, target, p.text)
		if err != nil {
			return "", "", err
		}
		if detected == "auto" && translationLanguages[src] != "" {
			detected = src
		}
		if onProgress != nil {
			onProgress()
		}
		out.WriteString(strings.TrimSpace(translated))
		out.WriteString(p.sep)
	}
	return detected, strings.TrimSpace(out.String()), nil
}
