package group

import (
	"encoding/json"
	"fmt"
	"strconv"
	"strings"
	"sync"
	"tap/src/engine"
	"tap/src/protocol"
)

type Manager struct {
	engine         *engine.Engine
	groups         map[uint64]*Group
	i              uint64
	mu             sync.Mutex
	pendingInvites map[uint64]map[uint64]*Invitation
}

//groups[id] = group
//i : compteur pour donner l'idee
//pendingInvites[id du destinataire] = id du groupe

func NewManager(engine *engine.Engine, id uint64) *Manager {
	return &Manager{
		engine:         engine,
		groups:         make(map[uint64]*Group),
		i:              id,
		pendingInvites: make(map[uint64]map[uint64]*Invitation),
	}
}

// pour faire appel a cette fonction, manager.mu doit etre lock
func (manager *Manager) SearchGroupWithLeader(leaderID uint64) *Group {
	for _, group := range manager.groups {
		if group.leaderID == leaderID {
			return group
		}
	}
	return nil
}

func (manager *Manager) InviteGroup(leaderID uint64, inviteID uint64) (*Invitation, error) {
	manager.mu.Lock()
	defer manager.mu.Unlock()
	group := manager.SearchGroupWithLeader(leaderID)
	if group == nil {
		return nil, protocol.ErrNotInGroup
	}
	if manager.HasInGroup(inviteID) {
		return nil, protocol.ErrAlreadyInGroup
	}
	invite := &Invitation{groupID: group.id}
	invitePlayer := manager.pendingInvites[inviteID]
	if invitePlayer == nil {
		invitePlayer = make(map[uint64]*Invitation)
		manager.pendingInvites[inviteID] = invitePlayer
	}
	invitePlayer[group.id] = invite
	return invite, nil
}

func (manager *Manager) CancelInvitation(receiverID uint64, invitation *Invitation) {
	manager.mu.Lock()
	defer manager.mu.Unlock()
	if invitation == nil{return}
	invitePlayer, _ := manager.pendingInvites[receiverID]
	invite, exist := invitePlayer[invitation.groupID]
	if exist && invite == invitation{
		delete(invitePlayer, invitation.groupID)
	}
}

func (manager *Manager) CreateGroup(leaderID uint64) (string, error) {
	manager.mu.Lock()
	defer manager.mu.Unlock()
	if manager.HasInGroup(leaderID) {
		return "", protocol.ErrAlreadyInGroup
	}

	group := &Group{
		id:       manager.i,
		leaderID: leaderID,
		members:  map[uint64]bool{leaderID: true},
	}
	manager.groups[manager.i] = group
	manager.i = manager.i + 1
	return fmt.Sprintf("OK group=%d", group.id), nil
}

func (manager *Manager) HasInvited(playerId uint64, group *Group) error{
	playerInvite, exist := manager.pendingInvites[playerId]
	invite, exist := playerInvite[group.id]
	if !exist || invite.groupID != group.id {return protocol.ErrNotInvited}
	return nil
}

func (manager *Manager) AddPlayer(playerId uint64, leadId uint64) (uint, error) {
	manager.mu.Lock()
	defer manager.mu.Unlock()
	// 1- check si l'invite n'est pas deja dans un groupe
	if manager.HasInGroup(playerId) {
		return 0, protocol.ErrAlreadyInGroup
	}

	//2- recupere le groupe du leader
	group := manager.SearchGroupWithLeader(leadId)
	if group == nil {
		return 0, protocol.ErrGroupNotFound
	}

	//3- check si le joueur est bien invite
	errInvited := manager.HasInvited(playerId, group)
	if errInvited != nil {
		return 0, errInvited
	}

	group.members[playerId] = true
	delete(manager.pendingInvites, playerId)
	return uint(group.id), nil
}

// RemovePlayer : prend le verrou, puis appelle removePlayer
// removePlayer : effectue le travail ; l’appelant doit déjà détenir le verrou
func (manager *Manager) removePlayer(playerID uint64) error {
	if !manager.HasInGroup(playerID) {
		return protocol.ErrNotInGroup
	}
	isLead := manager.isLeader(playerID)
	group := manager.GetGroup(playerID)
	delete(group.members, playerID)
	if len(group.members) == 0 {
		manager.deleteGroup(group.id)
		return nil
	}
	if isLead {
		var newLeadId uint64
		for id, present := range group.members {
			if present && id != group.leaderID {
				newLeadId = id
				break
			}
		}
		group.leaderID = newLeadId
	}

	return nil
}
func (manager *Manager) RemovePlayer(playerID uint64) ([]uint64, error) {
	manager.mu.Lock()
	defer manager.mu.Unlock()
	var receiverID []uint64
	group := manager.GetGroup(playerID)
	err := manager.removePlayer(playerID)
	if err != nil {
		return nil, err
	}
	for id, exist := range group.members {
		if exist {
			receiverID = append(receiverID, id)
		}
	}
	return receiverID, err

}

func (manager *Manager) Disconnect(playerID uint64) ([]uint64, error) {
	manager.mu.Lock()
	defer manager.mu.Unlock()
	var receiverID []uint64

	group := manager.GetGroup(playerID)
	delete(manager.pendingInvites, playerID)
	err := manager.removePlayer(playerID)
	if err == protocol.ErrNotInGroup {
		return nil, nil
	}
	if err != nil {
		return nil, err
	}
	for id, exist := range group.members {
		if exist {
			receiverID = append(receiverID, id)
		}
	}
	err = manager.engine.Leave(playerID)
	if err != nil {
		return nil, protocol.ErrInternalError
	}
	return receiverID, err
}

// attention de bien lock les mutex avant de faire appel a la fonction
func (manager *Manager) deleteGroup(groupId uint64) {
	delete(manager.groups, groupId)
	for _, invite := range manager.pendingInvites{
		delete(invite, groupId)
	}
}

func (manager *Manager) HasInGroup(id uint64) bool {
	for _, group := range manager.groups {
		if group.members[id] {
			return true
		}
	}
	return false
}

func (manager *Manager) isLeader(id uint64) bool {
	for _, group := range manager.groups {
		if group.leaderID == id {
			return true
		}
	}
	return false
}

func (manager *Manager) GetGroup(playerId uint64) *Group {
	for _, group := range manager.groups {
		if group.members[playerId] {
			return group
		}
	}
	return nil
}

func (manager *Manager) GetLeaderIDGroup(groupId uint64) uint64{
	return manager.groups[groupId].leaderID
	
}

func (manager *Manager) MemberIDs(playerID uint64) ([]uint64, error){
	manager.mu.Lock()
	defer manager.mu.Unlock()
	group := manager.GetGroup(playerID)
	if group == nil {
		return nil, protocol.ErrNotInGroup
	}

	var ids []uint64
	for memberID, exist := range group.members {
		if exist {
			ids = append(ids, memberID)
		}
	}
	return ids, nil
}

func (manager *Manager) ShowCandidate(playerID uint64, names map[uint64]string) (string, error) {
	manager.mu.Lock()
	defer manager.mu.Unlock()
	candidates := []string{}
	for id, name := range names{
		if id == playerID {continue}
		if manager.HasInGroup(id) {continue}
		candidates = append(candidates, name)
	}
	nameCand, err := json.Marshal(candidates)
	if err != nil {return "", protocol.ErrInternalError}

	return fmt.Sprintf("OK players=%s", string(nameCand)), nil
}

func (manager *Manager) ShowInvitation(playerID uint64, names map[uint64]string) []uint64 {
	manager.mu.Lock()
	defer manager.mu.Unlock()
	invitations := []uint64{}
	for groupID := range manager.pendingInvites[playerID] {
		group, exists := manager.groups[groupID]
		if !exists {continue}
		invitations = append(invitations, group.leaderID)
	}
	return invitations
}

func (manager *Manager) ShowGroup(playerID uint64, names map[uint64]string) (string, error) {
	manager.mu.Lock()
	defer manager.mu.Unlock()

	for _, currentGroup := range manager.groups {
		if !currentGroup.members[playerID] {
			continue
		}

		// Un membre peut encore figurer dans le groupe après sa déconnexion.
		memberName := func(id uint64) string {
			if name, found := names[id]; found {
				return name
			}
			return "session#" + strconv.FormatUint(id, 10) + " (déconnectée)"
		}

		var members []string
		for id, present := range currentGroup.members {
			if present {
				members = append(members, fmt.Sprintf("%q", memberName(id)))
			}
		}

		return fmt.Sprintf("OK group=%d leader=%q count=%d members=[%s]",
			currentGroup.id, memberName(currentGroup.leaderID), len(members),
			strings.Join(members, ", ")), nil
	}

	return "", protocol.ErrNotInGroup
}
