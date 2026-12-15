package engine

import (
	"errors"
	"tap/src/config"
)

type PlayerState struct {
	ID        uint64
	Name      string
	Location  string // clé actuelle dans Locations (ex: "Village Square")
	HP        int
	Inventory map[string]int // itemID -> quantité
	Finished  bool           // a atteint la salle de fin
}

type NPCInstance struct {
	Type          string // clé dans cfg.Npcs (ex: "guard")
	HP            int    // initialisé depuis cfg.Npcs[Type].Stats.Hp
	DialogueIndex int    // optionnel : pour faire tourner les répliques de dialogue
}

type LocationState struct {
	Players map[uint64]bool // IDs des joueurs actuellement dans cette salle
	Items   map[string]int  // itemID -> quantité au sol (pour TAKE / DROP)
	NPCs    []*NPCInstance  // PNJ/mobs vivants dans cette salle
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

func (e *Engine) Join(id uint64, name string) error {
	reply := make(chan error, 1)
	e.actions <- func() {
		reply <- e.join(id, name)
	}
	return <-reply
}

func (e *Engine) join(id uint64, name string) (err error) {
	if p, exists := e.players[id]; exists {
		p.Name = name
		return nil
	}
	p := &PlayerState{
		ID:        id,
		Name:      name,
		Location:  e.startLoc,
		HP:        e.cfg.Mechanics.Players_Hp,
		Inventory: make(map[string]int),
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

func (e *Engine) leave(id uint64) (err error) {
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
			Items:   make(map[string]int),
		}
	}
	go e.run()
	return e
}

func (e *Engine) Close() {
	close(e.actions)
}
