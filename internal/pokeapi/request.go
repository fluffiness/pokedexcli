package pokeapi

import (
	"fmt"
	"io"
	"net/http"

	"github.com/fluffiness/pokedexcli/internal/pokecache"
)

func RequestGet(url string) ([]byte, error) {
	res, err := http.Get(url)
	if err != nil {
		return []byte{}, err
	}
	defer res.Body.Close()

	body, err := io.ReadAll(res.Body)
	if res.StatusCode > 299 {
		return []byte{}, fmt.Errorf("Response failed with status code: %d and\nbody: %s\n", res.StatusCode, body)
	}
	if err != nil {
		return []byte{}, err
	}

	return body, nil
}

func CachedRequestGet(url string, cache *pokecache.Cache) ([]byte, error) {
	body, ok := cache.Get(url)

	// if ok {
	// 	fmt.Println("Cache hit!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!!")
	// }
	if !ok {
		// fmt.Println("Cache miss, making request............................................................")
		bytes, err := RequestGet(url)
		body = bytes
		if err != nil {
			return []byte{}, err
		}
		cache.Add(url, bytes)
	}

	return body, nil
}
