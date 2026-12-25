package events

const (
	SyncTransfer = "omnimail:sync:transfer"
	SendProgress = "omnimail:outbox:progress"
)

// 仅发送本次任务的统计信息，不持久化邮件或收件人信息。
type SyncTransferPayload struct {
	ID              string `json:"id"`
	AccountID       string `json:"accountId"`
	Folder          string `json:"folder"`
	Scope           string `json:"scope"`
	DownloadedBytes int64  `json:"downloadedBytes"`
	BytesPerSecond  int64  `json:"bytesPerSecond"`
	BatchDone       int    `json:"batchDone"`
	BatchTotal      int    `json:"batchTotal"`
	Finished        bool   `json:"finished"`
}

type SendProgressPayload struct {
	JobID        string `json:"jobId"`
	Stage        string `json:"stage"`
	WrittenBytes int64  `json:"writtenBytes"`
	TotalBytes   int64  `json:"totalBytes"`
}
