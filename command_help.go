package main

import "fmt"

func commandHelp(cfg *config, args ...string) error {
	fmt.Printf(`Welcome to the Pokedex!
Usage:

`)

	commands := getCommands()
	for _, v := range commands {
		fmt.Printf("%s: %s\n", v.name, v.description)
	}

	return nil
}
