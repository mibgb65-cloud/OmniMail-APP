package services

import (
	"sync"

	"omnimail/internal/config"
	"omnimail/internal/events"
	"omnimail/internal/mcpbridge"
	"omnimail/internal/mcpserver"
	"omnimail/internal/profilemgr"
)

type McpService struct {
	connectionMu sync.Mutex
	mgr          *profilemgr.Manager
	mcpMgr       *mcpserver.Manager
	bus          *events.Bus
}

func NewMcpService(mgr *profilemgr.Manager, mcpMgr *mcpserver.Manager, bus *events.Bus) *McpService {
	return &McpService{mgr: mgr, mcpMgr: mcpMgr, bus: bus}
}

func (s *McpService) GetStatus() (mcpserver.ServerStatusDTO, error) {
	if _, err := s.mgr.ActiveSession(); err != nil {
		return mcpserver.ServerStatusDTO{}, err
	}
	return s.mcpMgr.GetStatus(), nil
}

func (s *McpService) UpdateServerConfig(enabled bool, port int) (mcpserver.ServerStatusDTO, error) {
	s.connectionMu.Lock()
	defer s.connectionMu.Unlock()
	if err := config.ValidateMcpPort(port); err != nil {
		return mcpserver.ServerStatusDTO{}, err
	}
	sess, err := s.mgr.ActiveSession()
	if err != nil {
		return mcpserver.ServerStatusDTO{}, err
	}
	prev := config.LoadProfileSettings(sess.ProfileDir)
	patch := config.AppSettingsPatch{McpEnabled: &enabled, McpPort: &port}
	if !enabled {
		paused := false
		patch.McpPaused = &paused
	}
	next, err := s.mgr.UpdateSessionSettings(sess, patch)
	if err != nil {
		return mcpserver.ServerStatusDTO{}, err
	}
	if enabled {
		if rErr := s.mcpMgr.Reconcile(sess, next); rErr != nil {
			// 端口冲突时若原本未启用或需回退，返回真实状态与冲突错误码供前端展示
			_, _ = s.mgr.UpdateSessionSettings(sess, config.AppSettingsPatch{
				McpEnabled: &prev.McpEnabled, McpPort: &prev.McpPort,
			})
			_ = s.mcpMgr.Reconcile(sess, prev)
			return s.mcpMgr.GetStatus(), rErr
		}
	}
	if prev.McpPort != next.McpPort {
		if err := syncPluginPorts(sess, next.McpPort); err != nil {
			return s.mcpMgr.GetStatus(), err
		}
	}
	return s.mcpMgr.GetStatus(), nil
}

func (s *McpService) SetPaused(paused bool) (mcpserver.ServerStatusDTO, error) {
	sess, err := s.mgr.ActiveSession()
	if err != nil {
		return mcpserver.ServerStatusDTO{}, err
	}
	if _, err := s.mgr.UpdateSessionSettings(sess, config.AppSettingsPatch{McpPaused: &paused}); err != nil {
		return mcpserver.ServerStatusDTO{}, err
	}
	return s.mcpMgr.GetStatus(), nil
}

func (s *McpService) ListClientKeys() ([]mcpserver.ClientKeyDTO, error) {
	sess, err := s.mgr.ActiveSession()
	if err != nil {
		return nil, err
	}
	keys, err := mcpserver.ListActiveClientKeys(sess.DB)
	for i := range keys {
		keys[i].LocalConnection = keys[i].Transport == mcpserver.TransportMCP && mcpbridge.HasSavedConnection(keys[i].ID)
	}
	return keys, err
}

func (s *McpService) CreateClientKey(req mcpserver.CreateClientKeyRequest) (mcpserver.CreateClientKeyResponse, error) {
	sess, err := s.mgr.ActiveSession()
	if err != nil {
		return mcpserver.CreateClientKeyResponse{}, err
	}
	settings := config.LoadProfileSettings(sess.ProfileDir)
	res, err := mcpserver.CreateClientKey(sess.DB, sess.Meta.ID, req, s.mcpMgr.EndpointURL(settings.McpPort))
	if err != nil {
		return mcpserver.CreateClientKeyResponse{}, err
	}
	return res, nil
}

func (s *McpService) UpdateClientKey(req mcpserver.UpdateClientKeyRequest) (mcpserver.ClientKeyDTO, error) {
	sess, err := s.mgr.ActiveSession()
	if err != nil {
		return mcpserver.ClientKeyDTO{}, err
	}
	return mcpserver.UpdateClientKey(sess.DB, req)
}

func (s *McpService) RevokeClientKey(id string) error {
	sess, err := s.mgr.ActiveSession()
	if err != nil {
		return err
	}
	s.connectionMu.Lock()
	defer s.connectionMu.Unlock()
	if err := mcpserver.RevokeClientKey(sess.DB, id); err != nil {
		return err
	}
	_ = mcpbridge.Forget(id)
	return nil
}

func (s *McpService) ListPendingApprovals() ([]mcpserver.SendApprovalDTO, error) {
	sess, err := s.mgr.ActiveSession()
	if err != nil {
		return nil, err
	}
	return mcpserver.ListPendingApprovals(sess.DB)
}

func (s *McpService) ApproveSendRequest(approvalID string) (mcpserver.SendApprovalDTO, error) {
	sess, err := s.mgr.ActiveSession()
	if err != nil {
		return mcpserver.SendApprovalDTO{}, err
	}
	return s.mcpMgr.ApproveSendRequest(sess, approvalID)
}

func (s *McpService) OpenApprovalInCompose(approvalID string) (string, error) {
	sess, err := s.mgr.ActiveSession()
	if err != nil {
		return "", err
	}
	return s.mcpMgr.OpenApprovalInCompose(sess, approvalID)
}

func (s *McpService) RejectSendRequest(approvalID string) error {
	sess, err := s.mgr.ActiveSession()
	if err != nil {
		return err
	}
	return s.mcpMgr.RejectSendRequest(sess, approvalID)
}

func (s *McpService) ListAuditLogs(filter mcpserver.AuditFilter) ([]mcpserver.AuditLogDTO, error) {
	sess, err := s.mgr.ActiveSession()
	if err != nil {
		return nil, err
	}
	return mcpserver.ListAuditLogs(sess.DB, filter)
}

func (s *McpService) ClearAuditLogs() error {
	sess, err := s.mgr.ActiveSession()
	if err != nil {
		return err
	}
	return mcpserver.ClearAuditLogs(sess.DB)
}
