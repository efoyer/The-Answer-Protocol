package config

import (
	"errors"
	"os"

	"gopkg.in/yaml.v3"
)

type NPCConfig struct {
	Name string `yaml:"name"`
}

type LocationConfig struct {
	NPCS NPCConfig `yaml:"NPCS"`
}

type WorldConfig struct {
	Locations map[string]LocationConfig `yaml:"locations"`
}

func LoadConfig(path string) (*WorldConfig, error) {
	file, err := os.Open(path)
	if err != nil {
		return nil, err
	}
	defer file.Close()

	dec := yaml.NewDecoder(file)
	dec.KnownFields(true)

	cfg := WorldConfig{}

	err = dec.Decode(&cfg)
	if err != nil {
		return nil, err
	}
	return &cfg, nil
}

func ParseConfig(cfg *WorldConfig) (*WorldConfig, error) {
	if cfg == nil {
		return cfg, errors.New("WorldConfig cannot be empty!")
	}
	return cfg, nil
}
