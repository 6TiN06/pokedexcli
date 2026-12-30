package main

import (
	"fmt"

	"github.com/6TiN06/pokedexcli/internal/pokefetch"
)

func commandExplore(c *config, option string) error {
	if option == "" {
		c.commands["help"].callback(c, "")
	}
	pokemons, err := pokefetch.GetPokemon(c.cache, option)
	if err != nil {
		return fmt.Errorf("Pokemon retrieval failed: %v", err)
	}

	fmt.Printf("Exploring %s area...\n", option)
	fmt.Println("Found Pokemon:")

	for _, pokemon := range pokemons {
		c.discovered[pokemon.Name] = 1
		fmt.Printf(" - %s\n", pokemon.Name)
	}

	return nil
}
