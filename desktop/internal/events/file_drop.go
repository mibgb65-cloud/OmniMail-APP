package events

const DesktopFilesDropped = "omnimail:desktop:files-dropped"

type DesktopDroppedFile struct {
	Path      string `json:"path"`
	Name      string `json:"name"`
	SizeBytes int64  `json:"sizeBytes"`
	SizeText  string `json:"sizeText"`
	MimeType  string `json:"mimeType"`
}

type DesktopFilesDroppedPayload struct {
	Target   string               `json:"target"`
	ShiftKey bool                 `json:"shiftKey"`
	Files    []DesktopDroppedFile `json:"files"`
}
