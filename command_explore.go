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
func commandExplore(cfg *config, params []string) error {
	// i.e., pass startRepl 2 args, cfg + new one, but only use the new one here? // old

	// KEY QUESTION: how much of the previous call in map/mapb are we using, if any?
	if len(params) < 1 {
		return errors.New("params are empty")
	}

	url := "https://pokeapi.co/api/v2/location-area/" + params[0] // param -> [1:] of the input. Say, `pastoria-city-area`

	// get the bytes - from `v` or `body`:
	v, hit := cfg.pokeClient.Get(url) // `data` is a better name than `v`, because it has a long lifetime
	location := LocationArea{}
	if !hit {
		fmt.Println("fetching from network...")
		resp, err := http.Get(url)
		if err != nil {
			return err // if it failed, it never made a network request -> dont need defer yet
		}
		// close connection when done:
		defer resp.Body.Close() // perfect spot, right after error check

		if resp.StatusCode != 200 {
			return errors.New("invalid location")
		}
		// defer resp.Body.Close() // OLD: close would never reach if error is != 200, BECAUSE of the return(s)!

		// body: JSON bytes from the API, as a local variable
		body, err := io.ReadAll(resp.Body)
		if err != nil {
			return err
		}

		cfg.pokeClient.Add(url, body)

		// bytes into struct:
		if err := json.Unmarshal(body, &location); err != nil {
			return err
		}
	}
	if hit { // optional: reassign v to body (`v, err = io.ReadAll(resp.Body)`), then only 1 .Unmarshal is needed
		fmt.Println("fetching from cache...")
		if err := json.Unmarshal(v, &location); err != nil {
			return err
		}
	}

	fmt.Printf("Exploring %s...\n", params[0])

	for _, encounters := range location.PokemonEncounters {
		// fmt.Println(encounters.Pokemon.Name)
		fmt.Printf("- %s\n", encounters.Pokemon.Name)
	}

	return nil
}

/*
Initial confusion points:
- first stuck with how the url here and the url in command_map.go are different shapes (ending in query string vs `pastoria-city-area`)
|-> which also lead to why I thought I needed 2 different caches, one for each shape. they would be unique keys in their own right!
- initial map -> 20 locations. loop over these, find a match...
|-> because I thought I needed to rely on a previous call, so I invented `currentURL` on the config struct
|-> instead, I just needed to rely solely on user input! Which I found myself via `locationToSearch := param[0]`
*/

/*
Note(s):
- technically, `params` is correct, but `args` is preferred because:
|-> CONVENTION: Go's built-in os.Args holds command-line words, and my REPL is a small command line. Readers expect args
|-> CONTENTS DESCRIPTION: `args` tells you what's inside (user-supplied values). Naming it `params` mostly tells you where it's declared, and every input in a signature is a parameter, cfg included
*/
