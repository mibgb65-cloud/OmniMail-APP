package agentharness

import (
	"context"
	"encoding/json"
	"errors"
	"strings"
	"unicode/utf8"
)

type CodexQuestion struct {
	ID       string `json:"id"`
	Header   string `json:"header"`
	Question string `json:"question"`
	IsOther  bool   `json:"isOther"`
	IsSecret bool   `json:"isSecret"`
	Options  []struct {
		Label       string `json:"label"`
		Description string `json:"description"`
	} `json:"options"`
}

type QuestionResponder interface {
	AskCodex(context.Context, []CodexQuestion) (map[string]string, error)
}

func (a *codexTurnAccumulator) askUser(msg rpcEnvelope) error {
	var p struct{ Questions []CodexQuestion }
	responder, ok := a.sink.(QuestionResponder)
	if !ok || !a.accepts(msg) || json.Unmarshal(msg.Params, &p) != nil || len(p.Questions) == 0 {
		return a.rpc.respondError(msg.ID, -32602, "invalid input request")
	}
	seen := map[string]bool{}
	for _, q := range p.Questions {
		if q.IsSecret || q.ID == "" || seen[q.ID] || strings.TrimSpace(q.Question) == "" {
			return a.rpc.respondError(msg.ID, -32602, "unsupported question")
		}
		seen[q.ID] = true
	}
	answers, err := responder.AskCodex(a.ctx, p.Questions)
	if err != nil {
		return err
	}
	values := map[string]any{}
	for _, q := range p.Questions {
		text := strings.TrimSpace(answers[q.ID])
		if text == "" {
			continue
		}
		if !utf8.ValidString(text) || utf8.RuneCountInString(text) > 16000 {
			return errors.New("回答超出长度限制")
		}
		values[q.ID] = map[string]any{"answers": []string{text}}
	}
	return a.rpc.respondResult(msg.ID, map[string]any{"answers": values})
}
