package main

import (
	"time"

	"github.com/6TiN06/pokedexcli/internal/pokecache"
)

func main() {
	cfg := config{
		commands: map[string]cliCommand{
			"exit": {
				name:        "exit",
				description: "Exit the Pokedex",
				callback:    commandExit,
			},
			"help": {
				name:        "help",
				description: "Display a help message",
				callback:    commandHelp,
			},
			"map": {
				name:        "map",
				description: "Display the next 20 locations",
				callback:    commandMap,
			},
			"mapb": {
				name:        "mapb",
				description: "Display the previous 20 locations",
				callback:    commandMapb,
			},
			"explore": {
				name:        "explore",
				description: "Explore a location and find pokemon! 'explore <area-to-explore>'",
				callback:    commandExplore,
			},
			"catch": {
				name:        "catch",
				description: "Catch yourself a pokemon!!",
				callback:    commandCatch,
			},
		},
		cache:       pokecache.NewCache(5 * time.Minute),
		discovered:  map[string]int{},
		pokedex:     map[string]Pokemon{},
		nextUrl:     "",
		previousUrl: "",
	}

	startRepl(&cfg)
}
