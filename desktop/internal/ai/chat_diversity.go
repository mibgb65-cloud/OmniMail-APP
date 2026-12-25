package ai

// 多次重复的同一主题只选最近一条。按主题稀有程度选取补充候选，
// 为换一种问法时无法直接命中关键词的决定保留上下文空间。
func (m ChatMemory) distinctTurns(limit int) []int {
	if limit <= 0 {
		return nil
	}
	type topic struct{ last, count int }
	byText := make(map[string]topic)
	for i, text := range m.catalog {
		n := i + 1
		if m.currentTurn(n) != n {
			continue
		}
		if title := m.topics[n]; title != "" {
			text = title
		}
		item := byText[text]
		item.last = n
		item.count++
		byText[text] = item
	}
	var turns []int
	for pass := 0; pass < 2; pass++ {
		for i := len(m.catalog) - 1; i >= 0; i-- {
			n := i + 1
			text := m.catalog[i]
			if title := m.topics[n]; title != "" {
				text = title
			}
			item := byText[text]
			if item.last != n || (pass == 0) != (item.count == 1) {
				continue
			}
			turns = append(turns, n)
			if len(turns) >= limit {
				return turns
			}
		}
	}
	return turns
}
