package pokeapi

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	pc "github.com/FooNameBar/pokedexcli/internal/pokecache"
)

var BASE_API_URL = "https://pokeapi.co/api/v2"

func GetResource[T any](cache *pc.Cache, url string) (resource T, err error) {
	byteData, exists := cache.Get(url)
	if !exists {
		req, err := http.NewRequest("GET", url, nil)
		if err != nil {
			return resource, fmt.Errorf("NewReqest error: %v\n", err)
		}

		req.Header["Content-Type"] = []string{"application/json"}

		var client http.Client
		res, err := client.Do(req)
		if err != nil {
			return resource, fmt.Errorf("Do(req) error: %v\n", err)
		}
		defer res.Body.Close()

		byteData, err = io.ReadAll(res.Body)
		if err != nil {
			return resource, fmt.Errorf("io.ReadAll error: %v\n", err)
		}

		cache.Add(url, byteData)
	}

	err = json.Unmarshal(byteData, &resource)
	if err != nil {
		return resource, fmt.Errorf("json.Unmarshal error: %v\n", err)
	}

	return resource, nil
}
