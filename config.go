package main

import "github.com/fluffiness/pokedexcli/internal/pokecache"

type config struct {
	Next     string
	Previous string
	URLCache *pokecache.Cache
}

func NewConfig() *config {
	var cfg config
	cfg.Next = LocationAreaEndpoint
	cfg.URLCache = pokecache.NewCache(CacheReapInterval)
	return &cfg
}
