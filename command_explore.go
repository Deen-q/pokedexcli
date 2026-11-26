package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
)

type LocationArea struct {
	ID                int    `json:"id"`
	Name              string `json:"name"`
	PokemonEncounters []struct {
		Pokemon struct {
			Name string `json:"name"`
			URL  string `json:"url"`
		} `json:"pokemon"`
	} `json:"pokemon_encounters"`
}

// can see the desire for separating the client code out now

// pass name of location, e.g., `explore pastoria-city-area`, from the list
func commandExplore(cfg *config, param []string) error {
	// i.e., pass startRepl 2 args, cfg + new one, but only use the new one here? // old

	// KEY QUESTION: how much of the previous call in map/mapb are we using, if any?
	if len(param) < 1 {
		return errors.New("params are empty")
	}

	baseUrl := "https://pokeapi.co/api/v2/location-area/"

	// v, hit := cfg.pokeClient.Get(*cfg.currentURL) // old
	v, hit := cfg.pokeClient.Get(baseUrl + param[0]) // OLD: need to handle if explore is used before map
	location := LocationArea{}
	if !hit {
		fmt.Println("fetching from network...")
		resp, err := http.Get(baseUrl + param[0]) // param -> [1:] of the input. Say, `pastoria-city-area`
		if err != nil {
			return err
		}

		if resp.StatusCode != 200 {
			return errors.New("Invalid location")
		}
		defer resp.Body.Close()

		body, err := io.ReadAll(resp.Body)
		if err != nil {
			return err
		}
		// dont need to interact with the cache I think // old

		json.Unmarshal(body, &location)
	}
	if hit {
		fmt.Println("fetching from cache...")
		if err := json.Unmarshal(v, &location); err != nil {
			return err
		}
	}

	fmt.Printf("Exploring %s...\n", param[0])

	for _, encounters := range location.PokemonEncounters {
		// fmt.Println(encounters.Pokemon.Name)
		fmt.Printf("- %s\n", encounters.Pokemon.Name)
	}

	return nil
}

// https://pokeapi.co/api/v2/location-area/3 -> {"name": "pastoria-city-area"}
// "pokemon_encounters" is right next to name:
// pokemon_encounters: [ {pokemon: {name: tentacruel, url: xyz} }, {pokemon: {name: etc etc}} ]

// see line 150 of pastoria-city-area.json for more

/*
Initial confusion points:
- first stuck with how the url here and the url in command_map.go are different shapes (ending in query string vs `pastoria-city-area`)
|-> which also lead to why I thought I needed 2 different caches, one for each shape. they would be unique keys in their own right!
- initial map -> 20 locations. loop over these, find a match...
|-> because I thought I needed to rely on a previous call, so I invented `currentURL` on the config struct
|-> instead, I just needed to rely solely on user input! Which I found myself via `locationToSearch := param[0]`
*/
