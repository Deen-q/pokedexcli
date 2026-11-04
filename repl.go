package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

type cliCommand struct {
	name        string
	description string
	callback    func() error
}

var supportedCommands = map[string]cliCommand{
	"exit": {
		name:        "exit",
		description: "Exit the Pokedex",
		callback:    commandExit,
	},
}

func cleanInput(text string) []string {
	// mySlice := []string{}
	text = strings.ToLower(strings.TrimSpace(text))
	// mySlice = append(mySlice, strings.Fields(text))
	mySlice := strings.Fields(text)
	// fmt.Println(mySlice) // this piece of shit line was failing the lesson
	return mySlice
}

func startRepl() {
	scanner := bufio.NewScanner(os.Stdin)
	// scanner.Scan -> block+wait until user input
	for {
		fmt.Print("Pokedex > ")
		if scanner.Scan() {
			userText := scanner.Text()
			// strings are iterable right?
			// fmt.Printf("Your command was: %s\n", cleanInput(userText)[0])

			// i := supportedCommands["exit"].name
			firstCleanedWord := cleanInput(userText)[0]
			i := supportedCommands[firstCleanedWord]
			if i.name == firstCleanedWord {
				// commandExit()
				i.callback()
			} else {
				fmt.Print("Unknown command")
			}
		} else {
			scanner.Err()
		}
	}
}
