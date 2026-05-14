package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

func cleanInput(test string) []string {
	lower := strings.ToLower(test)
	return strings.Fields(lower)
}

func repl(cfg *config) error {
	scanner := bufio.NewScanner(os.Stdin)
	for true {
		fmt.Print("Pokedex > ")
		scanner.Scan()
		text := scanner.Text()
		words := cleanInput(text)
		var firstWord string
		var params []string
		if len(words) == 0 {
			firstWord = ""
		} else {
			firstWord = words[0]
		}
		if len(words) > 1 {
			params = words[1:]
		}
		for name, command := range Commands {
			if firstWord == name {
				err := command.callback(cfg, params)
				if err != nil {
					fmt.Println(err.Error())
				}
				break
			}
		}
	}
	return nil
}
