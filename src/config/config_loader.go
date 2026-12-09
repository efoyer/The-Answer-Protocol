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
			return nil, errors.New("location name cannot be empty")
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

	}
	return cfg, nil
}
