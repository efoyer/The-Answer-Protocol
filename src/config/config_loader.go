package config

import (
	"errors"
	"fmt"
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
		if len(loc.Spawn) > 0 {
			for _, npctype := range loc.Spawn {
				_, ok := cfg.Npcs[npctype.NPCType]
				if !ok {
					return nil, fmt.Errorf("location %q. %q is not a valid npc type", locname, npctype.NPCType)
				}
			}
		}
		for item := range cfg.World.Locations[locname].Items {
			_, ok := cfg.Items[item]
			if !ok {
				return nil, fmt.Errorf("location %q. %q is not a valid item", locname, item)
			}
		}
	}
	for npc_type, npc := range cfg.Npcs {
		if len(strings.TrimSpace(npc.Name)) < 1 {
			return nil, fmt.Errorf("npc %q. Name is required", npc_type)
		}
		if len(strings.TrimSpace(npc.Description)) < 1 {
			return nil, fmt.Errorf("npc %q. Description is required", npc_type)
		}
		if len(npc.Dialogue) < 1 {
			return nil, fmt.Errorf("npc %q. Dialogue is required", npc_type)
		} else {
			for _, d := range npc.Dialogue {
				if strings.TrimSpace(d) == "" {
					return nil, fmt.Errorf("npc %q. Npc's dialogue cannot be an empty string", npc_type)
				}
			}
		}
		if len(npc.Location) < 1 {
			return nil, fmt.Errorf("npc %q. Location is required", npc_type)
		}
		for _, loc := range npc.Location {
			_, ok := cfg.World.Locations[loc]
			if strings.TrimSpace(loc) == "" {
				return nil, fmt.Errorf("npc %q. Location name cannot be an empty string", npc_type)
			}
			if !ok {
				return nil, fmt.Errorf("npc %q. %v is not a valid location", npc_type, loc)
			}
		}
		if npc.Stats.Hp <= 0 {
			return nil, fmt.Errorf("npc %q. Hps should be greater than 0", npc_type)
		}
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
