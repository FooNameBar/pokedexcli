package main

import (
	"fmt"
	"net/url"
	"strings"

	api "github.com/FooNameBar/pokedexcli/internal/pokeapi"
)

func stringEncounters(info api.LocationAreaInfo) string {
	var out strings.Builder
	for _, v := range info.Pokemon_encounters {
		out.WriteString(v.Pokemon.Name)
		out.WriteString("\n")
	}
	return out.String()
}

func commandExplore(c *config, arg string) error {
	url, err := url.JoinPath(api.BASE_API_URL, "/location-area/", arg)
	if err != nil {
		return fmt.Errorf("url.JoinPath error: %v\n", err)
	}

	areaInfo, err := api.GetResource[api.LocationAreaInfo](c.Cache, url)
	if err != nil {
		return err
	}
	pokemon := stringEncounters(areaInfo)
	fmt.Print(pokemon)
	return nil
}
