package pokefetch

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/6TiN06/pokedexcli/internal/pokecache"
)

type location struct {
	Name string `json:"name"`
	Url  string `json:"url"`
}

type response struct {
	Count    int        `json:"count"`
	Next     string     `json:"next"`
	Previous string     `json:"previous"`
	Results  []location `json:"results"`
}

func GetLocations(url string, c pokecache.Cache) (response, error) {
	if url == "" {
		url = "https://pokeapi.co/api/v2/location-area?limit=20"
	}

	var data []byte

	if cachedData, ok := c.Get(url); !ok {
		req, err := http.NewRequest("GET", url, nil)
		if err != nil {
			return response{}, fmt.Errorf("Request failure: %v\n", err)
		}

		client := &http.Client{}
		res, err := client.Do(req)
		if err != nil {
			return response{}, fmt.Errorf("Response failure: %v\n", err)
		}
		defer res.Body.Close()
		data, err = io.ReadAll(res.Body)
		if err != nil {
			return response{}, fmt.Errorf("Response Body read error: %v", err)
		}
		c.Add(url, data)
	} else {
		data = cachedData
	}

	var results response

	err := json.Unmarshal(data, &results)
	if err != nil {
		return response{}, fmt.Errorf("JSON Decode error: %v", err)
	}

	return results, nil
}
