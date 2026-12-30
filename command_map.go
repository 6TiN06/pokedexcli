package main

import (
	"fmt"

	"github.com/6TiN06/pokedexcli/internal/pokefetch"
)

func commandMap(c *config, option string) error {
	locations, err := pokefetch.GetLocations(c.nextUrl, c.cache)
	if err != nil {
		return err
	}

	c.nextUrl = locations.Next
	c.previousUrl = locations.Previous

	for _, location := range locations.Results {
		fmt.Println(location.Name)
	}

	return nil
}
