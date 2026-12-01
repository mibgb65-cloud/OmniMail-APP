package config

import "omnimail/internal/apperr"

const (
	DefaultMcpPort = 42891
	MinMcpPort     = 1024
	MaxMcpPort     = 65535
)

func ValidateMcpPort(port int) error {
	if port < MinMcpPort || port > MaxMcpPort {
		return apperr.New(apperr.CodeInvalidInput, "MCP 本地监听端口须在 1024~65535 之间")
	}
	return nil
}

func ValidateMcpSettingsPatch(p AppSettingsPatch) error {
	if p.McpPort != nil {
		return ValidateMcpPort(*p.McpPort)
	}
	return nil
}

func normalizeStoredMcpSettings(s *AppSettings) {
	if s.McpPort < MinMcpPort || s.McpPort > MaxMcpPort {
		s.McpPort = DefaultMcpPort
	}
}
