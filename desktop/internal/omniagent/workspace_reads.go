package omniagent

import (
	"strings"
	"sync"

	"omnimail/internal/ai"
	"omnimail/internal/profilemgr"
)

// 业务工具含在线邮箱和附件下载。等待授权时只在当前解锁周期保留脱敏结果与地址映射，
// 用检查点里的摘要核对，恢复过程不再执行原工具。来源版本仍由 settings 逐步核验。
type WorkspaceReads struct {
	mu      sync.Mutex
	session *profilemgr.Session
	items   map[string]map[string]string
	size    int
}

func (cache *WorkspaceReads) Clear() {
	cache.mu.Lock()
	defer cache.mu.Unlock()
	cache.items, cache.session, cache.size = nil, nil, 0
}

func (cache *WorkspaceReads) put(sess *profilemgr.Session, turn, text string) {
	cache.putKey(sess, turn, digest(text), text)
}

func (cache *WorkspaceReads) putKey(sess *profilemgr.Session, turn, key, text string) {
	if cache == nil {
		return
	}
	cache.mu.Lock()
	defer cache.mu.Unlock()
	if sess.Ctx.Err() != nil {
		return
	}
	if cache.session != sess || cache.size+len(text) > 8<<20 {
		cache.items, cache.session, cache.size = make(map[string]map[string]string), sess, 0
	}
	if cache.items[turn] == nil {
		cache.items[turn] = map[string]string{}
	}
	if _, ok := cache.items[turn][key]; !ok {
		cache.size += len(text)
		cache.items[turn][key] = text
	}
}

func (cache *WorkspaceReads) load(sess *profilemgr.Session, turn, key string) string {
	if cache == nil {
		return ""
	}
	cache.mu.Lock()
	defer cache.mu.Unlock()
	if cache.session != sess || sess.Ctx.Err() != nil {
		return ""
	}
	return cache.items[turn][key]
}

func (cache *WorkspaceReads) forget(turn string) {
	if cache == nil {
		return
	}
	cache.mu.Lock()
	defer cache.mu.Unlock()
	for _, value := range cache.items[turn] {
		cache.size -= len(value)
	}
	delete(cache.items, turn)
}

// 日程、对话标识和游标可能含邮箱地址，只有生成它们的任务可用对应代号。
func (rt Runtime) workspaceRef(turn, kind, value string) string {
	if value == "" {
		return ""
	}
	if (kind == "uid" || kind == "attachmentId") && !strings.Contains(value, "@") && !strings.HasPrefix(value, "omni-"+kind+"-") && ai.RedactOutgoingPrompt(value) == value {
		return value
	}
	key := "omni-" + kind + "-" + digest([]string{turn, kind, value})[:24]
	rt.WorkspaceReads.putKey(rt.Session, turn, key, value)
	return key
}

func (rt Runtime) threadAlias(r *Run, id string) string {
	if r == nil || !strings.HasPrefix(id, "omni-threadId-") || rt.WorkspaceReads == nil || rt.Session == nil {
		return ""
	}
	return rt.WorkspaceReads.load(rt.Session, r.ID, id)
}

// 往来代号指向原信，即使其值形如 M1 也不能再次解析成资料编号。
func (rt Runtime) canonicalMailID(r *Run, id string) string {
	trimmed := strings.TrimSpace(id)
	if value := rt.threadAlias(r, trimmed); value != "" {
		return value
	}
	if resolved, ok := r.resolveMailRef(trimmed); ok {
		return resolved
	}
	return trimmed
}
