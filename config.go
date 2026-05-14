package main

import (
	"github.com/fluffiness/pokedexcli/internal/pokeapi"
	"github.com/fluffiness/pokedexcli/internal/pokecache"
)

type config struct {
	Next     string
	Previous string
	URLCache *pokecache.Cache
	Pokedex  map[string]pokeapi.Pokemon
}

func NewConfig() *config {
	var cfg config
	cfg.Next = LocationAreaEndpoint
	cfg.URLCache = pokecache.NewCache(CacheReapInterval)
	cfg.Pokedex = map[string]pokeapi.Pokemon{}
	return &cfg
}
