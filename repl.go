package main

import (
	"bufio"
	"fmt"
	"os"
	"strings"

	"github.com/srubenking/pokedexcli/internal/pokeapi"
)

type config struct {
	pokeapiClient    pokeapi.Client
	nextLocationsURL *string
	prevLocationsURL *string
	pokedex          map[string]pokeapi.Pokemon
}

func startRepl(cfg *config) {
	reader := bufio.NewScanner(os.Stdin)
	for {
		fmt.Print("Pokedex > ")
		reader.Scan()

		words := cleanInput(reader.Text())
		var parameterName string
		if len(words) == 0 {
			continue
		}

		commandName := words[0]
		if len(words) > 1 {
			parameterName = words[1]
		}

		command, found := getCommands()[commandName]
		if found {
			err := command.callback(cfg, parameterName)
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
	strings := strings.Fields(strings.ToLower(text))
	return strings
}

type cliCommand struct {
	name        string
	description string
	callback    func(cfg *config, _ string) error
}

func getCommands() map[string]cliCommand {
	// this is in a function rather than a package-level variable because of an initialization loop
	// what if it was a package-level variable, and one of the callback functions referred to it?
	// the result is that the compiler can't figure out which needs to exist first, and therefore can't compile
	return map[string]cliCommand{
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callback:    commandExit,
		},
		"help": {
			name:        "help",
			description: "Displays a help message",
			callback:    commandHelp,
		},
		"map": {
			name:        "map",
			description: "Prints the next 20 location area names",
			callback:    commandMapf,
		},
		"mapb": {
			name:        "mapb",
			description: "Prints the previous 20 location area names",
			callback:    commandMapb,
		},
		"explore": {
			name:        "explore <area name>",
			description: "Prints the list of Pokemon at the specified area",
			callback:    commandExplore,
		},
		"catch": {
			name:        "catch <pokemon name>",
			description: "Throws a Pokeball at the specified Pokemon",
			callback:    commandCatch,
		},
		"inspect": {
			name:        "inspect <pokemon name>",
			description: "Provides information about a Pokemon in your Pokedex",
			callback:    commandInspect,
		},
		"pokedex": {
			name:        "pokedex",
			description: "Prints the list of Pokemon in your Pokedex",
			callback:    commandPokedex,
		},
	}
}
