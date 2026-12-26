package main

import (
	"fmt"

	"github.com/6TiN06/pokedexcli/internal/fetch"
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
