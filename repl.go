package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"
)

type cliCommand struct {
	name		string
	description string
	callback 	func(*config) error
}

type config struct {
	commands	map[string]cliCommand
	Next		string
	Previous	string
}

func getCommands() map[string]cliCommand {
	commands := map[string]cliCommand{
		"exit": {
			name:		"exit",
			description: "Exit the Pokedex",
			callback:	 commandExit,
		},
		"help": {
			name:		 "help",
			description: "Displays a help message",
			callback: 	 commandHelp,
		},
		"map": {
			name: 		 "map",
			description: "Displays the names of 20 location areas",
			callback: 	 commandMap,
		},
		"mapb": {
			name:		 "mapb",
			description: "Displays the names of the previous 20 location areas",
			callback: 	 commandMapb,
		},
	}
	return commands
}

func startRepl(cfg *config) {
	reader := bufio.NewScanner(os.Stdin)
	
	for {
		fmt.Print("Pokedex > ")
		reader.Scan()

		words := cleanInput(reader.Text())
		if len(words) == 0 {
			continue
		}

		commandName := words[0]

		command, exists := cfg.commands[commandName]
		if exists {
			err := command.callback(cfg)
			if err != nil {
				fmt.Println(err)
			}
			continue
		} else {
			fmt.Println("Unknown command")
			continue
		}
	}
}

func cleanInput(text string) []string {
	output := strings.ToLower(text)
	words := strings.Fields(output)
	return words
}
