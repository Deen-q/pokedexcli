// package pokedex
package main

import (
	"fmt"
)

/* go build -> ./pokedexcli*/
func main() {
	fmt.Printf("Hello, World!")
	cleanInput("BULBASAUR chaRmanDR       squirtlE")
}

// func cleanInput(text string) []string {
// 	// mySlice := []string{}
// 	text = strings.ToLower(strings.TrimSpace(text))
// 	// mySlice = append(mySlice, strings.Fields(text))
// 	mySlice := strings.Fields(text)
// 	fmt.Println(mySlice)
// 	return mySlice
// }
