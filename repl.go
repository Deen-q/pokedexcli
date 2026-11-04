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
	"help": {
		name:        "help",
		description: "Displays a help message",
		callback:    commandHelp,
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
			// i := supportedCommands[firstCleanedWord]
			// if i.name == firstCleanedWord {

			// firstCleanedWord := cleanInput(userText)[0]
			var firstCleanedWord string
			if len(userText) == 0 {
				fmt.Print("no input detected\n")
			} else {
				firstCleanedWord = cleanInput(userText)[0]
			}
			command, found := supportedCommands[firstCleanedWord]
			if found {
				// 	// commandExit()
				// 	i.callback()
				command.callback()
			} else {
				fmt.Print("Unknown command\n")
			}
		} else {
			scanner.Err()
		}
	}
}

// go run . | tee repl.log
