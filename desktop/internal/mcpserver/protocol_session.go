package mcpserver

import (
	"crypto/rand"
	"encoding/hex"
)

func newSessionID() string {
	bytes := make([]byte, 16)
	_, _ = rand.Read(bytes)
	return "om-sess-" + hex.EncodeToString(bytes)
}
