package main

import (
	"encoding/json"
	"fmt"
	"os"
	"github.com/nguyengh10/pokedexcli/internal/pokeapi"
)

const (
	baseURL = "https://pokeapi.co/api/v2"
)

func commandExit(cfg *config, s string) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}


func commandHelp(cfg *config, s string) error {
	fmt.Printf("\nWelcome to the Pokedex!\nUsage\n\n")

	// print each command and description
	for command, info := range cfg.commands {
		fmt.Printf("%s: %s\n", command, info.description)
	}
	fmt.Println()
	return nil
}


func commandMap(cfg *config, s string) error {
	targetURL := cfg.Next

	jsonData := pokeapi.MapInfo{}
	var err error

	// check cache
	body, exists := cfg.Cache.Get(targetURL)
	if exists {
		err := json.Unmarshal(body, &jsonData)
		if err != nil {
			return err
		}
	} else {
		// get from api
		jsonData, err = pokeapi.GetLocationArea(targetURL)
		if err != nil {
			return err
		}
		// add to cache
		dat, err := json.Marshal(jsonData)
		if err != nil {
			return err
		}
		cfg.Cache.Add(targetURL, dat)
	}

	// update next and previous urls
	cfg.Previous = jsonData.Previous
	cfg.Next = jsonData.Next

	// display names of areas
	mapList := jsonData.Results
	for _, area := range mapList {
		fmt.Println(area.Name)
	}
	return nil
}


func commandMapb(cfg *config, s string) error {
	// can't map back if on first page
	if cfg.Previous == "" {
		fmt.Println("you're on the first page")
		return nil
	}

	// map back
	cfg.Next = string(cfg.Previous)
	commandMap(cfg, s)
	return nil
}


func commandExplore(cfg *config, name string) error {
	fullURL := baseURL + "/location-area/" + name + "/"

	jsonData := pokeapi.SingleLocationInfo{}
	var err error

	// check cache
	body, exists := cfg.Cache.Get(fullURL)
	if exists {
		err = json.Unmarshal(body, &jsonData)
		if err != nil {
			return err
		}
	} else {
		// get from api
		jsonData, err = pokeapi.GetLocationAreaPokemon(fullURL)
		if err != nil {
			return err
		}
		// add to cache
		dat, err := json.Marshal(jsonData)
		if err != nil {
			return err
		}
		cfg.Cache.Add(fullURL, dat)
	}
	// Display name of pokemon
	fmt.Printf("Exploring %s...\n", name)
	fmt.Println("Found Pokemon:")
	encounters := jsonData.PokemonEncounters
	for _, encounter := range encounters {
		fmt.Printf(" - %s\n", encounter.Pokemon.Name)
	}
	return nil
}