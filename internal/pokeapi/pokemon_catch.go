package pokeapi

import (
	"encoding/json"
	"io"
	"math/rand"
	"net/http"
)

func (c *Client) ThrowBall(pokemonName string) (Pokemon, bool, error) {
	url := baseURL + "/pokemon/" + pokemonName

	if data, ok := c.cache.Get(url); ok {
		pokemonInfo := Pokemon{}
		err := json.Unmarshal(data, &pokemonInfo)
		if err != nil {
			return Pokemon{}, false, err
		}

		return pokemonInfo, c.catch(pokemonInfo), nil
	}

	req, err := http.NewRequest("GET", url, nil)
	if err != nil {
		return Pokemon{}, false, err
	}

	resp, err := c.httpClient.Do(req)
	if err != nil {
		return Pokemon{}, false, err
	}
	defer resp.Body.Close()

	data, err := io.ReadAll(resp.Body)
	if err != nil {
		return Pokemon{}, false, err
	}

	pokemonInfo := Pokemon{}
	err = json.Unmarshal(data, &pokemonInfo)
	if err != nil {
		return Pokemon{}, false, err
	}

	c.cache.Add(url, data)
	return pokemonInfo, c.catch(pokemonInfo), nil
}

func (c *Client) catch(p Pokemon) bool {
	constant := float32(60)
	threshold := constant / float32(p.BaseExperience)

	roll := rand.Float32() // rolls a number between 0.0 and 1.0

	if roll < float32(threshold) {
		return true
	} else {
		return false
	}
}
