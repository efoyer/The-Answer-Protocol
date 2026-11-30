package main

import (
	"sync"
)

type NameRegistry struct {
	names map[string]bool
	mu	  sync.Mutex
}

func (registry *NameRegistry) Release(name string){
	registry.mu.Lock()
	defer registry.mu.Unlock()
	delete(registry.names, name)
}

func (registry *NameRegistry) Replace(oldName string, newName string) (error){
	registry.mu.Lock()
	defer registry.mu.Unlock()
	if oldName == newName {return nil}
	if registry.names[newName] {
		return &ProtocolError{
			code: 201,
			message: "NAME_IN_USE",
		}
	}
	registry.names[newName] = true
	delete(registry.names, oldName)
	return nil
}

func (registry *NameRegistry) Count() (int){
	registry.mu.Lock()
	defer registry.mu.Unlock()
	return len(registry.names)
}