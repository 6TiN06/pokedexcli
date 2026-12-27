package pokefetch

import (
	"encoding/json"
	"fmt"
	"net/http"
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

func GetLocations(url string) (response, error) {
	if url == "" {
		url = "https://pokeapi.co/api/v2/location-area?limit=20"
	}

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

	var results response

	decoder := json.NewDecoder(res.Body)
	err = decoder.Decode(&results)
	if err != nil {
		return response{}, fmt.Errorf("JSON Decode error: %v", err)
	}

	return results, nil
}
