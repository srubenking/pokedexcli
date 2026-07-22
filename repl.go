package main

import (
	"fmt"
	"os"
	"strings"

	"github.com/srubenking/pokedexcli/internal/pokeapi"
)

type cliCommand struct {
	name        string
	description string
	callback    func(c *config) error
}

type config struct {
	Next     *string
	Previous *string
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
			callback:    commandMap,
		},
		"mapb": {
			name:        "mapb",
			description: "Prints the previous 20 location area names",
			callback:    commandMapb,
		},
	}
}

func cleanInput(text string) []string {
	strings := strings.Fields(strings.ToLower(text))
	return strings
}

func commandExit(c *config) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commandHelp(c *config) error {
	fmt.Println("Welcome to the Pokedex!")
	fmt.Println("Usage:\n")
	commands := getCommands()
	for _, commandDetails := range commands {
		fmt.Printf("%v: %v\n", commandDetails.name, commandDetails.description)
	}
	return nil
}

func commandMap(c *config) error {
	var url string
	if c.Next == nil {
		url = "https://pokeapi.co/api/v2/location-area/"
	} else {
		url = *c.Next
	}
	locations, err := pokeapi.GetLocationAreas(url)
	if err != nil {
		return err
	}

	for _, location := range locations.Results {
		fmt.Println(location.Name)
	}

	c.Next = locations.Next
	c.Previous = locations.Previous

	return nil
}

func commandMapb(c *config) error {
	// if first page, print "You're on the first page"
	var url string
	if c.Previous == nil {
		fmt.Println("You're on the first page")
		return nil
	} else {
		url = *c.Previous
	}
	locations, err := pokeapi.GetLocationAreas(url)
	if err != nil {
		return err
	}

	for _, location := range locations.Results {
		fmt.Println(location.Name)
	}

	c.Next = locations.Next
	c.Previous = locations.Previous

	return nil
}
