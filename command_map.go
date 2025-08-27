package main

import (
	"fmt"
)

func commandMap(config *Config) error {

	locationArea, err := config.pokeapiClient.GetLocation(config.Next)
	if err != nil {
		return err
	}

	for _, m := range locationArea.Results {
		fmt.Println(m["name"])
	}

	config.Next = locationArea.Next
	config.Previous = locationArea.Previous

	return nil
}

func commandMapBack(config *Config) error {

	if config.Previous == nil {
		fmt.Println("you're on the first page")
		return nil
	}

	locationArea, err := config.pokeapiClient.GetLocation(config.Previous)
	if err != nil {
		return err
	}

	for _, m := range locationArea.Results {
		fmt.Println(m["name"])
	}

	config.Next = locationArea.Next
	config.Previous = locationArea.Previous

	return nil
}
