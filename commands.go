package main

import (
	"fmt"
	"os"
)

type cliCommand struct {
	name        string
	description string
	callback    func(*config, []string) error
}

func commandExit(cfg *config, params []string) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commandHelp(cfg *config, params []string) error {
	helpLine := "Welcome to the Pokedex!\nUsage:\n\n"
	for name, command := range Commands {
		helpLine += fmt.Sprintf("%s: %s\n", name, command.description)
	}
	fmt.Print(helpLine)
	return nil
}

var Commands map[string]cliCommand

func getCommands() {
	Commands = map[string]cliCommand{
		"help": {
			name:        "help",
			description: "Displays a help message",
			callback:    commandHelp,
		},
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callback:    commandExit,
		},
		"map": {
			name:        "map",
			description: "Prints the next page of 20 location-areas",
			callback:    commandMap,
		},
		"mapb": {
			name:        "mapb",
			description: "Prints the previous page of 20 location-areas",
			callback:    commandMapb,
		},
		"explore": {
			name:        "explore",
			description: "Takes location-area name and prints the list of encounterable Pokemons",
			callback:    commandExplore,
		},
	}
}
