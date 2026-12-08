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
		fmt.Printf("%s: size=%v npc=%s\n", name, loc.Size, loc.NPCS.Name)
	}
	// network.Run()
}
