package main

import (
	"fmt"

	fetch "github.com/6TiN06/pokedexcli/internal/pokefetch"
)

func main() {
	locations, err := fetch.GetLocations("")
	if err != nil {
		fmt.Errorf("Error running fetch: %v", err)
	}
	for _, location := range locations.Results {
		fmt.Print(location)
	}

}
