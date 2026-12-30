// Package modelinfo 保存当前工作空间已发现的模型能力。
package modelinfo

import (
	"context"
	"slices"
	"sync"
)

type Efforts struct {
	Levels  []string
	Default string
}

type Catalog map[string]Efforts

func (c Catalog) IDs() []string {
	ids := make([]string, 0, len(c))
	for id := range c {
		ids = append(ids, id)
	}
	slices.Sort(ids)
	return ids
}

type entry struct {
	catalog Catalog
	done    chan struct{}
	err     error
}

// 每个工作空间各有一个缓存。相同端点并发拉取共享请求，成功后整体替换旧目录。
type Cache struct {
	mu      sync.Mutex
	entries map[[32]byte]*entry
}

func (c *Cache) Lookup(key [32]byte, id string) Efforts {
	c.mu.Lock()
	defer c.mu.Unlock()
	if e := c.entries[key]; e != nil {
		return e.catalog[id]
	}
	return Efforts{}
}

func (c *Cache) Load(ctx context.Context, key [32]byte, refresh bool, fetch func() (Catalog, error)) (Catalog, error) {
	c.mu.Lock()
	old := c.entries[key]
	if old != nil && (old.done != nil || !refresh && old.catalog != nil) {
		done := old.done
		c.mu.Unlock()
		if done != nil {
			select {
			case <-ctx.Done():
				return nil, ctx.Err()
			case <-done:
			}
		}
		return old.catalog, old.err
	}
	if c.entries == nil {
		c.entries = make(map[[32]byte]*entry)
	}
	next := &entry{done: make(chan struct{})}
	if old != nil {
		next.catalog = old.catalog
	}
	c.entries[key] = next
	c.mu.Unlock()

	catalog, err := fetch()
	c.mu.Lock()
	defer c.mu.Unlock()
	if err == nil {
		next.catalog = catalog
	} else if old != nil {
		c.entries[key] = old
	} else {
		delete(c.entries, key)
	}
	next.err = err
	close(next.done)
	next.done = nil
	return catalog, err
}
