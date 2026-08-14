package main

import (
	"github.com/nguyengh10/pokedexcli/internal/pokecache"
	"github.com/nguyengh10/pokedexcli/internal/pokeapi"
	"time"
)

func main() {
	cfg := &config{
		commands: getCommands(),
		Next: "https://pokeapi.co/api/v2/location-area/?offset=0&limit=20",
		Previous: "",
		Cache: pokecache.NewCache(5 * time.Second),
		Pokedex: map[string]pokeapi.Pokemon{},
	}
	startRepl(cfg)
}