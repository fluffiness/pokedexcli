package pokeapi

import (
	"encoding/json"
	"fmt"
)

type MapResponse struct {
	Count    int            `json:"count"`
	Next     *string        `json:"next"`
	Previous *string        `json:"previous"`
	Results  []LocationArea `json:"results"`
}

type LocationArea struct {
	Name string `json:"name"`
	URL  string `json:"url"`
}

func ParseMap(body []byte) (MapResponse, error) {
	var locationAreas MapResponse

	err := json.Unmarshal(body, &locationAreas)
	if err != nil {
		return MapResponse{}, err
	}

	for _, locationArea := range locationAreas.Results {
		fmt.Println(locationArea.Name)
	}
	return locationAreas, nil
}
