package main

import (
	"fmt"
	"math/rand/v2"

	"github.com/6TiN06/pokedexcli/internal/pokefetch"
)

func commandCatch(cfg *config, option string) error {
	if _, ok := cfg.discovered[option]; !ok {
		fmt.Printf("%s is an undiscovered species. Explore more areas to find more pokemon!\n", option)
	} else if _, ok := cfg.pokedex[option]; ok {
		fmt.Printf("You've already caught %s!\n", option)
	} else {
		fmt.Printf("Throwing a Pokeball at %s...\n", option)

		pokemonInfo, err := pokefetch.CatchPokemon(cfg.cache, option)
		if err != nil {
			return fmt.Errorf("Fetching pokemon info error: %v\n", err)
		}

		elusiveness := pokemonInfo.BaseExperience
		const baseWeight = 10.0
		chance := baseWeight / (baseWeight + float64(elusiveness))

		if rand.Float64() < chance {
			// fmt.Printf("Chance of capture:%.2f\nChance of Elusion: %d\n", chance, pokemonInfo.BaseExperience)
			cfg.pokedex[option] = Pokemon(pokemonInfo)
			fmt.Printf("%s was caught!\n", option)
		} else {
			// fmt.Printf("Chance of capture:%.2f\nChance of Elusion: %d\n", chance, pokemonInfo.BaseExperience)
			fmt.Printf("%s escaped!\n", option)
		}
	}

	return nil
}
