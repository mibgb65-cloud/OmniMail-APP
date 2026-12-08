package services

import (
	"omnimail/internal/accounts"
)

// CreateLocalArchiveAccount 创建一个纯本地离线归档账户（不触发远端连接与同步，仅用于本地导入与检索）。
func (s *AccountService) CreateLocalArchiveAccount(req accounts.CreateLocalArchiveRequest) (accounts.EmailAccountDTO, error) {
	sess, err := s.mgr.ActiveSession()
	if err != nil {
		return accounts.EmailAccountDTO{}, err
	}
	return accounts.CreateLocalArchive(sess.DB, sess.Vault, req)
}
