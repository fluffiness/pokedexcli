package main

func init() {
	Config.Next = BaseMapURL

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
	}
}

func main() {
	repl()
	// url := "https://pokeapi.co/api/v2/location-area/aa"
	// fmt.Println(getNewURL(url, 20))
}
