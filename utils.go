package main

import (
	"strconv"
	"strings"
)

func getNewURL(url string, step int) (string, error) {
	splitURL := strings.SplitAfter(url, "/")
	currentId, err := strconv.Atoi(splitURL[len(splitURL)-1])
	if err != nil {
		return "", err
	}
	newId := currentId + step
	if newId < 0 {
		newId = 0
	}
	newURL := ""
	for i := 0; i < len(splitURL)-1; i++ {
		newURL += splitURL[i]
	}
	newURL += strconv.Itoa(newId)
	return newURL, nil
}
