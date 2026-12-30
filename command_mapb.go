package main

import (
	"fmt"

	"github.com/6TiN06/pokedexcli/internal/pokefetch"
)

func commandMapb(c *config, option string) error {
	if c.nextUrl == "" && c.previousUrl == "" {
		fmt.Println("Call 'map' to get areas list")
		return nil
	} else if c.nextUrl != "" && c.previousUrl == "" {
		fmt.Println("you're on the first page")
		return nil
	}

	locations, err := pokefetch.GetLocations(c.previousUrl, c.cache)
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
