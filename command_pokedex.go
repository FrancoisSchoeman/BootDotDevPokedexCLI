package main

import (
	"fmt"
)

func commandPokedex(cfg *config, args ...string) error {
	if len(cfg.caughtPokemon) == 0 {
		fmt.Println("you have not caught any pokemon yet")
		return nil
	}

	fmt.Println("Your Pokedex:")
	for k := range cfg.caughtPokemon {
		fmt.Printf(" - %s\n", k)
	}

	return nil
}
