package mailimport

import (
	"slices"

	"omnimail/internal/mailfolders"
	"omnimail/internal/mailimport/clients"
)

const (
	MaxSingleMessageBytes = 100 * 1024 * 1024
	MaxFailureRecords     = 200
	DefaultBatchSize      = 300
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

type SourceKind = clients.Kind

const (
	SourcePST      = clients.PST
	SourceOST      = clients.OST
	SourceEML      = clients.EML
	SourceMBOX     = clients.MBOX
	SourceEMLX     = clients.EMLX
	SourceFOX      = clients.FOX
	SourceBOX      = clients.BOX
	SourceFoxCache = clients.FoxCache
	SourceMasterDB = clients.MasterDB
)

type DiscoveredFile = clients.File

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
	KeepFolders        bool     `json:"keepFolders,omitempty"`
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
	recoveryInterrupted bool
	RecoveryDone        int              `json:"recoveryDone,omitempty"`
	RecoveryTotal       int              `json:"recoveryTotal,omitempty"`
	RecoveredCount      int              `json:"recoveredCount,omitempty"`
	UpdatedCount        int              `json:"updatedCount,omitempty"`
	AwaitingFolders     bool             `json:"awaitingFolders,omitempty"`
	SyncOnly            bool             `json:"syncOnly,omitempty"`
	UploadSkipped       int              `json:"uploadSkipped,omitempty"`
	SyncDestination     string           `json:"syncDestination,omitempty"`
	SyncSourceJob       string           `json:"syncSourceJob,omitempty"`
	TextOnlyCount       int              `json:"textOnlyCount,omitempty"`
	ProfileID           string           `json:"profileId,omitempty"`
	Sources             []SourceProgress `json:"sources,omitempty"`
	PSTFolders          int              `json:"pstFolders"`
	SkippedNonMail      int              `json:"skippedNonMail"`
	UploadRequested     bool             `json:"uploadRequested"`
	Uploading           bool             `json:"uploading"`
	UploadTotal         int              `json:"uploadTotal"`
	UploadedCount       int              `json:"uploadedCount"`
	AlreadyRemote       int              `json:"alreadyRemote"`
	UploadFailed        int              `json:"uploadFailed"`
	CloudFolders        int              `json:"cloudFolders"`
	JobID               string           `json:"jobId"`
	Status              JobStatus        `json:"status"`
	AccountID           string           `json:"accountId"`
	TargetFolder        string           `json:"targetFolder"`
	TotalFiles          int              `json:"totalFiles"`
	ProcessedFiles      int              `json:"processedFiles"`
	DiscoveredMails     int              `json:"discoveredMails"`
	ExcludedCount       int              `json:"excludedCount,omitempty"`
	MissingBodyCount    int              `json:"missingBodyCount,omitempty"`
	IncompleteCount     int              `json:"incompleteCount,omitempty"`
	UnavailableCount    int              `json:"unavailableCount,omitempty"`
	ImportedCount       int              `json:"importedCount"`
	SkippedDuplicate    int              `json:"skippedDuplicate"`
	FailedCount         int              `json:"failedCount"`
	TotalBytes          int64            `json:"totalBytes"`
	ProcessedBytes      int64            `json:"processedBytes"`
	CurrentSource       string           `json:"currentSource,omitempty"`
	StartedAtMs         int64            `json:"startedAtMs"`
	FinishedAtMs        int64            `json:"finishedAtMs,omitempty"`
	ErrorMessage        string           `json:"errorMessage,omitempty"`
	Failures            []FailedItem     `json:"failures,omitempty"`
}

func cloneSnapshot(s JobSnapshot) JobSnapshot {
	s.Sources = slices.Clone(s.Sources)
	s.Failures = slices.Clone(s.Failures)
	return s
}

func AllowedTargetFolder(folder string) string {
	if mailfolders.IsStandardTarget(folder) || mailfolders.IsCustom(folder) {
		return folder
	}
	return "archive"
}
