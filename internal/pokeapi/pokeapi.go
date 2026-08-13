package pokeapi

import (
	"encoding/json"
	"io"
	"net/http"
)

func GetLocationArea(url string) (mapInfo, error) {
	// get response
	res, err := http.Get(url)
	if err != nil {
		return mapInfo{}, err
	}
	defer res.Body.Close()

	// read body
	body, err := io.ReadAll(res.Body)
	if err != nil {
		return mapInfo{}, err
	}

	// unmarshal data
	info := mapInfo{}
	if err := json.Unmarshal(body, &info); err != nil {
		return mapInfo{}, err
	}

	return info, nil
}