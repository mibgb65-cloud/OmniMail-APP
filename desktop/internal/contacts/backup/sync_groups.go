package backup

import (
	"slices"
	"strings"

	"omnimail/internal/groupname"
)

// reconcileGroups 按 Unicode 大小写折叠后的组身份计算成员增删，兼容组改名与大小写差异；
// 返回的拼写由调用方按云端分组目录映射为规范名。别名邮箱仍使用精确集合逻辑。
func reconcileGroups(old, next, current []string) []string {
	hasIdentity := func(list []string, target string) bool {
		for _, value := range list {
			if groupname.Same(value, target) {
				return true
			}
		}
		return false
	}
	values := make([]string, 0, len(current)+len(next))
	for _, cur := range current {
		removed := false
		for _, before := range old {
			if groupname.Same(before, cur) && !hasIdentity(next, before) {
				removed = true
				break
			}
		}
		if !removed && groupname.Index(values, cur) < 0 {
			values = append(values, cur)
		}
	}
	for _, after := range next {
		if hasIdentity(old, after) {
			continue
		}
		if groupname.Index(values, after) < 0 {
			values = append(values, after)
		}
	}
	slices.Sort(values)
	return values
}

func checkedName(g string) bool {
	return groupname.ValidStored(g)
}

func matchingName(groups map[string]bool, name string) string {
	name = groupname.Canonical(name)
	if groups[name] {
		return name
	}
	for g := range groups {
		if strings.EqualFold(groupname.Canonical(g), name) {
			return g
		}
	}
	return ""
}

func groupRemoved(set map[string]bool, name string) bool {
	for g := range set {
		if groupname.Same(g, name) {
			return true
		}
	}
	return false
}

func deleteGroup(set map[string]bool, name string) {
	for g := range set {
		if groupname.Same(g, name) {
			delete(set, g)
		}
	}
}
