package mailimport

import (
	"path/filepath"
	"slices"
	"strconv"
	"strings"

	"omnimail/internal/mailimport/clients"
)

// 先写入同一邮箱的完整邮件，再补充仅有文字的副本。界面仍按预览顺序显示结果。
func clientOrder(rows []SourceProgress, parts []clientPart) []int {
	var accounts []string
	groups := make(map[string][]int)
	for i, row := range rows {
		if _, ok := groups[row.AccountID]; !ok {
			accounts = append(accounts, row.AccountID)
		}
		groups[row.AccountID] = append(groups[row.AccountID], i)
	}
	order := make([]int, 0, len(rows))
	for _, id := range accounts {
		group := groups[id]
		slices.SortStableFunc(group, func(a, b int) int { return parts[a].priority() - parts[b].priority() })
		order = append(order, group...)
	}
	return order
}

const foxIndexPriority = 2

func (p clientPart) priority() int {
	for _, file := range p.files {
		if file.FoxIndex != nil {
			return foxIndexPriority
		}
		if file.Kind == SourceMasterDB {
			return 1
		}
	}
	return 0
}

// Foxmail 原件和搜索索引可能对应同一封邮件。分两批提交，避免并发解析时较小的文字副本先入库。
func originalFirst(files []DiscoveredFile) [][]DiscoveredFile {
	var src *clients.FoxIndex
	var indexed int
	for _, f := range files {
		if f.FoxIndex != nil {
			src = f.FoxIndex
			indexed++
		}
	}
	if indexed == 0 || indexed == len(files) {
		return [][]DiscoveredFile{files}
	}
	var direct, cached []DiscoveredFile
	for _, file := range files {
		if file.FoxIndex != nil {
			cached = append(cached, file)
			continue
		}
		if file.Kind == SourceFoxCache {
			base := strings.TrimSuffix(filepath.Base(file.Path), filepath.Ext(file.Path))
			if n, err := strconv.ParseUint(base, 10, 32); err == nil && src.Active[uint32(n)] {
				file.FoxID, file.FoxIndex = uint32(n), src
			}
		}
		direct = append(direct, file)
	}
	return [][]DiscoveredFile{direct, cached}
}

// 同一地址可能使用多个客户端。仅在所有副本都没有正文时，才计作一封未导入的邮件。
type missingCopy struct {
	owner string
	row   int
	path  string
}

type missingCopies struct {
	owner     string
	current   int
	source    map[string]missingCopy
	partial   map[string]reportedQuality
	prior     map[string]int
	corrected []reportedQuality
}

func (p *missingCopies) remember(id, path string, existing bool) bool {
	if p == nil {
		return !existing
	}
	if _, exists := p.source[id]; exists {
		return false
	}
	// 复导旧归档时，保留同邮箱其他客户端记录的自定义文件夹。
	row := p.current
	if existing {
		row = -1
	}
	p.source[id] = missingCopy{owner: p.owner, row: row, path: path}
	return !existing
}

func (p *missingCopies) folder(id string) string {
	ref := p.source[normalizeRFCKey(id)]
	if p.owner == "" || p.owner != ref.owner {
		return ""
	}
	return ref.path
}

func (p *missingCopies) resolve(job *JobSnapshot, dedup *dedupIndex) {
	p.attributeDuplicates(job)
	for id, copy := range p.source {
		if copy.row < 0 || !dedup.HasRFC(id) {
			continue
		}
		job.MissingBodyCount--
		job.SkippedDuplicate++
		row := &job.Sources[copy.row]
		row.MissingBody--
		row.Skipped++
		if row.Status == StatusFailed && row.Failed == 0 {
			row.Status = StatusCompleted
		}
	}
}
