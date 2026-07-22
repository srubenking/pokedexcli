package pokeapi

import (
	"encoding/json"
	"io"
	"net/http"
)

type LocationArea struct {
	Count    int
	Next     *string
	Previous *string
	Results  []struct {
		Name string
		URL  string
	}
}

func GetLocationAreas(url string) (LocationArea, error) {
	res, err := http.Get(url)
	if err != nil {
		return LocationArea{}, err
	}
	defer res.Body.Close()
	var locations LocationArea

	data, err := io.ReadAll(res.Body) // this gets the []byte data to use with json.Unmarshal
	if err != nil {
		return LocationArea{}, err
	}

	if err := json.Unmarshal(data, &locations); err != nil {
		return LocationArea{}, err
	}

	return locations, nil
}
