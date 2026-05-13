package main

import (
	"fmt"
	"os"
)

type cliCommand struct {
	name        string
	description string
	callback    func(*config) error
}

type config struct {
	Next     string
	Previous string
}

func commandExit(cfg *config) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commandHelp(cfg *config) error {
	helpLine := "Welcome to the Pokedex!\nUsage:\n\n"
	for name, command := range Commands {
		helpLine += fmt.Sprintf("%s: %s\n", name, command.description)
	}
	fmt.Print(helpLine)
	return nil
}

var Commands map[string]cliCommand
var Config config
