package pokeapi

import (
	"encoding/json"
	"io"
	"net/http"
	"pokedex/internal/pokecache"
)

// Structural definition for map locations
type ShallowLocations struct {
	Count    int     `json:"count"`
	Next     *string `json:"next"`
	Previous *string `json:"previous"`
	Results  []struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"results"`
}

// Structural definition for a single location area detail
type LocationAreaDetail struct {
	PokemonEncounters []struct {
		Pokemon struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"pokemon"`
	} `json:"pokemon_encounters"`
}

// KEEP THIS FUNCTION FOR THE MAP COMMAND
func GetLocations(pageURL *string, cache *pokecache.Cache) (ShallowLocations, error) {
	url := "https://pokeapi.co/api/v2/location-area"
	if pageURL != nil {
		url = *pageURL
	}

	if cachedData, found := cache.Get(url); found {
		var locations ShallowLocations
		err := json.Unmarshal(cachedData, &locations)
		if err == nil {
			return locations, nil
		}
	}

	res, err := http.Get(url)
	if err != nil {
		return ShallowLocations{}, err
	}
	defer res.Body.Close()

	body, err := io.ReadAll(res.Body)
	if err != nil {
		return ShallowLocations{}, err
	}

	cache.Add(url, body)

	var locations ShallowLocations
	err = json.Unmarshal(body, &locations)
	if err != nil {
		return ShallowLocations{}, err
	}

	return locations, nil
}

// ADD THIS FUNCTION FOR THE EXPLORE COMMAND
func GetLocationArea(areaName string, cache *pokecache.Cache) (LocationAreaDetail, error) {
	url := "https://pokeapi.co/api/v2/location-area/" + areaName

	if cachedData, found := cache.Get(url); found {
		var detail LocationAreaDetail
		err := json.Unmarshal(cachedData, &detail)
		if err == nil {
			return detail, nil
		}
	}

	res, err := http.Get(url)
	if err != nil {
		return LocationAreaDetail{}, err
	}
	defer res.Body.Close()

	body, err := io.ReadAll(res.Body)
	if err != nil {
		return LocationAreaDetail{}, err
	}

	cache.Add(url, body)

	var detail LocationAreaDetail
	err = json.Unmarshal(body, &detail)
	if err != nil {
		return LocationAreaDetail{}, err
	}

	return detail, nil
}

type Pokemon struct {
	Name           string `json:"name"`
	BaseExperience int    `json:"base_experience"`
	Height         int    `json:"height"`
	Weight         int    `json:"weight"`
	Stats          []struct {
		BaseStat int `json:"base_stat"`
		Stat     struct {
			Name string `json:"name"`
		} `json:"stat"`
	} `json:"stats"`
	Types []struct {
		Type struct {
			Name string `json:"name"`
		} `json:"type"`
	} `json:"types"`
}

func GetPokemon(pokemonName string, cache *pokecache.Cache) (Pokemon, error) {
	url := "https://pokeapi.co/api/v2/pokemon/" + pokemonName

	if cachedData, found := cache.Get(url); found {
		var pokemon Pokemon
		err := json.Unmarshal(cachedData, &pokemon)
		if err == nil {
			return pokemon, nil
		}
	}

	res, err := http.Get(url)
	if err != nil {
		return Pokemon{}, err
	}
	defer res.Body.Close()

	body, err := io.ReadAll(res.Body)
	if err != nil {
		return Pokemon{}, err
	}

	cache.Add(url, body)

	var pokemon Pokemon
	err = json.Unmarshal(body, &pokemon)
	if err != nil {
		return Pokemon{}, err
	}

	return pokemon, nil
}
