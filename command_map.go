package main

import (
	"errors"
	"fmt"
)

func commandMapf(cfg *config, _ string) error {
	locationsResp, err := cfg.pokeapiClient.ListLocations(cfg.nextLocationsURL)
	if err != nil {
		return err
	}

	cfg.nextLocationsURL = locationsResp.Next
	cfg.prevLocationsURL = locationsResp.Previous

	for _, loc := range locationsResp.Results {
		fmt.Println(loc.Name)
	}
	return nil
}

func commandMapb(cfg *config, _ string) error {
	if cfg.prevLocationsURL == nil {
		return errors.New("you're on the first page")
	}

	locationsResp, err := cfg.pokeapiClient.ListLocations(cfg.prevLocationsURL)
	if err != nil {
		return err
	}

	cfg.nextLocationsURL = locationsResp.Next
	cfg.prevLocationsURL = locationsResp.Previous

	for _, loc := range locationsResp.Results {
		fmt.Println(loc.Name)
	}
	return nil
}

func commandExplore(cfg *config, areaName string) error {
	// API call to https://pokeapi.co/api/v2/location-area/ + areaName
	// unmarshal into a AreaInfo struct
	// get Pokemon info from PokemonEncounters struct - AreaInfo.PokemonEncounters.Pokemon.Name

	fmt.Printf("Exploring %s...\n", areaName)
	fmt.Printf("Found Pokemon:\n")

	area, err := cfg.pokeapiClient.GetAreaInfo(areaName)
	if err != nil {
		return err
	}

	for _, encounter := range area.PokemonEncounters {
		fmt.Printf(" - %v\n", encounter.Pokemon.Name)
	}

	return nil
}
