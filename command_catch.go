package main

import "fmt"

func commandCatch(cfg *config, pokemonName string) error {
	fmt.Printf("Throwing a Pokeball at %s...\n", pokemonName)

	pokemonInfo, caught, err := cfg.pokeapiClient.ThrowBall(pokemonName)
	if err != nil {
		return err
	}

	if caught {
		fmt.Printf("%s was caught!\n", pokemonName)
		cfg.pokedex[pokemonName] = pokemonInfo
	} else {
		fmt.Printf("%s escaped!\n", pokemonName)
	}
	return nil
}
