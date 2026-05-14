package pokeapi

import (
	"encoding/json"
	"fmt"
)

func ParseExplore(body []byte) error {
	var locationArea LocationArea

	err := json.Unmarshal(body, &locationArea)
	if err != nil {
		return err
	}

	fmt.Printf("Exploring %s...\n", locationArea.Name)
	fmt.Println("Found Pokemon:")

	for _, encounter := range locationArea.PokemonEncounters {
		fmt.Printf(" - %s\n", encounter.Pokemon.Name)
	}
	return nil
}
