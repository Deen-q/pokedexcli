package main

import (
	"fmt"
	"strings"
)

func cleanInput(text string) []string {
	// mySlice := []string{}
	text = strings.ToLower(strings.TrimSpace(text))
	// mySlice = append(mySlice, strings.Fields(text))
	mySlice := strings.Fields(text)
	fmt.Println(mySlice)
	return mySlice
}
