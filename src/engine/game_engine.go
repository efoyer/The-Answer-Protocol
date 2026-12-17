package engine

import (
	"encoding/json"
	"log"
	"tap/src/config"
	"tap/src/protocol"
)

type StatusView struct {
	Hp    uint64
	HpMax uint64
	State string
}

type LookView struct {
	Room    string
	Players []string                `json:"players"`
	Items   map[string]uint64       `json:"items"`
	NPCs    map[string]*NPCInstance `json:"npcs"`
}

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
	Players []uint64                // IDs des joueurs actuellement dans cette salle
	Items   map[string]uint64       // itemID -> quantité au sol (pour TAKE / DROP)
	NPCs    map[string]*NPCInstance // PNJ/mobs vivants dans cette salle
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

func (e *Engine) Status(id uint64) (string, error) {
	type result struct {
		res string
		err error
	}
	reply := make(chan result, 1)
	e.actions <- func() {
		res, err := e.status(id)
		reply <- result{res, err}
	}
	res := <-reply
	return res.res, res.err
}

func (e *Engine) status(id uint64) (string, error) {
	player, ok := e.players[id]
	if !ok {
		return "", protocol.ErrPlayerNotFound
	} else {
		var curr_state string
		for state, threshold := range e.cfg.Mechanics.Status_States {
			if player.HP >= *threshold {
				curr_state = state
				break
			}
		}
		status, err := json.Marshal(StatusView{
			Hp:    player.HP,
			HpMax: e.cfg.Mechanics.Players_Hp,
			State: curr_state,
		})
		if err != nil {
			return "", protocol.ErrInternalError
		}
		return string(status), err
	}
}

func (e *Engine) Inventory(id uint64) (string, error) {
	type result struct {
		res string
		err error
	}
	reply := make(chan result, 1)

	e.actions <- func() {
		res, err := e.inventory(id)
		reply <- result{res, err}
	}
	res := <-reply
	return res.res, res.err
}

func (e *Engine) inventory(id uint64) (string, error) {
	player, ok := e.players[id]
	if !ok {
		return "", protocol.ErrPlayerNotFound
	}
	inv, err := json.Marshal(player.Inventory)
	if err != nil {
		return "", protocol.ErrInternalError
	}
	return string(inv), nil
}

func (e *Engine) Drop(id uint64, item_name string) error {
	reply := make(chan error, 1)

	e.actions <- func() {
		reply <- e.drop(id, item_name)
	}
	return <-reply
}

func (e *Engine) drop(id uint64, item_name string) error {
	player, ok := e.players[id]
	if !ok {
		return protocol.ErrPlayerNotFound
	}
	item_cnt, ok := player.Inventory[item_name]
	if item_cnt == 0 || !ok {
		return protocol.ErrItemNotInInventory
	}
	loc, ok := e.locations[player.Location]
	if !ok {
		return protocol.ErrLocationNotFound
	}
	player.Inventory[item_name] -= 1
	loc.Items[item_name] += 1
	return nil
}

func (e *Engine) Look(id uint64) (string, error) {
	type res struct {
		loc LookView
		err error
	}
	reply := make(chan res, 1)
	e.actions <- func() {
		loc, err := e.look(id)
		reply <- res{loc, err}
	}
	result := <-reply
	loc, err := json.Marshal(result.loc)
	if err != nil {
		return "", protocol.ErrInternalError
	}
	log.Print(e.players)
	return string(loc), result.err
}

func (e *Engine) look(id uint64) (LookView, error) {
	var res LookView
	player, ok := e.players[id]
	if !ok {
		return LookView{}, protocol.ErrPlayerNotFound
	}
	location, ok := e.locations[player.Location]
	if !ok {
		return LookView{}, protocol.ErrLocationNotFound
	}
	presentItems := make(map[string]uint64, 0)
	for itemName, itemCount := range location.Items {
		if itemCount >= 1 {
			presentItems[itemName] = itemCount
		}
	}
	playerNames := make([]string, 0, len(location.Players))
	for _, pid := range location.Players {
		if p, ok := e.players[pid]; ok {
			playerNames = append(playerNames, p.Name)
		}
	}
	res.Room = player.Location
	res.Items = presentItems
	res.Players = playerNames
	if location.NPCs != nil {
		res.NPCs = location.NPCs
	} else {
		res.NPCs = make(map[string]*NPCInstance, 0)
	}
	return res, nil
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
		return protocol.ErrPlayerNotFound
	}
	loc := player.Location
	item, ok := e.locations[loc].Items[item_name]
	log.Print(e.locations[loc].Items)
	if !ok || item <= 0 {
		return protocol.ErrItemNotFound
	} else {
		e.locations[loc].Items[item_name] -= 1
		player.Inventory[item_name] += 1
	}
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
	e.locations[e.startLoc].Players = append(e.locations[e.startLoc].Players, id)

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
	if _, exists := e.players[id]; exists {
		for _, loc := range e.locations {
			for i, uint := range loc.Players {
				if uint == id {
					loc.Players = append(loc.Players[:i], loc.Players[i+1:]...)
				}
			}
		}
		delete(e.players, id)
		return nil
	}
	return protocol.ErrPlayerNotFound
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
			Players: make([]uint64, 0),
			Items:   cfg.World.Locations[locname].Items,
			NPCs:    make(map[string]*NPCInstance, 0),
		}
		for npcType, npcNames := range cfg.World.Locations[locname].Npcs {
			for _, name := range npcNames {
				npcInstance := NPCInstance{
					Type:          npcType,
					HP:            cfg.Npcs[npcType].Stats.Hp,
					DialogueIndex: 0,
				}
				e.locations[locname].NPCs[name] = &npcInstance
			}
		}
	}
	go e.run()
	return e
}

func (e *Engine) Close() {
	close(e.actions)
}
