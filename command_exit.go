package main

import (
	"errors"
	"fmt"
	"os"
)

// callback for exit command
func commandExit() error {
	fmt.Print("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return errors.New("Success: commandExit")
}

// "Commands in our REPL are just callback functions with no arguments, but that return an error"
