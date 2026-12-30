package agentharness

// AgentUploadAttachment 是随用户轮次持久化的上传元数据，仅用于界面展示与灯箱读取。
type AgentUploadAttachment struct {
	ID       string `json:"id"`
	Name     string `json:"name"`
	MimeType string `json:"mimeType"`
	IsImage  bool   `json:"isImage"`
}
