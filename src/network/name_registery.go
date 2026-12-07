package network

import (
	"sync"
	"tap/src/protocol"
)

type NameRegistry struct {
	names map[string]*Session
	mu	  sync.Mutex
}

func (registry *NameRegistry) Release(name string){
	registry.mu.Lock()
	defer registry.mu.Unlock()
	delete(registry.names, name)
}

func (registry *NameRegistry) Replace(oldName string, newName string, session *Session) (error){
	registry.mu.Lock()
	defer registry.mu.Unlock()
	if oldName == newName {return nil}
	_, exists := registry.names[newName]
	if exists{
		return protocol.ErrNameInUse
	}
	registry.names[newName] = session
	delete(registry.names, oldName)
	return nil
}

func (registry *NameRegistry) Count() (int){
	registry.mu.Lock()
	defer registry.mu.Unlock()
	return len(registry.names)
}

func (registry *NameRegistry) Sessions() []*Session{
	registry.mu.Lock()
	defer registry.mu.Unlock()
	sessions := []*Session {}
	for _, session := range registry.names{
		sessions = append(sessions, session)
	}
	return sessions
}

func (registry *NameRegistry) Find(name string) (*Session, bool){
	registry.mu.Lock()
	defer registry.mu.Unlock()
	session, found := registry.names[name]
	return session, found
}

func (registry *NameRegistry) FindWithID(id uint64) (*Session, bool){
	registry.mu.Lock()
	defer registry.mu.Unlock()
	for _, session := range registry.names{
		if session.id == id {return session, true}
	}
	return nil, false
}