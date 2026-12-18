package mailimport

import "time"

const (
	MaxSingleMessageBytes = 100 * 1024 * 1024
	MaxFailureRecords     = 200
	DefaultBatchSize      = 100
)

type JobStatus string

const (
	StatusIdle      JobStatus = "idle"
	StatusScanning  JobStatus = "scanning"
	StatusRunning   JobStatus = "running"
	StatusCompleted JobStatus = "completed"
	StatusCancelled JobStatus = "cancelled"
	StatusFailed    JobStatus = "failed"
)

type SourceKind string

const (
	SourcePST  SourceKind = "pst"
	SourceEML  SourceKind = "eml"
	SourceMBOX SourceKind = "mbox"
)

type DiscoveredFile struct {
	Path       string
	Kind       SourceKind
	SizeBytes  int64
	ModTime    time.Time
	SubdirName string // 相对扫描根目录的子目录名称，用于自动标签
}

type ScanSummary struct {
	PSTCount        int      `json:"pstCount"`
	RootPaths       []string `json:"rootPaths"`
	EMLCount        int      `json:"emlCount"`
	MBOXCount       int      `json:"mboxCount"`
	TotalFiles      int      `json:"totalFiles"`
	TotalBytes      int64    `json:"totalBytes"`
	SubdirCount     int      `json:"subdirCount"`
	SampleSubdirs   []string `json:"sampleSubdirs,omitempty"`
	UnsupportedSkip int      `json:"unsupportedSkip"`
}

type ImportRequest struct {
	UploadPST          bool     `json:"uploadPst"`
	AccountID          string   `json:"accountId"`
	TargetFolder       string   `json:"targetFolder"`
	Paths              []string `json:"paths"`
	MarkAsRead         bool     `json:"markAsRead"`
	SkipDuplicates     bool     `json:"skipDuplicates"`
	MapSubdirsToLabels bool     `json:"mapSubdirsToLabels"`
	TagLabelName       string   `json:"tagLabelName,omitempty"`
}

type FailedItem struct {
	Source string `json:"source"`
	Reason string `json:"reason"`
}

type JobSnapshot struct {
	PSTFolders       int          `json:"pstFolders"`
	SkippedNonMail   int          `json:"skippedNonMail"`
	UploadRequested  bool         `json:"uploadRequested"`
	Uploading        bool         `json:"uploading"`
	UploadTotal      int          `json:"uploadTotal"`
	UploadedCount    int          `json:"uploadedCount"`
	AlreadyRemote    int          `json:"alreadyRemote"`
	UploadFailed     int          `json:"uploadFailed"`
	CloudFolders     int          `json:"cloudFolders"`
	JobID            string       `json:"jobId"`
	Status           JobStatus    `json:"status"`
	AccountID        string       `json:"accountId"`
	TargetFolder     string       `json:"targetFolder"`
	TotalFiles       int          `json:"totalFiles"`
	ProcessedFiles   int          `json:"processedFiles"`
	DiscoveredMails  int          `json:"discoveredMails"`
	ImportedCount    int          `json:"importedCount"`
	SkippedDuplicate int          `json:"skippedDuplicate"`
	FailedCount      int          `json:"failedCount"`
	TotalBytes       int64        `json:"totalBytes"`
	ProcessedBytes   int64        `json:"processedBytes"`
	CurrentSource    string       `json:"currentSource,omitempty"`
	StartedAtMs      int64        `json:"startedAtMs"`
	FinishedAtMs     int64        `json:"finishedAtMs,omitempty"`
	ErrorMessage     string       `json:"errorMessage,omitempty"`
	Failures         []FailedItem `json:"failures,omitempty"`
}

func AllowedTargetFolder(folder string) string {
	switch folder {
	case "inbox", "sent", "archive", "drafts", "spam", "trash":
		return folder
	default:
		return "archive"
	}
}
