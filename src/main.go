package main

import (
	"fmt"
	"log"
	"tap/src/config"
)

func main() {
	test, err := config.LoadConfig("config.yaml")
	if err != nil {
		log.Fatal(err)
	}

	for name, loc := range test.Locations {
		fmt.Printf("%s: npc=%s\n", name, loc.NPCS.Name)
	}
	// network.Run()
}
