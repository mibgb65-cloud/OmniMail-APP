package omniagent

import "context"

func (rt Runtime) previousGoal(ctx context.Context, r *Run) (any, error) {
	f := r.Followup
	if f == nil {
		return nil, nil
	}
	result := map[string]any{"旧编号 → 本次编号": f.visibleMapping(), "旧版超时需重新检索": f.Legacy}
	if len(f.Focus) > 0 {
		result["优先核对的本次编号"] = f.Focus
	}
	if len(f.Related) > 0 {
		result["同一对象的前文（由近到远）"] = rt.relatedQuestions(ctx, r)
	}
	if f.aboutOne() && len(f.LastFocus) > 0 && !f.sameTopic(f.LastFocus) {
		return result, nil
	}
	id := f.LastID
	if id == "" {
		id = f.GoalID
	}
	prompt, err := rt.question(ctx, r, id)
	if err != nil {
		return nil, ErrScope
	}
	result["最近的具体要求"] = clip(prompt, 2000)
	return result, nil
}
