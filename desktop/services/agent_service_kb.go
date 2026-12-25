package services

import (
	"strings"

	"omnimail/internal/agentharness"
	"omnimail/internal/apperr"
	"omnimail/internal/config"
)

func (s *AgentService) InspectKnowledgeDirectory() (agentharness.KnowledgeScanDTO, error) {
	sess, err := s.mgr.ActiveSession()
	if err != nil {
		return agentharness.KnowledgeScanDTO{}, err
	}
	return agentharness.ScanKnowledgeDirectory(config.LoadProfileSettings(sess.ProfileDir).AgentKnowledgeDir)
}

func (s *AgentService) PickKnowledgeDirectory() (agentharness.KnowledgeScanDTO, error) {
	sess, err := s.mgr.ActiveSession()
	if err != nil {
		return agentharness.KnowledgeScanDTO{}, err
	}
	if s.app == nil {
		return agentharness.KnowledgeScanDTO{}, apperr.New(apperr.CodeInternal, "当前无法打开系统文件夹选择窗口")
	}
	dlg := s.app.Dialog.OpenFile().
		SetTitle("选择资料库文件夹（只读）").
		CanChooseFiles(false).
		CanChooseDirectories(true)
	if s.win != nil {
		dlg.AttachToWindow(s.win)
	}
	picked, err := dlg.PromptForSingleSelection()
	if err != nil || strings.TrimSpace(picked) == "" {
		return agentharness.ScanKnowledgeDirectory(config.LoadProfileSettings(sess.ProfileDir).AgentKnowledgeDir)
	}
	validDir, vErr := config.ValidateAgentKnowledgeDir(picked)
	if vErr != nil {
		return agentharness.KnowledgeScanDTO{}, vErr
	}
	if _, err := s.mgr.UpdateSessionSettings(sess, config.AppSettingsPatch{AgentKnowledgeDir: &validDir}); err != nil {
		return agentharness.KnowledgeScanDTO{}, err
	}
	return agentharness.ScanKnowledgeDirectory(validDir)
}
