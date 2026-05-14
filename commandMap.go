package main

import (
	"fmt"

	"github.com/fluffiness/pokedexcli/internal/pokeapi"
)

func updateConfig(locationArea pokeapi.LocationAreaPage, cfg *config) error {
	if locationArea.Next == nil {
		cfg.Next = ""
	} else {
		cfg.Next = *(locationArea.Next)
	}

	if locationArea.Previous == nil {
		cfg.Previous = ""
	} else {
		cfg.Previous = *(locationArea.Previous)
	}

	for _, locationArea := range locationArea.Results {
		fmt.Println(locationArea.Name)
	}
	return nil
}

func commandMap(cfg *config, params []string) error {
	mapURL := cfg.Next
	if mapURL == "" {
		fmt.Println("you're on the last page")
		return nil
	}

	body, err := pokeapi.CachedRequestGet(mapURL, cfg.URLCache)
	if err != nil {
		return err
	}

	locationAreas, err := pokeapi.ParseMap(body)

	err = updateConfig(locationAreas, cfg)
	if err != nil {
		return err
	}

	return nil
}

func commandMapb(cfg *config, params []string) error {
	mapURL := cfg.Previous
	if mapURL == "" {
		fmt.Println("you're on the first page")
		return nil
	}

	body, err := pokeapi.CachedRequestGet(mapURL, cfg.URLCache)
	if err != nil {
		return err
	}

	locationAreas, err := pokeapi.ParseMap(body)

	err = updateConfig(locationAreas, cfg)
	if err != nil {
		return err
	}

	return nil
}
