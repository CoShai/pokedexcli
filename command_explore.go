package main

import (
	"errors"
	"fmt"
)

func commandExplore(config *Config) error {

	if config.parameter == "" {
		return errors.New("you must provide a location name")
	}

	exploredArea, err := config.pokeapiClient.ExploreLocation(config.parameter)
	if err != nil {
		return err
	}

	fmt.Println("Exploring", exploredArea.Name+"...")

	if len(exploredArea.PokemonEncounters) == 0 {
		fmt.Println("Not found pokemon")
		return nil
	}

	fmt.Println("Found pokemon:")
	for _, m := range exploredArea.PokemonEncounters {
		fmt.Println(" - ", m.Pokemon.Name)
	}

	return nil
}
