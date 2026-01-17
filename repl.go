package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/Manhnguyen981024/pokedexcli/internal/httpclient"
)

type config struct {
	pokeapiClient    httpclient.Client
	nextLocationsURL *string
	prevLocationsURL *string
	pokeDex          map[string]httpclient.PokemonInfo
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
		args := []string{}
		if len(words) > 1 {
			args = words[1:]
		}

		command, exists := getCommands()[commandName]
		if exists {
			err := command.callback(cfg, args...)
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

type cliCommand struct {
	name        string
	description string
	callback    func(*config, ...string) error
}

func getCommands() map[string]cliCommand {
	return map[string]cliCommand{
		"help": {
			name:        "help",
			description: "Displays a help message",
			callback:    commandHelp,
		},
		"map": {
			name:        "map",
			description: "Get the next page of locations",
			callback:    commandMapNext,
		},
		"mapb": {
			name:        "mapb",
			description: "Get the previous page of locations",
			callback:    commandMapBack,
		},
		"explore": {
			name:        "explore",
			description: "Get the list pokemon of locations",
			callback:    commandExplore,
		},
		"catch": {
			name:        "catch",
			description: "Get the list pokemon of locations",
			callback:    commandCatch,
		},
		"inspect": {
			name:        "inspect",
			description: "Get the list pokemon of locations",
			callback:    commandInspect,
		},
		"pokedex": {
			name:        "pokedex",
			description: "Get the list pokemon of locations",
			callback:    commandPokedex,
		},
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callback:    commandExit,
		},
	}
}
