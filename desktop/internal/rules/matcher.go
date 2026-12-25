package rules

import (
	"omnimail/internal/conditions"
	"strings"
)

func applyActionsToOutcome(out *EvalOutcome, actions []RuleAction) {
	for _, act := range actions {
		switch strings.ToLower(act.Type) {
		case "move":
			if act.Target != "" {
				out.OverrideFolder = act.Target
			}
		case "archive":
			out.OverrideFolder = "archive"
		case "delete", "trash":
			out.OverrideFolder = "trash"
		case "mark_spam", "spam":
			out.OverrideFolder = "spam"
		case "mark_read", "read":
			out.MarkRead = true
		case "star":
			out.MarkStarred = true
		case "add_label", "label":
			if act.Target != "" {
				out.AddLabelIDs = append(out.AddLabelIDs, act.Target)
			}
		}
	}
}

func matchRuleTarget(r InboxRuleDTO, v conditions.Values) bool {
	if r.AccountScope != "" && r.AccountScope != "all" && r.AccountScope != v.First("account") {
		return false
	}
	return len(r.Conditions) > 0 && conditions.Match(r.Conditions, r.MatchMode, v)
}
