package syncer

import (
	"strings"

	"omnimail/internal/apperr"
	"omnimail/internal/mailproto"
)

func matchMessageAttachment(items []mailproto.ParsedAttachment, partID, contentID, filename string) (mailproto.ParsedAttachment, error) {
	for _, item := range items {
		if partID != "" && item.PartID == partID {
			return item, nil
		}
	}
	contentID = strings.Trim(strings.TrimSpace(contentID), "<>")
	for _, item := range items {
		if contentID != "" && strings.Trim(item.ContentID, "<>") == contentID {
			return item, nil
		}
	}
	matches := []mailproto.ParsedAttachment{}
	for _, item := range items {
		if item.Filename == filename {
			matches = append(matches, item)
		}
	}
	if len(matches) == 1 {
		return matches[0], nil
	}
	if len(matches) == 0 && len(items) == 1 {
		return items[0], nil
	}
	if len(matches) > 1 {
		return mailproto.ParsedAttachment{}, apperr.New(apperr.CodeInvalidInput, "邮件含多个同名附件且缺少部件标识，无法确认目标文件")
	}
	return mailproto.ParsedAttachment{}, apperr.New(apperr.CodeNotFound, "邮件原始体中未找到匹配的附件内容")
}
