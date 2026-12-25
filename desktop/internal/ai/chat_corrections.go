package ai

import "slices"

// 只记录已经在用户原文中核实的替代关系。旧轮次仍可回看，召回时沿链找到最近一次更正。
func (m *ChatMemory) rememberCorrection(old, current int) {
	if old <= 0 || current <= old {
		return
	}
	if m.replaced == nil {
		m.replaced = make(map[int]int)
	}
	m.replaced[old] = max(current, m.replaced[old])
}

func (m ChatMemory) currentTurn(n int) int {
	for m.replaced[n] > n && m.replaced[n] <= m.Total {
		n = m.replaced[n]
	}
	return n
}

func (m *ChatMemory) activeMatches(ids []int) []int {
	var out []int
	for _, id := range ids {
		n := m.currentTurn(id)
		if n > 0 && n <= m.Total && !slices.Contains(out, n) {
			out = append(out, n)
		}
	}
	return out
}

// 降级到本地匹配时也要排除已更正的原文。
func (m *ChatMemory) filterCorrections() {
	if len(m.replaced) == 0 {
		return
	}
	previous := slices.Clone(m.localMatches)
	m.localMatches = m.activeMatches(previous)
	if slices.Equal(previous, m.localMatches) {
		return
	}
	slices.Sort(previous)
	old := m.Related
	m.Related = nil
	for i, n := range previous {
		if m.currentTurn(n) == n && 2*i+1 < len(old) {
			m.Related = append(m.Related, old[2*i], old[2*i+1])
		}
	}
}
