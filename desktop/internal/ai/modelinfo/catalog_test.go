package modelinfo

import (
	"context"
	"encoding/json"
	"errors"
	"slices"
	"testing"
)

func TestModelEffortMetadata(t *testing.T) {
	for _, tc := range []struct {
		name   string
		data   string
		levels []string
		def    string
	}{
		{"自定义档位", `{"reasoning_levels":["focused-v2","none","focused-v2"],"default_reasoning_effort":"focused-v2"}`, []string{"focused-v2", "none"}, "focused-v2"},
		{"对象形式", `{"supported_reasoning_levels":[{"effort":"none"},{"effort":"max"}],"reasoning_levels":["other"]}`, []string{"none", "max"}, ""},
		{"能力对象", `{"capabilities":{"reasoning":{"levels":["deep","quick"],"default":"quick"}}}`, []string{"deep", "quick"}, "quick"},
		{"仅声明支持", `{"reasoning":true,"supported_parameters":["reasoning_effort"],"default_reasoning_effort":"high"}`, nil, ""},
		{"不支持", `{"reasoning":false,"reasoning_levels":["low"]}`, nil, ""},
		{"无档位", `{"id":"model"}`, nil, ""},
		{"无效字段", `{"thinkingLevels":[null,3,"","with space","token-private","low","<tag>"],"defaultEffort":"high"}`, []string{"low"}, ""},
	} {
		t.Run(tc.name, func(t *testing.T) {
			var row fields
			if err := json.Unmarshal([]byte(tc.data), &row); err != nil {
				t.Fatal(err)
			}
			got := Parse(row, "token-private")
			if !slices.Equal(got.Levels, tc.levels) || got.Default != tc.def {
				t.Fatalf("错误的档位或默认值 %+v", got)
			}
		})
	}
}

func TestModelRefresh(t *testing.T) {
	var cache Cache
	key := [32]byte{1}
	ctx := t.Context()
	old := Catalog{"a": {Levels: []string{"focused-v2"}}}
	if _, err := cache.Load(ctx, key, false, func() (Catalog, error) { return old, nil }); err != nil {
		t.Fatal(err)
	}
	if _, err := cache.Load(ctx, key, true, func() (Catalog, error) { return nil, errors.New("offline") }); err == nil {
		t.Fatal("未返回刷新错误")
	}
	if len(cache.Lookup(key, "a").Levels) != 1 || len(cache.Lookup([32]byte{2}, "a").Levels) != 0 {
		t.Fatal("刷新失败后应只保留原渠道的数据")
	}
	started := make(chan struct{})
	release := make(chan struct{})
	done := make(chan error, 1)
	go func() {
		_, err := cache.Load(ctx, key, true, func() (Catalog, error) {
			close(started)
			<-release
			return Catalog{"a": {}}, nil
		})
		done <- err
	}()
	<-started
	waiting, cancel := context.WithCancel(ctx)
	cancel()
	unexpected := func() (Catalog, error) { t.Error("重复拉取模型"); return nil, nil }
	_, err := cache.Load(waiting, key, false, unexpected)
	close(release)
	if fetchErr := <-done; fetchErr != nil || !errors.Is(err, context.Canceled) {
		t.Fatal("等待者取消不应中断正在刷新的请求")
	}
	updated, err := cache.Load(ctx, key, false, unexpected)
	if err != nil || len(updated) != 1 || len(cache.Lookup(key, "a").Levels) != 0 {
		t.Fatal("未移除旧档位")
	}
}
