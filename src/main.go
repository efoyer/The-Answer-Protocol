package main

import (
	"log"
	"tap/src/config"
	"tap/src/engine"
	"tap/src/network"
)

func main() {
	cfg, err := config.LoadConfig("config.yaml")
	if err != nil {
		log.Fatalf("LoadConfig Error: %v", err)
	}
	cfg, err = config.ParseConfig(cfg)
	if err != nil {
		log.Fatalf("ParseConfig Error: %v", err)
	}
	e := engine.NewEngine(cfg)
	network.Run(e)
	e.Close()
}
