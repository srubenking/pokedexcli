package main

import (
	"errors"
	"fmt"
)

func commandPokedex(cfg *config, _ string) error {
	//print a list of pokemon in the pokedex
	if len(cfg.pokedex) < 1 {
		return errors.New("there are no pokemon in your pokedex")
	}
	for name, _ := range cfg.pokedex {
		fmt.Printf(" - %s", name)
		fmt.Println()
	}
	return nil
}
