package main

import (
	// "encoding/json"
	"errors"
	"fmt"
	"io"
	"math/rand"
	"net/http"
)

// type Pokemon struct {
// 	ID   int    `json:"id"`
// 	Name string `json:"name"`
// }

func commandCatch(cfg *config, params []string) error {
	if len(params) < 1 {
		return errors.New("no args")
	}

	url := "https://pokeapi.co/api/v2/pokemon/" + params[0]

	data, hit := cfg.pokeClient.Get(url)
	if !hit {
		resp, err := http.Get(url)
		if err != nil {
			return err
		}
		defer resp.Body.Close()

		if resp.StatusCode != 200 {
			return errors.New("invalid pokemon. consider the spelling")
		}

		data, err = io.ReadAll(resp.Body)
		// how does Go not get confused between both uses of `err`, in the same block?
		if err != nil {
			return err
		}

		cfg.pokeClient.Add(url, data) // this is wrong, assuming I make a Pokedex?
	}
	/* dont need to unmarshal into a struct if it's never being read? */
	// pokemon := Pokemon{}
	// err := json.Unmarshal(data, &pokemon)
	// if err != nil {
	// 	return err
	// }

	fmt.Printf("Throwing a Pokeball at %s...\n", params[0])
	// will need: map[string]Pokemon for caught pokemon, however the task doesnt include checking pokedex...

	probability := rand.Intn(100) + 1
	if probability < 51 {
		fmt.Printf("%s escaped!\n", params[0])
	} else {
		fmt.Printf("%s was caught!\n", params[0])
	}

	return nil
}

// ask when cant I use this syntax `err := json.Unmarshal(v, &location); err != nil`
