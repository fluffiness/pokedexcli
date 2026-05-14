package main

import (
	"fmt"

	"github.com/fluffiness/pokedexcli/internal/pokeapi"
)

func commandCatch(cfg *config, params []string) error {
	if len(params) == 0 {
		return fmt.Errorf("Must provide valid pokemon name as parameter.")
	}

	pokemonName := params[0]
	pokemonURL := PokemonEndpoint + "/" + pokemonName

	body, err := pokeapi.CachedRequestGet(pokemonURL, cfg.URLCache)
	if err != nil {
		return err
	}

	caught, pokemon, err := pokeapi.ParseCatch(body)
	if err != nil {
		return err
	}
	if caught {
		cfg.Pokedex[pokemon.Name] = pokemon
	}

	return nil
}
