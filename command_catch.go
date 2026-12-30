package main

import (
	"fmt"
	"math/rand"

	"github.com/6TiN06/pokedexcli/internal/pokefetch"
)

func commandCatch(cfg *config, option string) error {
	if _, ok := cfg.discovered[option]; !ok {
		fmt.Printf("%s is an undiscovered species. Explore more areas to find more pokemon!\n", option)
	} else if _, ok := cfg.pokedex[option]; ok {
		fmt.Printf("You've already caught %s!\n", option)
	} else {
		fmt.Printf("Throwing a pokeball at %s...\n", option)

		pokemonInfo, err := pokefetch.CatchPokemon(cfg.cache, option)
		if err != nil {
			return fmt.Errorf("Fetching pokemon info error: %v\n", err)
		}
		chance := pokemonInfo.BaseExperience
		if rand.Intn(chance+1) == 0 {
			cfg.pokedex[option] = Pokemon(pokemonInfo)
			fmt.Printf("%s was caught!\n", option)
		} else {
			fmt.Printf("%s escaped!", option)
		}
	}

	return nil
}
