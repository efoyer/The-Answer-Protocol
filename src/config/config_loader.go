package config

import (
	"encoding/json"
	"errors"
	"fmt"
	"log"
	"os"
	"strings"

	"gopkg.in/yaml.v3"
)

func LoadConfig(path string) (*Config, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	dec := yaml.NewDecoder(file)
	dec.KnownFields(true)

	cfg := Config{}

	err = dec.Decode(&cfg)
	if err != nil {
		return nil, err
	}
	data, err := json.MarshalIndent(cfg, "", "  ")
	if err != nil {
		log.Fatal(err)
	}
	fmt.Println(string(data))
	return &cfg, nil
}

func ParseConfig(cfg *Config) (*Config, error) {
	if cfg == nil || len(cfg.World.Locations) == 0 {
		return nil, errors.New("WorldConfig cannot be empty!")
	}
	var validDirections = map[string]bool{
		"north": true,
		"east":  true,
		"south": true,
		"west":  true,
	}
	worldconfig := cfg.World
	for locname, loc := range worldconfig.Locations {
		if locname == "" {
			return nil, errors.New("location name is required")
		}
		if strings.TrimSpace(loc.Description) == "" {
			return nil, fmt.Errorf("location %q: description is required", locname)
		}
		if len(loc.Exits) == 0 {
			return nil, fmt.Errorf("location %q: locations should have at least ONE exit!", locname)
		}
		for dir, dirname := range loc.Exits {
			if !validDirections[dir] {
				return nil, fmt.Errorf("location %q: is not a valid direction %q", locname, dir)
			}
			_, ok := worldconfig.Locations[dirname]
			if !ok {
				return nil, fmt.Errorf("location %q. %q is not a valid exit", locname, dirname)
			}

		}
		for item := range cfg.World.Locations[locname].Items {
			_, ok := cfg.Items[item]
			if !ok {
				return nil, fmt.Errorf("location %q. %q is not a valid item", locname, item)
			}
		}
		for npcType, npc_names := range loc.Npcs {
			for _, name := range npc_names {
				if len(strings.TrimSpace(name)) < 1 {
					return nil, fmt.Errorf("location %q. NPC name is required", locname)
				}
			}
			_, ok := cfg.Npcs[npcType]
			if !ok {
				return nil, fmt.Errorf("location %q. NPC type is invalid", locname)
			}
		}
	}
	for npcType, npc := range cfg.Npcs {
		if npc.Base == npcType {
			return nil, fmt.Errorf("npc %q. cannot use itself as base", npcType)
		}
		if strings.TrimSpace(npc.Base) == "" {
			if strings.TrimSpace(npc.Description) == "" {
				return nil, fmt.Errorf("npc %q. Description is required", npcType)
			}
			if len(npc.Dialogue) < 1 {
				return nil, fmt.Errorf("npc %q. Dialogue is required", npcType)
			} else {
				for _, d := range npc.Dialogue {
					if strings.TrimSpace(d) == "" {
						return nil, fmt.Errorf("npc %q. Npc's dialogue cannot be an empty string", npcType)
					}
				}
			}
		} else {
			baseNpc, ok := cfg.Npcs[npc.Base]
			if !ok {
				return nil, fmt.Errorf("npc %q. Base is not a valid NPC", npcType)
			} else {
				if strings.TrimSpace(npc.Description) == "" {
					npc.Description = baseNpc.Description
				}
				if len(npc.Dialogue) < 1 {
					npc.Dialogue = baseNpc.Dialogue
				}
				if npc.Stats.Hp == 0 {
					npc.Stats.Hp = baseNpc.Stats.Hp
				}
			}
		}
		cfg.Npcs[npcType] = npc
	}
	_, ok := cfg.World.Locations[cfg.Mechanics.StartLoc]
	if !ok {
		return nil, fmt.Errorf("mechanic start_location. %q is not a valid start location", cfg.Mechanics.StartLoc)
	}
	_, ok = cfg.World.Locations[cfg.Mechanics.EndLoc]
	if !ok {
		return nil, fmt.Errorf("mechanic end_location. %q is not a valid end location", cfg.Mechanics.EndLoc)
	}
	if cfg.Mechanics.Players_Hp <= 0 {
		return nil, fmt.Errorf("mechanic players_hp. Players Hp should be greater than 0 (%v)", cfg.Mechanics.Players_Hp)
	}
	return cfg, nil
}
