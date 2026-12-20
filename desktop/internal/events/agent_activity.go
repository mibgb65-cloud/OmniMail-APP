package events

const AgentActivity = "omnimail:agent:activity"

// 仅用于当前窗口的实时预览，和持久化工具审计分开传递。
type AgentActivityPayload struct {
	ProfileID  string `json:"profileId"`
	SessionID  string `json:"sessionId"`
	TurnID     string `json:"turnId"`
	CallID     string `json:"callId"`
	Tool       string `json:"tool"`
	Status     string `json:"status"`
	StartedAt  int64  `json:"startedAt"`
	DurationMs int64  `json:"durationMs,omitempty"`
	Title      string `json:"title,omitempty"`
	MailID     string `json:"mailId,omitempty"`
	Preview    string `json:"preview,omitempty"`
	Image      string `json:"image,omitempty"`
	Count      *int   `json:"count,omitempty"`
	ErrorCode  string `json:"errorCode,omitempty"`
}
