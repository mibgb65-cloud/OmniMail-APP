package ai

import "regexp"

var historyAddressToken = regexp.MustCompile(`\[地址[1-9][0-9]*\]`)

func redactHistoryTokens(text string) string {
	return historyAddressToken.ReplaceAllString(text, "[REDACTED_EMAIL]")
}

func redactHistoryPrompt(text string) string {
	return redactHistoryTokens(RedactOutgoingPrompt(text))
}
