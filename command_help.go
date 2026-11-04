package main

import (
	"errors"
	"fmt"
)

func commandHelp() error {
	// eventually make this iterate over the command registry
	// -> always be up-to-date with available commands
	displayMsg := `
	Welcome to the Pokedex!
	Usage:

	help: Displays a help message
	exit: Exit the Pokedex
	`
	fmt.Print(displayMsg + "\n")
	return errors.New("Success: commandHelp")
}
