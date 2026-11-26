package main

import (
	"fmt"
	"os"
)

// callback for exit command
func commandExit(cfg *config, param []string) error {
	fmt.Print("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

// "Commands in our REPL are just callback functions with no arguments, but that return an error"
