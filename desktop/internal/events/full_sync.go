package events

const SyncFullProgress = "omnimail:sync:full-progress"

type SyncFullProgressPayload struct {
	AccountID           string `json:"accountId"`
	State               string `json:"state"` // idle | running | paused | completed | error
	IncludeJunk         bool   `json:"includeJunk"`
	CurrentFolder       string `json:"currentFolder,omitempty"`
	CurrentFolderSynced int    `json:"currentFolderSynced,omitempty"`
	CurrentFolderTotal  int    `json:"currentFolderTotal,omitempty"`
	Phase               string `json:"phase,omitempty"`
	FetchedCount        int    `json:"fetchedCount"`
	LocalSynced         int    `json:"localSynced"`
	RemoteTotal         int    `json:"remoteTotal"`
	RemainingMailboxes  int    `json:"remainingMailboxes"`
	PendingBodies       int    `json:"pendingBodies,omitempty"`
	LastError           string `json:"lastError,omitempty"`
	StartedAt           int64  `json:"startedAt,omitempty"`
	UpdatedAt           int64  `json:"updatedAt,omitempty"`
	CompletedAt         int64  `json:"completedAt,omitempty"`
}
