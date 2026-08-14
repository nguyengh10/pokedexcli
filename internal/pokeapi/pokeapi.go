package pokeapi

import (
	"encoding/json"
	"io"
	"net/http"
)

func GetLocationArea(url string) (MapInfo, error) {
	// get response
	res, err := http.Get(url)
	if err != nil {
		return MapInfo{}, err
	}
	defer res.Body.Close()

	// read body
	body, err := io.ReadAll(res.Body)
	if err != nil {
		return MapInfo{}, err
	}

	// unmarshal data
	info := MapInfo{}
	if err := json.Unmarshal(body, &info); err != nil {
		return MapInfo{}, err
	}

	return info, nil
}


func GetLocationAreaPokemon(url string) (SingleLocationInfo, error) {
	// get response
	res, err := http.Get(url)
	if err != nil {
		return SingleLocationInfo{}, err
	}
	defer res.Body.Close()

	// read body
	body, err := io.ReadAll(res.Body)
	if err != nil {
		return SingleLocationInfo{}, nil
	}

	// unmarshal data
	locationInfo := SingleLocationInfo{}
	if err := json.Unmarshal(body, &locationInfo); err != nil {
		return SingleLocationInfo{}, err
	}

	return locationInfo, nil
}

func GetPokemonInfo(url string) (Pokemon, error) {
	// get response
	res, err := http.Get(url)
	if err != nil {
		return Pokemon{}, err
	}
	defer res.Body.Close()

	// read body
	body, err := io.ReadAll(res.Body)
	if err != nil {
		return Pokemon{}, err
	}

	// unmarshal data
	pokemonInfo := Pokemon{}
	if err := json.Unmarshal(body, &pokemonInfo); err != nil {
		return Pokemon{}, err
	}

	return pokemonInfo, nil
}