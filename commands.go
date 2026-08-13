package main

import (
	"fmt"
	"os"
	"github.com/nguyengh10/pokedexcli/internal/pokeapi"
)

func commandExit(cfg *config) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commandHelp(cfg *config) error {
	fmt.Printf("\nWelcome to the Pokedex!\nUsage\n\n")

	// print each command and description
	for command, info := range cfg.commands {
		fmt.Printf("%s: %s\n", command, info.description)
	}
	fmt.Println()
	return nil
}

func commandMap(cfg *config) error {
	// get struct
	jsonData, err := pokeapi.GetLocationArea(cfg.Next)
	if err != nil {
		return err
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

func commandMapb(cfg *config) error {
	if cfg.Previous == "" {
		fmt.Println("you're on the first page")
		return nil
	}

	cfg.Next = string(cfg.Previous)
	commandMap(cfg)
	return nil
}