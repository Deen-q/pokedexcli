package main

import (
	"errors"
	"fmt"
)

func commandInspect(cfg *config, params []string) error {

	if len(params) < 1 {
		return errors.New("params are empty")
	}

	p, ok := cfg.caughtPokemon[params[0]]
	if !ok {
		fmt.Println("you have not caught that pokemon")
		return nil // to avoid an else block, for a guard check
	}
	fmt.Printf("Name: %s\n", p.Name)
	fmt.Printf("Height: %d\n", p.Height)
	fmt.Printf("Weight: %d\n", p.Weight)

	fmt.Println("Stats:")
	for _, stat := range p.Stats {
		fmt.Printf("  - %s: %d\n", stat.Stat.Name, stat.BaseStat)
	}

	fmt.Println("Types:") // "Type(s)" makes more sense but the prompt output doesnt expect it that way
	for _, t := range p.Types {
		fmt.Printf("  - %s\n", t.Type.Name)
	}

	return nil
}
