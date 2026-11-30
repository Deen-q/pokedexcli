package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"math/rand"
	"net/http"
)

type Pokemon struct {
	ID      int    `json:"id"`
	Name    string `json:"name"`
	BaseExp int    `json:"base_experience"`
	Height  int    `json:"height"`
	Weight  int    `json:"weight"`
	Stats   []struct {
		BaseStat int `json:"base_stat"`
		Stat     struct {
			Name string `json:"name"` // hp
		} `json:"stat"`
	} `json:"stats"`

	Types []struct {
		Type struct {
			Name string // dragon
		} `json:"type"`
	} `json:"types"`
}

// nb for manually typing all of that out (above)!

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

		cfg.pokeClient.Add(url, data) // OLD: this is wrong, assuming I make a Pokedex?
		// silly! the client/cache is purely for avoiding repeat HTTP calls, irrelevant to a pokedex store!
	}

	pokemon := Pokemon{}
	err := json.Unmarshal(data, &pokemon)
	if err != nil {
		return err
	}

	fmt.Printf("Throwing a Pokeball at %s...\n", params[0])

	// fmt.Printf("Catch probability: %x\n", (1-(40/pokemon.BaseExp))*100)
	catchChance := 41.0 / float64(pokemon.BaseExp) * 100
	fmt.Printf("Catch probability: %.1f%%\n", catchChance)

	if pokemon.BaseExp <= 0 { // then coinflip?
		if rand.Intn(100)+1 < 51 {
			fmt.Printf("%s escaped!\n", params[0])
		} else {
			fmt.Printf("%s was caught!\n", params[0])
			cfg.caughtPokemon[pokemon.Name] = pokemon
		}
	}
	// probability := rand.Intn(100) + 1
	// if probability < 51 {
	if rand.Intn(pokemon.BaseExp) > 40 { // pikachu base_experience = 112, mewtwo = 306
		fmt.Printf("%s escaped!\n", params[0])
	} else {
		fmt.Printf("%s was caught!\n", params[0])
		cfg.caughtPokemon[pokemon.Name] = pokemon
	}

	return nil
}
