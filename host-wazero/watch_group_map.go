package wazero_range_watch

import (
	"context"
	"sync"
)

type watchGroupMap struct {
	sync.RWMutex

	ctx    context.Context
	groups map[uint64]*watchGroup
}

func newWatchGroupMap(ctx context.Context) *watchGroupMap {
	return &watchGroupMap{
		ctx: ctx,
	}
}

func (m *watchGroupMap) active() bool {
	return m.groups != nil
}

func (m *watchGroupMap) get(id uint64) *watchGroup {
	m.Lock()
	defer m.Unlock()
	if m.groups == nil {
		m.groups = make(map[uint64]*watchGroup)
	}
	if _, exists := m.groups[id]; !exists {
		m.groups[id] = newWatchGroup(getWatchList(m.ctx, id))
	}
	return m.groups[id]
}
