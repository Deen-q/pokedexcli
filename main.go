package main

import (
	"pokedexcli/internal/pokecache"
	"time"
)

/* `go build` then -> `./pokedexcli` */
// or just `go run`
func main() {
	/*
		A struct that lives for the entire life of the program and outside
		the startRepl function i.e., right here. So we need to hand a pointer
		to the struct on every command.
		The same instance is passed into every command call (every loop iteration
		of startRepl) - because startRepl holds cfg *config!
	*/
	interval := time.Second * 60 * 5
	cfg := config{
		commands: map[string]cliCommand{
			"exit": {
				name:        "exit",
				description: "Exit the Pokedex",
				callback:    commandExit,
			},
			"help": {
				name:        "help",
				description: "Displays a help message",
				callback:    commandHelp,
			},
			// See above comment
			// map in the REPL calls commandMap fresh every time, with no memory
			"map": {
				name:        "map",
				description: "Displays Pokemon locations",
				callback:    commandMap,
			},
			"mapb": {
				name:        "mapb",
				description: "Paginates backwards for Pokemon locations",
				callback:    commandMapb,
			},
			"explore": {
				name:        "explore",
				description: "Lists all Pokemon in a stated location",
				callback:    commandExplore,
			},
			"catch": {
				name:        "catch",
				description: "Attempts to catch a Pokemon",
				callback:    commandCatch,
			},
			"inspect": {
				name:        "inspect",
				description: "Inspects a caught Pokemon",
				callback:    commandInspect,
			},
		},
		pokeClient:    pokecache.NewCache(interval),
		caughtPokemon: make(map[string]Pokemon), // must be defined to avoid a panic #mapsInGo
		// mutations for next/prevLocationsURL appear here
	}
	startRepl(&cfg)
}

/*
interval := time.Second * 60 * 5
	ch := pokecache.NewCache(interval)

	// check cache before making request
	// v, ok := ch.Get(locations.Results)
	for key := range locations.Results {
		v, ok := ch.Get(string(key))
		if !ok {
			// miss? copy and paste http code here?
			errors.New("no hit: cache does not contain key")
		}
		if ok {
			// hit. unmarshall WHERE?
			json.Unmarshal(v, &locations)
		}
	}

*/
