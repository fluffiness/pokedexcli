package main

import (
	"fmt"

	"github.com/fluffiness/pokedexcli/internal/pokeapi"
)

func commandExplore(cfg *config, params []string) error {
	if len(params) == 0 {
		return fmt.Errorf("Must provide valid location-area as parameter.")
	}

	locArea := params[0]
	locAreaURL := LocationAreaEndpoint + "/" + locArea

	fmt.Printf("Exploring %s...\n", locArea)

	body, err := pokeapi.CachedRequestGet(locAreaURL, cfg.URLCache)
	if err != nil {
		return err
	}

	err = pokeapi.ParseExplore(body)
	if err != nil {
		return err
	}

	return nil
}
