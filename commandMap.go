package main

import (
	"encoding/json"
	"fmt"
)

type locationAreaResponse struct {
	Count    int            `json:"count"`
	Next     *string        `json:"next"`
	Previous *string        `json:"previous"`
	Results  []locationArea `json:"results"`
}

type locationArea struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

func processRes(body []byte, cfg *config) error {
	var response locationAreaResponse

	err := json.Unmarshal(body, &response)
	if err != nil {
		return err
	}

	if response.Next == nil {
		cfg.Next = ""
	} else {
		cfg.Next = *response.Next
	}

	if response.Previous == nil {
		cfg.Previous = ""
	} else {
		cfg.Previous = *response.Previous
	}

	for _, locationArea := range response.Results {
		fmt.Println(locationArea.Name)
	}
	return nil
}

func commandMap(cfg *config) error {
	mapURL := cfg.Next
	if mapURL == "" {
		fmt.Println("you're on the last page")
		return nil
	}

	body, err := requestGet(mapURL)
	if err != nil {
		return err
	}

	err = processRes(body, cfg)
	if err != nil {
		return err
	}

	return nil
}

func commandMapb(cfg *config) error {
	mapURL := cfg.Previous
	if mapURL == "" {
		fmt.Println("you're on the first page")
		return nil
	}

	body, err := requestGet(mapURL)
	if err != nil {
		return err
	}

	err = processRes(body, cfg)
	if err != nil {
		return err
	}

	return nil
}
