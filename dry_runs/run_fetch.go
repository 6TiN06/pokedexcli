package main

import (
	"fmt"
	"time"

	fetch "github.com/6TiN06/pokedexcli/internal/pokefetch"
	cache "github.com/6TiN06/pokedexcli/internal/pokecache"
)

func main() {
	cacheR := cache.NewCache(1 * time.Minute) 
	locations, err := fetch.GetLocations("", cacheR)
	fmt.Println(err)
	fmt.Println(locations)
	if err != nil {
		fmt.Errorf("Error running fetch: %v", err)
	}
	for _, location := range locations.Results {
		fmt.Print(location)
	}

}
