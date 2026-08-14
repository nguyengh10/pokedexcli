package main

import (
	"encoding/json"
	"fmt"
	"os"
	"github.com/nguyengh10/pokedexcli/internal/pokeapi"
	"math/rand"
	"time"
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


func commandCatch(cfg *config, name string) error {
	fullURL := baseURL + "/pokemon/" + name + "/"

	jsonData := pokeapi.Pokemon{}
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
		jsonData, err = pokeapi.GetPokemonInfo(fullURL)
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

	// get chance
	catchChance := (-0.5 / 235) * float64(jsonData.BaseExperience) + 1

	rand.Seed(time.Now().UnixNano())

	yourChance := rand.Float64()

	// handle catch logic
	fmt.Printf("Throwing a Pokeball at %s...\n", name)
	if yourChance < catchChance {
		fmt.Printf("%s was caught!\n", name)
		fmt.Println("You may now inspect it with the inspect command.")
		_, ok := cfg.Pokedex[name]
		if !ok {
			cfg.Pokedex[name] = jsonData
		}
	} else {
		fmt.Printf("%s escaped!\n", name)
	}
	return nil
}


func commandInspect(cfg *config, name string) error {
	pokemon, caught := cfg.Pokedex[name]
	if !caught {
		fmt.Println("you have not caught that pokemon")
	} else {
		fmt.Printf("Name: %s\n", name)
		fmt.Printf("Height: %v\n", pokemon.Height)
		fmt.Printf("Weight: %v\n", pokemon.Weight)
		fmt.Println("Stats:")  // []struct
		for _, stat := range pokemon.Stats {
			fmt.Printf("  -%s: %v\n", stat.Stat.Name, stat.BaseStat)
		}
		fmt.Println("Types:")  // []structs
		for _, pType := range pokemon.Types {
			fmt.Printf("  - %s\n", pType.Type.Name)
		}
	}
	return nil
}


func commandPokedex(cfg *config, name string) error {
	fmt.Println("Your Pokedex:")
	for pokemonName, _ := range cfg.Pokedex {
		fmt.Printf(" - %s\n", pokemonName)
	}
	return nil
}