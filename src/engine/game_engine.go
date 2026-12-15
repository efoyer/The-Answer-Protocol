package engine

import (
	"errors"
	"fmt"
	"log"
	"tap/src/config"
)

type PlayerState struct {
	ID        uint64
	Name      string
	Location  string // clé actuelle dans Locations (ex: "Village Square")
	HP        uint64
	Inventory map[string]uint64 // itemID -> quantité
	Finished  bool              // a atteint la salle de fin
}

type NPCInstance struct {
	Type          string // clé dans cfg.Npcs (ex: "guard")
	HP            uint64 // initialisé depuis cfg.Npcs[Type].Stats.Hp
	DialogueIndex uint64 // optionnel : pour faire tourner les répliques de dialogue
}

type LocationState struct {
	Players map[uint64]bool   // IDs des joueurs actuellement dans cette salle
	Items   map[string]uint64 // itemID -> quantité au sol (pour TAKE / DROP)
	NPCs    []*NPCInstance    // PNJ/mobs vivants dans cette salle
}

type Engine struct {
	actions   chan func()
	cfg       *config.Config            // pointeur vers la config (lecture seule)
	players   map[uint64]*PlayerState   // joueurs actifs (indexés par session.id)
	locations map[string]*LocationState // état vivant de chaque salle
	startLoc  string                    // salle de départ
	endLoc    string                    // salle de fin (optionnel)
}

func (e *Engine) run() {
	ch := e.actions
	for fn := range ch {
		fn()
	}
}

func (e *Engine) Take(id uint64, item_name string) error {
	reply := make(chan error, 1)
	e.actions <- func() {
		reply <- e.take(id, item_name)
	}
	return <-reply
}

func (e *Engine) take(id uint64, item_name string) error {
	player, ok := e.players[id]
	if !ok {
		return fmt.Errorf("Take Error: `%v` is not a valid player id", id)
	}
	loc := player.Location
	item, ok := e.locations[loc].Items[item_name]
	log.Print(e.locations[loc].Items)
	if !ok || item <= 0 {
		return fmt.Errorf("Take Error: could not find `%v` in %v", item_name, loc)
	} else {
		e.locations[loc].Items[item_name] -= 1
		player.Inventory[item_name] += 1
	}
	log.Print(e.locations[loc].Items)
	return nil
}

func (e *Engine) Join(id uint64, name string) error {
	reply := make(chan error, 1)
	e.actions <- func() {
		reply <- e.join(id, name)
	}
	return <-reply
}

func (e *Engine) join(id uint64, name string) error {
	if p, exists := e.players[id]; exists {
		p.Name = name
		return nil
	}
	p := &PlayerState{
		ID:        id,
		Name:      name,
		Location:  e.startLoc,
		HP:        e.cfg.Mechanics.Players_Hp,
		Inventory: make(map[string]uint64),
	}
	e.players[id] = p
	e.locations[e.startLoc].Players[id] = true

	return nil
}

func (e *Engine) Leave(id uint64) error {
	reply := make(chan error, 1)
	e.actions <- func() {
		reply <- e.leave(id)
	}
	return <-reply
}

func (e *Engine) leave(id uint64) error {
	if p, exists := e.players[id]; exists {
		delete(e.locations[p.Location].Players, id)
		delete(e.players, id)
		return nil
	}
	return errors.New("Player does not exist")
}

func NewEngine(cfg *config.Config) *Engine {
	e := &Engine{
		actions:   make(chan func(), 64),
		cfg:       cfg,
		players:   make(map[uint64]*PlayerState),
		locations: make(map[string]*LocationState),
		startLoc:  cfg.Mechanics.StartLoc,
		endLoc:    cfg.Mechanics.EndLoc,
	}
	for locname := range cfg.World.Locations {
		e.locations[locname] = &LocationState{
			Players: make(map[uint64]bool),
			Items:   cfg.World.Locations[locname].Items,
		}
	}
	go e.run()
	return e
}

func (e *Engine) Close() {
	close(e.actions)
}
