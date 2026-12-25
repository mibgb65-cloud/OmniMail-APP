package omniagent

import (
	"omnimail/internal/ai"
	"omnimail/internal/config"
	"omnimail/internal/profilemgr"
)

// 后台任务只附带触发时确定的资料。用户启用时固定使用的模型及共享范围。
type Automatic struct {
	Session, Turn, User, Target, Semantic string
	Revision                              uint64
}

func AutomationTarget(sess *profilemgr.Session) (string, uint64, error) {
	s := config.LoadProfileSettings(sess.ProfileDir)
	cfg, err := ai.AgentProvider(sess, s)
	if err != nil {
		return "", 0, err
	}
	return target(cfg), s.OmniRevision, nil
}
