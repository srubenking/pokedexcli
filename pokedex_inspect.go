package main

import (
	"errors"
	"fmt"
)

func commandInspect(cfg *config, name string) error {
	// get info from cfg.pokedex
	/*
		name
		height
		weight
		stats
		-hp
		-attack
		-defense
		-special-attack
		-special-defense
		-speed
		types (list of types)
	*/

	// start by checking if pokemon in pokedex
	if _, ok := cfg.pokedex[name]; !ok {
		return errors.New("you have not caught that pokemon")
	}

	pokemon := cfg.pokedex[name]
	stats := pokemon.Stats
	types := pokemon.Types

	fmt.Printf("Name: %s", pokemon.Name)
	fmt.Println()
	fmt.Printf("Height: %d", pokemon.Height)
	fmt.Println()
	fmt.Printf("Weight: %d", pokemon.Weight)
	fmt.Println()

	fmt.Printf("Stats:")
	fmt.Println()
	for _, s := range stats {
		fmt.Printf("  -%s: %d", s.Stat.Name, s.BaseStat)
		fmt.Println()
	}

	fmt.Printf("Types:")
	fmt.Println()
	for _, t := range types {
		fmt.Printf("  - %s", t.Type.Name)
		fmt.Println()
	}
	return nil
}
