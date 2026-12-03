package group

import (
	"sync"
	"tap/src/protocol"
	"fmt"
)

type Manager struct {
	groups map[uint64]*Group
	i uint64
	mu sync.Mutex
	pendingInvites map[uint64]uint64
}
//groups[id] = group
//i : compteur pour donner l'idee
//pendingInvites[id du destinataire] = id du groupe

func NewManager(id uint64) *Manager{
	return &Manager{
		groups: make(map[uint64]*Group),
		i: id,
		pendingInvites: make(map[uint64]uint64),
	}
}

//pour faire appel a cette fonction, manager.mu doit etre lock
func (manager *Manager) searchGroupWithLeader(leaderID uint64) *Group{
	for _, group := range manager.groups{
		if group.leaderID == leaderID {return group}
	}
	return nil
}

func (manager *Manager) InviteGroup(leaderID uint64, inviteID uint64) (error) {
	manager.mu.Lock()
	defer manager.mu.Unlock()
	group := manager.searchGroupWithLeader(leaderID)
	if group == nil {return protocol.ErrNotInGroup}
	if manager.hasInGroup(inviteID) {return protocol.ErrAlreadyInGroup}
	manager.pendingInvites[inviteID] = group.id
	return nil
}

func (manager *Manager) CreateGroup(leaderID uint64) (string, error){
	manager.mu.Lock()
	defer manager.mu.Unlock()
	if manager.hasInGroup(leaderID) {return "", protocol.ErrAlreadyInGroup}
	
	group := &Group{
		id: manager.i,
		leaderID: leaderID,
		members: map[uint64]bool{leaderID: true},
	}
	manager.groups[manager.i] = group
	manager.i = manager.i + 1
	return fmt.Sprintf("OK group=%d", group.id), nil
}

func (manager *Manager) hasInGroup(id uint64)  bool {
	for _, group := range manager.groups{
		if group.members[id] {return true}
	}
	return false
}