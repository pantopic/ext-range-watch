package wazero_range_watch

import (
	"context"
	"sync"
)

type watchListMap struct {
	sync.RWMutex

	ctx   context.Context
	lists map[uint64]*watchList
}

func newWatchListMap(ctx context.Context) *watchListMap {
	return &watchListMap{
		ctx: ctx,
	}
}

func (m *watchListMap) get(id uint64) *watchList {
	m.Lock()
	defer m.Unlock()
	if m.lists == nil {
		m.lists = make(map[uint64]*watchList)
	}
	if _, exists := m.lists[id]; !exists {
		m.lists[id] = newWatchList(m.ctx, id)
	}
	return m.lists[id]
}
