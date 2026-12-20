package services

import (
	"context"
	"errors"
	"omnimail/internal/agentharness"
	"strings"
	"unicode/utf8"
)

type codexQuestionWait struct {
	id        string
	questions []agentharness.CodexQuestion
	answers   chan map[string]string
}

func (k *serviceTurnSink) AskCodex(ctx context.Context, questions []agentharness.CodexQuestion) (map[string]string, error) {
	if k.background {
		return nil, errors.New("自动化需要补充信息，请在会话中继续")
	}
	wait := &codexQuestionWait{id: newPermRequestID(), questions: questions, answers: make(chan map[string]string, 1)}
	s := k.svc
	s.mu.Lock()
	current, ok := s.controls[k.turnID]
	if !ok || current.profileID != k.profileID {
		s.mu.Unlock()
		return nil, agentharness.ErrInterrupted
	}
	current.wait = wait
	s.controls[k.turnID] = current
	s.mu.Unlock()
	k.emitActivity(nil, &agentharness.CodexProgress{Questions: questions, RequestID: wait.id})
	defer func() {
		s.mu.Lock()
		defer s.mu.Unlock()
		if ctl, ok := s.controls[k.turnID]; ok && ctl.wait == wait {
			ctl.wait = nil
			s.controls[k.turnID] = ctl
		}
	}()
	select {
	case <-ctx.Done():
		return nil, ctx.Err()
	case answers := <-wait.answers:
		return answers, nil
	}
}

func (s *AgentService) AnswerCodex(turnID, requestID string, answers map[string]string) error {
	sess, err := s.mgr.ActiveSession()
	if err != nil {
		return err
	}
	s.mu.Lock()
	defer s.mu.Unlock()
	c := s.controls[turnID]
	w := c.wait
	if c.profileID != sess.Meta.ID || w == nil || w.id != requestID {
		return errors.New("问题已过期")
	}
	if len(answers) > 0 {
		if len(answers) != len(w.questions) {
			return errors.New("请回答所有问题")
		}
		for _, q := range w.questions {
			value := strings.TrimSpace(answers[q.ID])
			if value == "" || !utf8.ValidString(value) || utf8.RuneCountInString(value) > 16000 {
				return errors.New("回答内容无效")
			}
			allowed := len(q.Options) == 0 || q.IsOther
			for _, opt := range q.Options {
				if opt.Label == value {
					allowed = true
				}
			}
			if !allowed {
				return errors.New("请选择可用选项")
			}
		}
	}
	select {
	case w.answers <- answers:
		c.wait = nil
		s.controls[turnID] = c
		return nil
	default:
		return errors.New("已回答")
	}
}
