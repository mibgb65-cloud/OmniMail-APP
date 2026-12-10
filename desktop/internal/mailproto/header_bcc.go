package mailproto

// ParseHeaderBlockBcc 从原始邮件头块提取并容错解析 Bcc 密送地址列表（供发件归档或本地 EML 导入使用）。
func ParseHeaderBlockBcc(rawHeaders string) []EmailAddress {
	hint := DetectHeaderCharsetHint(rawHeaders)
	return parseHeaderKeyVals(ExtractRawHeaderValues(rawHeaders, "Bcc"), hint)
}
