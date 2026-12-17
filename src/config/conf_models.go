package config

type NPCStats struct {
	Hp uint64 `yaml:"hp"`
}

type NPCConfig struct {
	Base        string   `yaml:"base"`
	Description string   `yaml:"description"`
	Dialogue    []string `yaml:"dialogue"`
	Stats       NPCStats `yaml:"stats"`
}

type LocationConfig struct {
	Description string              `yaml:"description"`
	Exits       map[string]string   `yaml:"exits"`
	Items       map[string]uint64   `yaml:"items"`
	Npcs        map[string][]string `yaml:"npcs"`
}

type ItemConfig struct {
	Description string `yaml:"description"`
	Obtainable  bool   `yaml:"obtainable"`
}

type MechanicConfig struct {
	StartLoc      string             `yaml:"start_location"`
	EndLoc        string             `yaml:"end_location"`
	Players_Hp    uint64             `yaml:"players_hp"`
	Status_States map[string]*uint64 `yaml:"status_states"`
}

type WorldConfig struct {
	Locations map[string]LocationConfig `yaml:"locations"`
}

type Config struct {
	World     WorldConfig           `yaml:"world"`
	Items     map[string]ItemConfig `yaml:"items"`
	Npcs      map[string]NPCConfig  `yaml:"npcs"`
	Mechanics MechanicConfig        `yaml:"mechanics"`
}
