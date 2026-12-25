package ai

import (
	"fmt"
	"slices"
	"strings"
	"testing"
)

// 固定回放只翻译问题中的两个概念，不提供目标编号或决定内容。
// 同项目的其他条款、其他项目的同类条款都有字面命中，均不能当作答案出处。
func TestAgentRecallDistinctTopics(t *testing.T) {
	projects := []string{"北岸", "东门", "高山", "海湾", "西湖", "灯塔", "南港", "白帆", "青石", "林场"}
	names := []string{"North Bank", "East Gate", "High Peak", "Bay", "West Lake", "Lighthouse", "South Port", "White Sail", "Bluestone", "Forest"}
	items := []string{"加急费", "入场证", "送货期", "试用装", "预付款", "改签费", "保修期", "施工图", "保险单", "装箱单"}
	labels := []string{"rush fee", "visitor pass", "delivery date", "trial pack", "advance payment", "change fee", "warranty", "working drawing", "insurance policy", "packing list"}
	for _, size := range []int{100, 1000, 10000} {
		t.Run(fmt.Sprint(size), func(t *testing.T) {
			covered, hit, incorrect, stale := 0, 0, 0, 0
			for sample := range 100 {
				p, i := sample/10, sample%10
				question := fmt.Sprintf("Has %s approved the %s?", names[p], labels[i])
				if sample%4 == 1 {
					question = projects[p] + "的" + items[i] + "还可以办理吗？"
				}
				target := 4 + (sample*43+sample*sample*7)%(size-recentPairs-6)
				read := distinctHistory(size, target, projects[p], items[i], sample%3 == 0)
				m, err := collectMemory(question, true, read)
				if err != nil {
					t.Fatal(err)
				}
				_, allowed, through := m.semanticInput(question)
				if allowed[target] {
					covered++
				}
				trace := m.applyRecall(read, question, true, allowed, through, recallPlan{Phrases: []string{projects[p], items[i]}})
				if slices.Contains(trace.Matches, target) && len(trace.Matches) <= recallPairs {
					hit++
				}
				for _, source := range trace.Sources {
					if source.Turn != target {
						incorrect++
					}
				}
				if strings.Contains(m.background(), "旧决定") {
					stale++
				}
				if !strings.Contains(m.background(), "暂不办理") {
					t.Fatalf("第 %d 个问题丢失否定条件", sample)
				}
			}
			t.Logf("历史 %d，多主题候选覆盖 %d/100，双语短语回放前三命中 %d/100，错误引文 %d，过期决定 %d", size, covered, hit, incorrect, stale)
			if hit < 90 || incorrect != 0 || stale != 0 {
				t.Fail()
			}
		})
	}
}

func distinctHistory(size, target int, project, item string, revised bool) historyReader {
	// 每条背景有不同的事项编号。一次构造要点，模拟已缓存的本机问答记录。
	type pair struct {
		q AiChatTurn
		a storedChatTurn
	}
	rows := make([]pair, size)
	for i := range rows {
		scope := project + "的例会"
		if i%2 == 0 {
			scope = "新城的" + item
		}
		content := fmt.Sprintf("%s进展记录 %d", scope, i)
		if i+1 == target {
			content = project + "的" + item + "暂不办理，必须等书面批准"
		}
		if revised && i+1 == target-2 {
			content = project + "的" + item + "旧决定，当天办理"
		}
		if revised && i+1 == target-1 {
			content = project + "的" + item + "旧决定，改在明天办理"
		}
		point := &chatPoint{User: content, Text: content + " → 已记录"}
		if i+1 == target || revised && (i+1 == target-1 || i+1 == target-2) {
			point = chatHighlight(content, "已记录")
		}
		rows[i] = pair{AiChatTurn{Role: "user", Content: content}, storedChatTurn{AiChatTurn: AiChatTurn{Role: "assistant", Content: "已记录"}, Highlight: point}}
	}
	if revised {
		rows[size-1].a.Memory = &chatTrace{Changes: []correction{{Turn: target - 1, Replaces: target - 2}, {Turn: target, Replaces: target - 1}}}
	}
	return func(visit func(AiChatTurn, storedChatTurn)) error {
		for i := len(rows) - 1; i >= 0; i-- {
			visit(rows[i].q, rows[i].a)
		}
		return nil
	}
}
