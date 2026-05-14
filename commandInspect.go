package main

import (
	"fmt"
)

func commandInspect(cfg *config, params []string) error {
	if len(params) == 0 {
		return fmt.Errorf("Must provide valid pokemon name as parameter.")
	}

	pokemonName := params[0]

	pokemon, ok := cfg.Pokedex[pokemonName]

	if !ok {
		fmt.Println("you have not caught that pokemon")
		return nil
	}

	profileLines := fmt.Sprintf(
		"Name: %s\nHeight: %d\nWeight: %d\n",
		pokemon.Name,
		pokemon.Height,
		pokemon.Weight,
	)
	statsLines := fmt.Sprintf(
		"Stats:\n  -hp: %d\n  -attack: %d\n  -defense: %d\n  -special-attack: %d\n  -special-defense: %d\n  -speed: %d\n",
		pokemon.Stats[0].BaseStat,
		pokemon.Stats[1].BaseStat,
		pokemon.Stats[2].BaseStat,
		pokemon.Stats[3].BaseStat,
		pokemon.Stats[4].BaseStat,
		pokemon.Stats[5].BaseStat,
	)
	typesLines := "Types:\n"
	for _, t := range pokemon.Types {
		typesLines += fmt.Sprintf("  - %s\n", t.Type.Name)

	}
	fmt.Print(profileLines + statsLines + typesLines)

	return nil
}
