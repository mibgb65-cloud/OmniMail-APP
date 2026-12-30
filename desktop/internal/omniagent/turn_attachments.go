package omniagent

import (
	"strings"

	"omnimail/internal/agentharness"
)

func uploadAttachments(sources []Source) []agentharness.AgentUploadAttachment {
	var out []agentharness.AgentUploadAttachment
	for _, src := range sources {
		if src.Kind != "upload" {
			continue
		}
		out = append(out, agentharness.AgentUploadAttachment{
			ID: src.ID, Name: src.Name, MimeType: src.Mime, IsImage: strings.HasPrefix(src.Mime, "image/"),
		})
	}
	return out
}
