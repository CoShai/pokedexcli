package main

import (
	"errors"
	"fmt"
	"math/rand"
)

func commandCatch(config *Config) error {
	if config.parameter == "" {
		return errors.New("missing pokemon name parameter")
	}

	if _, found := config.userCaughtPokemon[config.parameter]; found {
		fmt.Println(config.parameter, "already been caught!")
		return nil
	}

	pokemon, err := config.pokeapiClient.CatchPokemon(config.parameter)
	if err != nil {
		return err
	}

	fmt.Println("Throwing a Pokeball at", pokemon.Name+"...")
	chance := rand.Intn(pokemon.BaseExperience)
	if chance < 40 {
		fmt.Println(pokemon.Name, "was caught!")
		fmt.Println("You may now inspect it with the inspect command.")
		config.userCaughtPokemon[pokemon.Name] = pokemon
	} else {
		fmt.Println(pokemon.Name, "escaped!")
	}

	return nil
}
