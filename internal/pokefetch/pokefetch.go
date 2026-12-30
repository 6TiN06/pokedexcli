package pokefetch

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"

	"github.com/6TiN06/pokedexcli/internal/pokecache"
)

type Location struct {
	Name string `json:"name"`
	Url  string `json:"url"`
}

type response struct {
	Count    int        `json:"count"`
	Next     string     `json:"next"`
	Previous string     `json:"previous"`
	Results  []Location `json:"results"`
}

type pokemon struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

type Area struct {
	ID                   int    `json:"id"`
	Name                 string `json:"name"`
	GameIndex            int    `json:"game_index"`
	EncounterMethodRates []struct {
		EncounterMethod struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"encounter_method"`
		VersionDetails []struct {
			Rate    int `json:"rate"`
			Version struct {
				Name string `json:"name"`
				URL  string `json:"url"`
			} `json:"version"`
		} `json:"version_details"`
	} `json:"encounter_method_rates"`
	Location struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"location"`
	Names []struct {
		Name     string `json:"name"`
		Language struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"language"`
	} `json:"names"`
	PokemonEncounters []struct {
		Pokemon struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"pokemon"`
		VersionDetails []struct {
			Version struct {
				Name string `json:"name"`
				URL  string `json:"url"`
			} `json:"version"`
			MaxChance        int `json:"max_chance"`
			EncounterDetails []struct {
				MinLevel int `json:"min_level"`
				MaxLevel int `json:"max_level"`
				Chance   int `json:"chance"`
				Method   struct {
					Name string `json:"name"`
					URL  string `json:"url"`
				} `json:"method"`
				ConditionValues []any `json:"condition_values"`
				PokemonDetails  any   `json:"pokemon_details"`
			} `json:"encounter_details"`
		} `json:"version_details"`
	} `json:"pokemon_encounters"`
}

type Pokemon struct {
	ID             int    `json:"id"`
	Name           string `json:"name"`
	BaseExperience int    `json:"base_experience"`
	Height         int    `json:"height"`
	IsDefault      bool   `json:"is_default"`
	Order          int    `json:"order"`
	Weight         int    `json:"weight"`
	Abilities      []struct {
		IsHidden bool `json:"is_hidden"`
		Slot     int  `json:"slot"`
		Ability  struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"ability"`
	} `json:"abilities"`
	PastAbilities []struct {
		Generation struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"generation"`
		Abilities []struct {
			IsHidden bool `json:"is_hidden"`
			Slot     int  `json:"slot"`
			Ability  any  `json:"ability"`
		} `json:"abilities"`
	} `json:"past_abilities"`
	Forms []struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"forms"`
	GameIndices []struct {
		GameIndex int `json:"game_index"`
		Version   struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"version"`
	} `json:"game_indices"`
	HeldItems              []any  `json:"held_items"`
	LocationAreaEncounters string `json:"location_area_encounters"`
	Moves                  []struct {
		Move struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"move"`
		VersionGroupDetails []struct {
			LevelLearnedAt int `json:"level_learned_at"`
			VersionGroup   struct {
				Name string `json:"name"`
				URL  string `json:"url"`
			} `json:"version_group"`
			MoveLearnMethod struct {
				Name string `json:"name"`
				URL  string `json:"url"`
			} `json:"move_learn_method"`
			Order            any `json:"order"`
			EnhancementLevel any `json:"enhancement_level"`
		} `json:"version_group_details"`
	} `json:"moves"`
	Species struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"species"`
	Sprites struct {
		Other struct {
			Home struct {
				FrontShiny       string `json:"front_shiny"`
				FrontFemale      any    `json:"front_female"`
				FrontDefault     string `json:"front_default"`
				FrontShinyFemale any    `json:"front_shiny_female"`
			} `json:"home"`
			Showdown struct {
				BackShiny        string `json:"back_shiny"`
				BackFemale       any    `json:"back_female"`
				FrontShiny       string `json:"front_shiny"`
				BackDefault      string `json:"back_default"`
				FrontFemale      any    `json:"front_female"`
				FrontDefault     string `json:"front_default"`
				BackShinyFemale  any    `json:"back_shiny_female"`
				FrontShinyFemale any    `json:"front_shiny_female"`
			} `json:"showdown"`
		} `json:"other"`
		Versions struct {
			GenerationI struct {
				Yellow struct {
					BackGbc              string `json:"back_gbc"`
					BackGray             string `json:"back_gray"`
					FrontGbc             string `json:"front_gbc"`
					FrontGray            string `json:"front_gray"`
					BackDefault          string `json:"back_default"`
					FrontDefault         string `json:"front_default"`
					BackTransparent      string `json:"back_transparent"`
					FrontTransparent     string `json:"front_transparent"`
					BackTransparentGray  string `json:"back_transparent_gray"`
					FrontTransparentGray string `json:"front_transparent_gray"`
				} `json:"yellow"`
				RedBlue struct {
					BackGray             string `json:"back_gray"`
					FrontGray            string `json:"front_gray"`
					BackDefault          string `json:"back_default"`
					FrontDefault         string `json:"front_default"`
					BackTransparent      string `json:"back_transparent"`
					FrontTransparent     string `json:"front_transparent"`
					BackTransparentGray  string `json:"back_transparent_gray"`
					FrontTransparentGray string `json:"front_transparent_gray"`
				} `json:"red-blue"`
			} `json:"generation-i"`
			GenerationV struct {
				Icons struct {
					Animated struct {
						FrontDefault string `json:"front_default"`
					} `json:"animated"`
					FrontDefault string `json:"front_default"`
				} `json:"icons"`
				BlackWhite struct {
					Animated struct {
						BackShiny        string `json:"back_shiny"`
						BackFemale       any    `json:"back_female"`
						FrontShiny       string `json:"front_shiny"`
						BackDefault      string `json:"back_default"`
						FrontFemale      any    `json:"front_female"`
						FrontDefault     string `json:"front_default"`
						BackShinyFemale  any    `json:"back_shiny_female"`
						FrontShinyFemale any    `json:"front_shiny_female"`
					} `json:"animated"`
					BackShiny        string `json:"back_shiny"`
					BackFemale       any    `json:"back_female"`
					FrontShiny       string `json:"front_shiny"`
					BackDefault      string `json:"back_default"`
					FrontFemale      any    `json:"front_female"`
					FrontDefault     string `json:"front_default"`
					BackShinyFemale  any    `json:"back_shiny_female"`
					FrontShinyFemale any    `json:"front_shiny_female"`
				} `json:"black-white"`
			} `json:"generation-v"`
		} `json:"versions"`
		BackShiny        string `json:"back_shiny"`
		BackFemale       any    `json:"back_female"`
		FrontShiny       string `json:"front_shiny"`
		BackDefault      string `json:"back_default"`
		FrontFemale      any    `json:"front_female"`
		FrontDefault     string `json:"front_default"`
		BackShinyFemale  any    `json:"back_shiny_female"`
		FrontShinyFemale any    `json:"front_shiny_female"`
	} `json:"sprites"`
	Cries struct {
		Latest string `json:"latest"`
		Legacy string `json:"legacy"`
	} `json:"cries"`
	Stats []struct {
		BaseStat int `json:"base_stat"`
		Effort   int `json:"effort"`
		Stat     struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"stat"`
	} `json:"stats"`
	PastStats []struct {
		Generation struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"generation"`
		Stats []struct {
			BaseStat int `json:"base_stat"`
			Effort   int `json:"effort"`
			Stat     struct {
				Name string `json:"name"`
				URL  string `json:"url"`
			} `json:"stat"`
		} `json:"stats"`
	} `json:"past_stats"`
	Types []struct {
		Slot int `json:"slot"`
		Type struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"type"`
	} `json:"types"`
	PastTypes []any `json:"past_types"`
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

func GetPokemon(c pokecache.Cache, area string) ([]pokemon, error) {
	url := "https://pokeapi.co/api/v2/location-area/" + area

	var data []byte

	if cachedData, ok := c.Get(url); !ok {
		req, err := http.NewRequest("GET", url, nil)
		if err != nil {
			return []pokemon{}, fmt.Errorf("Request failure: %v\n", err)
		}

		client := &http.Client{}
		res, err := client.Do(req)
		if err != nil {
			return []pokemon{}, fmt.Errorf("Response failure: %v\n", err)
		}
		defer res.Body.Close()
		data, err = io.ReadAll(res.Body)
		if err != nil {
			return []pokemon{}, fmt.Errorf("Response Body read error: %v", err)
		}
		c.Add(url, data)
	} else {
		data = cachedData
	}

	var areaInfo Area
	var results []pokemon

	err := json.Unmarshal(data, &areaInfo)
	if err != nil {
		return []pokemon{}, fmt.Errorf("JSON Decode error: %v", err)
	}

	for _, entry := range areaInfo.PokemonEncounters {
		results = append(results, entry.Pokemon)
	}

	return results, nil
}

func CatchPokemon(c pokecache.Cache, pokemonName string) (Pokemon, error) {
	url := "https://pokeapi.co/api/v2/location-area/" + pokemonName

	var data []byte

	if cachedData, ok := c.Get(url); !ok {
		req, err := http.NewRequest("GET", url, nil)
		if err != nil {
			return Pokemon{}, fmt.Errorf("Request failure: %v\n", err)
		}

		client := &http.Client{}
		res, err := client.Do(req)
		if err != nil {
			return Pokemon{}, fmt.Errorf("Response failure: %v\n", err)
		}
		defer res.Body.Close()
		data, err = io.ReadAll(res.Body)
		if err != nil {
			return Pokemon{}, fmt.Errorf("Response Body read error: %v", err)
		}
		c.Add(url, data)
	} else {
		data = cachedData
	}

	var pokemonInfo Pokemon

	err := json.Unmarshal(data, &pokemonInfo)
	if err != nil {
		return Pokemon{}, fmt.Errorf("JSON Decode error: %v", err)
	}

	return pokemonInfo, nil
}
