package pokeapi

import (
	"encoding/json"
	"fmt"
)

type LocationAreaResponse struct {
	Count    int            `json:"count"`
	Next     *string        `json:"next"`
	Previous *string        `json:"previous"`
	Results  []LocationArea `json:"results"`
}

type LocationArea struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

func ProcessRes(body []byte) (LocationAreaResponse, error) {
	var locationAreas LocationAreaResponse

	err := json.Unmarshal(body, &locationAreas)
	if err != nil {
		return LocationAreaResponse{}, err
	}

	for _, locationArea := range locationAreas.Results {
		fmt.Println(locationArea.Name)
	}
	return locationAreas, nil
}
