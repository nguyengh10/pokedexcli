package main

import (
	"github.com/nguyengh10/pokedexcli/internal/pokecache"
	"time"
)

func main() {
	cfg := &config{
		commands: getCommands(),
		Next: "https://pokeapi.co/api/v2/location-area/?offset=0&limit=20",
		Previous: "",
		Cache: pokecache.NewCache(5 * time.Second),
	}
	startRepl(cfg)
}