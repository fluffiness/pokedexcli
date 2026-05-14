package pokeapi

import (
	"encoding/json"
	"fmt"
)

func ParseMap(body []byte) (LocationAreaPage, error) {
	var locationAreaPage LocationAreaPage

	err := json.Unmarshal(body, &locationAreaPage)
	if err != nil {
		return LocationAreaPage{}, err
	}

	for _, locationArea := range locationAreaPage.Results {
		fmt.Println(locationArea.Name)
	}
	return locationAreaPage, nil
}
