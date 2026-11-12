package main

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
				// I thought new entries to config struct would break the above command objects?
			},
			"mapb": {
				name:        "mapb",
				description: "Paginates backwards for Pokemon locations",
				callback:    commandMapb,
				// I thought new entries to config struct would break the above command objects?
			},
		},
		// mutations for next/prevLocationsURL appear here I guess
	}
	startRepl(&cfg)
}
