package config

type SpawnConfig struct {
	NPCType string `yaml:"npc_type"`
	Count   uint64 `yaml:"count"`
}

type NPCStats struct {
	Hp uint64 `yaml:"hp"`
}

type NPCConfig struct {
	Name        string   `yaml:"name"`
	Description string   `yaml:"description"`
	Dialogue    []string `yaml:"dialogue"`
	Location    []string `yaml:"locations"`
	Stats       NPCStats `yaml:"stats"`
}

type LocationConfig struct {
	Description string            `yaml:"description"`
	Exits       map[string]string `yaml:"exits"`
	Spawn       []SpawnConfig     `yaml:"spawns"`
	Items       map[string]uint64 `yaml:"items"`
}

type ItemConfig struct {
	Name        string `yaml:"name"`
	Description string `yaml:"description"`
	Obtainable  bool   `yaml:"obtainable"`
}

type MechanicConfig struct {
	StartLoc   string `yaml:"start_location"`
	EndLoc     string `yaml:"end_location"`
	Players_Hp uint64 `yaml:"players_hp"`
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
