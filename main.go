package main

// import (
// 	"fmt"
// )

/* go build -> ./pokedexcli*/
func main() {
	cfg := config{
		// commands: // type needs to be stated, again??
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
		},
	}
	startRepl(&cfg)
}
