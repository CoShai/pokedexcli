package main

import (
	"errors"
	"fmt"
)

func commandInspect(config *Config) error {
	if config.parameter == "" {
		return errors.New("you must provide a pokemon name")
	}

	pokemon, found := config.userCaughtPokemon[config.parameter]
	if !found {
		fmt.Println("you have not caught that pokemon")
		return nil
	}

	fmt.Println("Name:", pokemon.Name)
	fmt.Println("Height:", pokemon.Height)
	fmt.Println("Weight:", pokemon.Weight)
	fmt.Println("Stats:")
	for _, stat := range pokemon.Stats {
		fmt.Println("  -", stat.Stat.Name+":", stat.BaseStat)
	}
	fmt.Println("Types:")
	for _, t := range pokemon.Types {
		fmt.Println("  -", t.Type.Name)
	}

	return nil
}
