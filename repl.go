package main

import (
	"bufio"
	"fmt"
	"os"
	"pokedexcli/internal/pokecache"
	"strings"
)

type cliCommand struct {
	name        string
	description string
	callback    func(*config, []string) error
}

func cleanInput(text string) []string {
	output := strings.ToLower(text)
	// .Fields splits the string on any whitespace and ignores leading/trailing spaces
	return strings.Fields(output)
}

type config struct {
	// cache related: REPL + it's commands
	commands map[string]cliCommand // pretty weird to me considering this will have to be defined again in cfg
	// at first I was confused: I cant add more fields in main.go, because it breaches the config shape
	// not required to initialize nextLocationsURL or prevLocationsURL — Go automatically sets them to nil (in this case, at the end of cfg in main.go)
	nextLocationsURL *string
	prevLocationsURL *string
	pokeClient       *pokecache.Cache
	caughtPokemon    map[string]Pokemon
}

func startRepl(cfg *config) {
	scanner := bufio.NewScanner(os.Stdin)
	// scanner.Scan -> block+wait until user input
	for {
		fmt.Print("Pokedex > ")
		if scanner.Scan() {
			userText := scanner.Text()

			var firstCleanedWord string
			var paramsSlice []string
			if len(userText) == 0 {
				fmt.Print("no input detected\n")
			} else {
				firstCleanedWord = cleanInput(userText)[0]
				paramsSlice = cleanInput(userText)[1:]
			}

			// command, found := supportedCommands[firstCleanedWord]
			command, found := cfg.commands[firstCleanedWord] // e.g., "exit"
			// paramsSlice := make([]string, 0) // still unsure when to use either
			// paramsSlice := []string{}
			if found {
				// doesnt apply here: "if found AND no error, do the thing"
				err := command.callback(cfg, paramsSlice) // !!! runs regardless of being assigned or not!
				// an err is the result of the callback. precon check is thus irrelevant
				if err != nil {
					fmt.Println(err)
				}
			} else {
				fmt.Print("Unknown command\n")
			}
		} else {
			scanner.Err()
		}
	}
}

// go run . | tee repl.log
