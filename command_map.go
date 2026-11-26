package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
)

type LocationAreas struct {
	Count    int     `json:"count"`
	Next     *string `json:"next"`
	Previous *string `json:"previous"`
	Results  []struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"results"`
}

func commandMap(cfg *config, param []string) error {
	// cfg *config is referencing THE EXACT SAME instance, which can be mutated and available for the next call
	locations := LocationAreas{} // manual store for next/prev

	//call network, read bytes, save via cache.Add(url, bytes), unmarshal, loop print
	url := "https://pokeapi.co/api/v2/location-area/"
	if cfg.nextLocationsURL != nil { // program start = never been set = nil
		url = *cfg.nextLocationsURL
	}

	// v == val == []bytes
	v, hit := cfg.pokeClient.Get(url) // client has the cache
	if hit {
		fmt.Println("fetching from cache...")
		// decoding into a pointer &locations, doesnt return decoded data, only an error/nil value; does write directly into &locations memory address, and returns nil to show success
		// fn sig: func Unmarshal(data []byte, v any) error
		if err := json.Unmarshal(v, &locations); err != nil {
			return err
		}
	}
	if !hit {
		fmt.Println("fetching from network...")
		resp, err := http.Get(url)
		if err != nil {
			return err
		}
		defer resp.Body.Close()

		// resp isnt the data, but a stream, readable via resp.Body
		// resp is *http.Response pointer, a struct containing several other things including .Body
		body, err := io.ReadAll(resp.Body)
		if err != nil {
			return err
		}

		cfg.pokeClient.Add(url, body)
		// resp.Body is kinda []bytes; specifically a io.ReadCloser stream

		json.Unmarshal(body, &locations)
	}

	for _, loc := range locations.Results {
		fmt.Println(loc.Name)
	}
	cfg.nextLocationsURL = locations.Next
	cfg.prevLocationsURL = locations.Previous

	return nil
}

// "Commands in our REPL are just callback functions with no arguments, but that return an error"

func commandMapb(cfg *config, param []string) error {
	locations := LocationAreas{}

	url := ""
	if cfg.prevLocationsURL == nil {
		return errors.New("you're on the first page")
	} else {
		url = *cfg.prevLocationsURL
	}

	v, hit := cfg.pokeClient.Get(url)
	if hit {
		fmt.Println("fetching from cache...")
		if err := json.Unmarshal(v, &locations); err != nil {
			return err
		}
	}

	if !hit {
		fmt.Println("fetching from network...")
		resp, err := http.Get(url)
		if err != nil {
			return err
		}
		defer resp.Body.Close()

		body, err := io.ReadAll(resp.Body)
		if err != nil {
			return err
		}

		cfg.pokeClient.Add(url, body)

		json.Unmarshal(body, &locations)
	}
	for _, loc := range locations.Results {
		fmt.Println(loc.Name)
	}
	cfg.prevLocationsURL = locations.Previous
	cfg.nextLocationsURL = locations.Next

	return nil
}

/* Old attempt:
// interval := time.Second * 60 * 5
	// ch := pokecache.NewCache(interval)

	// // check cache before making request
	// // v, ok := ch.Get(locations.Results)
	// for key := range locations.Results {
	// 	v, ok := ch.Get(string(key))
	// 	if !ok {
	// 		// miss? copy and paste http code here?
	// 		errors.New("no hit: cache does not contain key")
	// 	}
	// 	if ok {
	// 		// hit. unmarshall WHERE?
	// 		json.Unmarshal(v, &locations)
	// 	}
	// }
*/
