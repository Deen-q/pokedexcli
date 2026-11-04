package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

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
			fmt.Printf("Your command was: %s\n", cleanInput(userText)[0])
		} else {
			scanner.Err()
		}
	}
}
