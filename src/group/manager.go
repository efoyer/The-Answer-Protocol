package group

import (
	"sync"
)

type Manager struct {
	groups map[uint64]*Group
	i uint64
	mu sync.Mutex
}

func NewManager(id uint64) *Manager{
	return &Manager{
		groups: make(map[uint64]*Group),
		i: id,
	}
}