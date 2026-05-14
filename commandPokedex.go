package main

import "fmt"

func commandPokedex(cfg *config, params []string) error {
	fmt.Println("Your Pokedex:")

	for name, _ := range cfg.Pokedex {
		fmt.Printf(" - %s\n", name)
	}

	return nil
}
