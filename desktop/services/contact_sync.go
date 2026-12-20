package services

import (
	"omnimail/internal/config"
	"omnimail/internal/contacts/enterprise"
	"omnimail/internal/profilemgr"
)

// directorySync 保留会话钩子接口；263 企业通讯录联网同步因目标身份未验证已停用。
type directorySync struct{}

func (s *AccountService) refreshDirectory(sess *profilemgr.Session, id string) {
	if s.directory != nil {
		_ = s.directory.refresh(sess, id, true)
	}
}

func AttachDirectorySync(contacts *ContactService, mail *AccountService) {
	contacts.tokenMgr = mail.tokenMgr
	contacts.attachContactSync(mail)
	mail.directory = &contacts.directory
	contacts.mgr.RegisterHook(&contacts.directory)
}

func (*directorySync) OnSessionOpened(*profilemgr.Session) {}

func (*directorySync) OnSessionClosing(*profilemgr.Session) {}

func (*directorySync) OnSettingsChanged(*profilemgr.Session, config.AppSettings) {}

// refresh 在读取凭据或发起连接前直接拒绝，覆盖自动、手动和账户接入刷新路径。
func (*directorySync) refresh(*profilemgr.Session, string, bool) error {
	return enterprise.ErrDirectoryDisabled
}
