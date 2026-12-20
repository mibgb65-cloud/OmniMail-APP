package mcpserver

import "omnimail/internal/apperr"

// Validate 同时用于实时视图和等待中的任务。邮件可见性在调用工具时按当前权限查询。
func (w WorkspaceContextDTO) Validate() error {
	if err := validateReferences(w.References); err != nil {
		return err
	}
	if !validInputText(w.ProfileID, 128) || !validInputText(w.Screen, 64) || !validInputText(w.ActiveFolder, 512) ||
		!validInputText(w.SelectedMailID, 512) || !validInputText(w.SelectedPeerEmail, 320) || !validInputText(w.SelectedCalendarDate, 32) {
		return apperr.New(apperr.CodeInvalidInput, "工作区选中项过长或包含无效字符")
	}
	return nil
}
