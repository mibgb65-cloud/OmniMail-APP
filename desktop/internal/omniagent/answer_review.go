package omniagent

import (
	"context"
	"errors"
	"regexp"
	"strings"

	"github.com/cloudwego/eino/components/model"
	"github.com/cloudwego/eino/schema"
)

// 只有本次读到的发件记录才能支持文件夹说明。其余句子仍须独立检查写入声明。
var sentFolderLabel = regexp.MustCompile(`(?:[“「《"]已发送(?:邮件)?[”」》"]\s*(?:文件夹|目录)|(?:^|[在于的])已发送(?:邮件)?文件夹|(?:文件夹|目录|位置)\s*[:：]\s*[“「《"]?已发送[”」》"]?(?:[，。；、,;\s]|$))`)

func (r *Run) claimsWrite(text string) bool {
	if !claimedWrite.MatchString(text) {
		return false
	}
	for _, item := range r.Progress.Sources {
		if !item.Read || item.Kind != "mail" {
			continue
		}
		mail, ok := r.mailByRef(item.Ref)
		if ok && (mail.MatchFolder == "sent" || r.MatchedFolders[item.Ref] == "sent") {
			return claimedWrite.MatchString(sentFolderLabel.ReplaceAllString(text, "文件夹"))
		}
	}
	return true
}

const reviewInstruction = `
本轮只复核读信答案。仅根据本次已核对的工具结果回答用户问题，引用真实资料编号。只陈述原信中的事实，历史发件记录用“发件记录”描述。没有实际操作回执，禁止声称本轮完成发信、写入等操作。无需再调用工具。缺少的字段请明确说明。`

var errReviewAnswer = errors.New("基于本次读信结果复核答复")

func (e *execution) Generate(ctx context.Context, messages []*schema.Message, opts ...model.Option) (*schema.Message, error) {
	message, err := e.generateOnce(ctx, messages, opts...)
	if !errors.Is(err, errReviewAnswer) {
		return message, err
	}
	// 复核仍需走同一套出站授权、来源检查和调用计数，且只允许生成文本。
	e.run.ReviewAnswer = true
	return e.generateOnce(ctx, messages, opts...)
}

func (r *Run) canReviewRead() bool {
	if r.ReviewAnswer || r.Background || r.Skill != "" || r.requiresWriteReceipt() || r.writeSummary() != "" {
		return false
	}
	if len(r.Progress.Replies)+len(r.Progress.Proposals) != 0 {
		return false
	}
	for _, item := range r.Progress.Sources {
		if item.Kind == "mail" && item.Read {
			return true
		}
	}
	// 查完为空或主题共享关闭也是可核对的结果，模型应按本次覆盖范围说明。
	last := r.Reads[r.Progress.Tools-1]
	return last.LookupKey != "" && last.Repeated
}

func (r *Run) unverifiedAnswer() string {
	r.Progress.Partial = true
	if len(r.Progress.Replies)+len(r.Progress.Proposals) != 0 {
		return "本次仅生成了预览，请在下方确认需要的操作。"
	}
	var refs []string
	for _, item := range r.Progress.Sources {
		if item.Kind == "mail" && item.Read {
			refs = append(refs, "["+item.Ref+"]")
		}
	}
	if len(refs) > 0 {
		return "已读取邮件，但未能生成可核实的答复。请在“资料与依据”中查看原信。" + strings.Join(refs[:min(3, len(refs))], " ")
	}
	return "未取得操作回执，无法确认操作是否完成。请核对操作记录。"
}
