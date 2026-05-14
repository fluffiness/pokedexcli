package pokeapi

import (
	"encoding/json"
	"fmt"
	"math/rand"
)

func getCatchRate(pokemon Pokemon) int {
	rate := (400 - pokemon.BaseExperience) / 4
	if rate < 20 {
		rate = 20
	}
	return rate
}

func ParseCatch(body []byte) (bool, Pokemon, error) {
	var pokemon Pokemon

	err := json.Unmarshal(body, &pokemon)
	if err != nil {
		return false, Pokemon{}, err
	}

	catchRate := getCatchRate(pokemon)

	fmt.Printf("Throwing a Pokeball at %s...\n", pokemon.Name)

	if rand.Intn(100) <= catchRate {
		fmt.Printf("%s was caught!\n", pokemon.Name)
		fmt.Println("You may now inspect it with the inspect command.")
		return true, pokemon, nil
	} else {
		fmt.Printf("%s escaped!\n", pokemon.Name)
		return false, Pokemon{}, nil
	}
}
