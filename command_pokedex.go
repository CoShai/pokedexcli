package main

import (
	"fmt"
)

func commandPokedex(config *Config) error {
	if len(config.userCaughtPokemon) == 0 {
		fmt.Println("You didn't catch pokemon yet!")
		return nil
	}

	fmt.Println("Your Pokedex:")
	for _, value := range config.userCaughtPokemon {
		fmt.Println("  -", value.Name)
	}

	return nil
}
