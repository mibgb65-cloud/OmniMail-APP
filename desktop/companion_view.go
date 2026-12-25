package main

import "strings"

// CompanionFrame 只描述正在显示的内容。原始邮件标识、会话记录和操作权限留在主窗口。
type CompanionFrame struct {
	ProfileID string          `json:"profileId"`
	SessionID string          `json:"sessionId"`
	TurnID    string          `json:"turnId"`
	Engine    string          `json:"engine"`
	Language  string          `json:"language"`
	Theme     string          `json:"theme"`
	Expanded  bool            `json:"expanded"`
	State     string          `json:"state"`
	Label     string          `json:"label"`
	Message   string          `json:"message,omitempty"`
	CanStop   bool            `json:"canStop"`
	Stopping  bool            `json:"stopping"`
	CanLocate bool            `json:"canLocate"`
	CurrentID string          `json:"currentId"`
	LatestID  string          `json:"latestId"`
	Steps     []CompanionStep `json:"steps"`
}

type CompanionStep struct {
	CallID    string `json:"callId"`
	Tool      string `json:"tool"`
	Status    string `json:"status"`
	Title     string `json:"title,omitempty"`
	Preview   string `json:"preview,omitempty"`
	Image     string `json:"image,omitempty"`
	ErrorCode string `json:"errorCode,omitempty"`
	Count     *int   `json:"count,omitempty"`
}

func (f *CompanionFrame) valid() bool {
	if f.ProfileID == "" || f.SessionID == "" || f.TurnID == "" || !isValidThemeMode(f.Theme) || !isValidLanguage(f.Language) {
		return false
	}
	switch f.Engine {
	case "omni", "codex", "claude", "codebuddy", "agy":
	default:
		return false
	}
	switch f.State {
	case "running", "waiting", "completed", "failed", "interrupted":
	default:
		return false
	}
	if len(f.Steps) > 64 || len(f.Message) > 16384 || len(f.Label) > 2048 || (!f.Expanded && (len(f.Steps) > 0 || f.Message != "")) {
		return false
	}
	for _, step := range f.Steps {
		if step.CallID == "" || len(step.Preview) > 32768 || len(step.Image) > 4<<20 {
			return false
		}
		if step.CallID != f.CurrentID && (step.Preview != "" || step.Image != "") {
			return false
		}
		if step.Image != "" && !strings.HasPrefix(step.Image, "/omnimail-attachment/") && !strings.HasPrefix(step.Image, "data:image/jpeg;base64,") && !strings.HasPrefix(step.Image, "data:image/png;base64,") {
			return false
		}
	}
	return true
}

func (f *CompanionFrame) accepts(action, callID string) bool {
	switch action {
	case "close", "enter", "leave", "drag", "ArrowLeft", "ArrowRight", "ArrowUp", "ArrowDown":
		return true
	case "expand":
		return !f.Expanded
	case "collapse", "chat":
		return f.Expanded
	case "stop":
		return f.Expanded && f.CanStop && !f.Stopping
	case "locate":
		return f.Expanded && f.CanLocate && callID != "" && f.CurrentID == callID
	case "pin":
		if !f.Expanded {
			return false
		}
		if callID == "" {
			return true
		}
		for _, step := range f.Steps {
			if callID == step.CallID {
				return true
			}
		}
	}
	return false
}
