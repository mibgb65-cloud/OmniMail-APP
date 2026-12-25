package ai

import (
	"fmt"
	"slices"
	"strings"
	"testing"
	"unicode/utf8"
)

// 相同语义计划下，检验候选覆盖、历史全文扩展、引文校验和更正过滤。
// 语义短语由固定回放提供，这组测试只评估本机检索，不评估模型的翻译质量。
func TestAgentRecallScale(t *testing.T) {
	for _, size := range []int{100, 1000, 10000} {
		t.Run(fmt.Sprint(size), func(t *testing.T) {
			covered, hit, incorrect := 0, 0, 0
			for sample := range 100 {
				target := 3 + (sample*97+sample*sample*3)%(size-recentPairs-4)
				keyword := fmt.Sprintf("货物批次甲%05d号", sample)
				correction := sample%4 == 0
				question := "What did we decide about the shipment?"
				if sample%4 == 1 {
					question = "先前发运安排还有哪些限制？"
				}
				if sample%4 == 2 {
					question = "Should I hold the consignment until approval?"
				}
				if sample%4 == 3 {
					question = keyword + "的发运安排"
				}
				read := scaleHistory(size, target, keyword, correction)
				m, err := collectMemory(question, true, read)
				if err != nil {
					t.Fatal(err)
				}
				input, allowed, through := m.semanticInput(question)
				if utf8.RuneCountInString(input) > plannerChars || input == "" {
					t.Fatal("整理请求超过预算")
				}
				plan := recallPlan{Phrases: []string{keyword}, Matches: []int{size + 1}}
				if allowed[target] {
					covered++
					plan.Matches = append(plan.Matches, target)
				}
				trace := m.applyRecall(read, question, true, allowed, through, plan)
				if slices.Contains(trace.Matches, target) && len(trace.Matches) <= 3 {
					hit++
				}
				for _, source := range trace.Sources {
					if source.Turn != target {
						incorrect++
					}
				}
				if correction && strings.Contains(m.background(), "已作废的周一安排") {
					t.Fatal("引用了更正前的决定")
				}
			}
			t.Logf("历史 %d，直接覆盖 %d/100，回放短语扩展后前三命中 %d/100，错误引文 %d", size, covered, hit, incorrect)
			if hit < 90 || incorrect != 0 {
				t.Fail()
			}
			empty := scaleHistory(size, 5, "杂项", false)
			m, err := collectMemory("unrelated telescope", true, empty)
			if err != nil {
				t.Fatal(err)
			}
			_, allowed, through := m.semanticInput("unrelated telescope")
			trace := m.applyRecall(empty, "unrelated telescope", true, allowed, through, recallPlan{Matches: []int{0, size + 1}, Phrases: []string{"天文台"}})
			if len(trace.Sources)+len(m.Related) > 0 {
				t.Fatal("无关问题出现引用")
			}
		})
	}
}

func TestAgentRecallParaphraseCoverage(t *testing.T) {
	const question = "Do we need the recipient’s sign-off before dispatch?"
	for _, size := range []int{100, 1000, 10000} {
		read := scaleHistory(size, size/3, "这批物品", true)
		m, err := collectMemory(question, true, read)
		if err != nil {
			t.Fatal(err)
		}
		input, _, _ := m.semanticInput(question)
		if len(m.localMatches) != 0 || !strings.Contains(input, "这批物品必须等确认后再发") || strings.Contains(input, "已作废的周一安排") {
			t.Errorf("%d 轮中未能独立覆盖无字面重叠的更正", size)
		}
	}
}

func scaleHistory(size, target int, keyword string, corrected bool) historyReader {
	type row struct {
		q AiChatTurn
		a storedChatTurn
	}
	records := make([]row, size)
	ordinary := chatHighlight("另一个包裹的发运安排", "待确认")
	for i := range records {
		q := "另一个包裹的发运安排"
		point := ordinary
		if i+1 == target {
			q = keyword + "必须等确认后再发"
			point = chatHighlight(q, "待确认")
		}
		if corrected && i+1 == target-1 {
			q = keyword + "已作废的周一安排"
			point = chatHighlight(q, "待确认")
		}
		records[i] = row{AiChatTurn{Role: "user", Content: q}, storedChatTurn{Highlight: point, AiChatTurn: AiChatTurn{Role: "assistant", Content: "待确认"}}}
	}
	if corrected {
		records[size-1].a.Memory = &chatTrace{Changes: []correction{{Turn: target, Replaces: target - 1}}}
	}
	return func(visit func(AiChatTurn, storedChatTurn)) error {
		for i := len(records) - 1; i >= 0; i-- {
			visit(records[i].q, records[i].a)
		}
		return nil
	}
}
