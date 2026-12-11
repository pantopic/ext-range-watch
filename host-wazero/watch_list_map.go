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
	m.RLock()
	defer m.RUnlock()
	if m.lists == nil {
		m.lists = make(map[uint64]*watchList)
	}
	if _, exists := m.lists[id]; !exists {
		m.lists[id] = newWatchList(m.ctx, id)
	}
	return m.lists[id]
}

func (m *watchListMap) cancel(id uint64) error {
	m.Lock()
	defer m.Unlock()
	if m.lists == nil {
		return ErrWatchListNotFound
	}
	list, exists := m.lists[id]
	if !exists {
		return ErrWatchListNotFound
	}
	list.cancel()
	delete(m.lists, id)
	return nil
}

func (m *watchListMap) reset() {
	m.Lock()
	defer m.Unlock()
	if m.lists == nil {
		return
	}
	for _, list := range m.lists {
		list.cancel()
	}
	clear(m.lists)
	return
}
