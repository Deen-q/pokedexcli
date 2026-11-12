package main

import (
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
)

type LocationAreas struct {
	Count int     `json:"count"`
	Next  *string `json:"next"`
	// Previous any    `json:"previous"`
	Previous *string `json:"previous"`
	Results  []struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"results"`
}

func commandMap(cfg *config) error {
	// cfg *config is referencing THE EXACT SAME instance, which can be mutated
	// and available for the next call
	locations := LocationAreas{}

	var url string
	if cfg.nextLocationsURL == nil { // program start = never been set = nil
		url = "https://pokeapi.co/api/v2/location-area/"
	} else {
		// url = *locations.Next // not this one, we need it from state
		url = *cfg.nextLocationsURL
	}

	// resp, err := http.Get("https://pokeapi.co/api/v2/location-area/")
	resp, err := http.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()
	// fmt.Println(resp)
	// unsure when res, err is used vs just err
	// unsure how to go from *http.Response to []byte
	// err = json.Unmarshal(resp, &locations)

	/// resp isnt the data, but a stream, readable via resp.Body
	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}

	json.Unmarshal(body, &locations)
	for _, loc := range locations.Results { // the '-' has an error for some reason?
		fmt.Println(loc.Name)
	}
	// after successful fetch:
	cfg.nextLocationsURL = locations.Next
	cfg.prevLocationsURL = locations.Previous

	return nil
}

// "Commands in our REPL are just callback functions with no arguments, but that return an error"

func commandMapb(cfg *config) error {
	locations := LocationAreas{}

	url := ""
	if cfg.prevLocationsURL == nil {
		return errors.New("you're on the first page")
	} else {
		url = *cfg.prevLocationsURL
	}

	resp, err := http.Get(url)
	if err != nil {
		return err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return err
	}
	json.Unmarshal(body, &locations)
	for _, loc := range locations.Results {
		fmt.Println(loc.Name)
	}
	// after successful fetch:
	cfg.prevLocationsURL = locations.Previous
	cfg.nextLocationsURL = locations.Next

	return nil
}
