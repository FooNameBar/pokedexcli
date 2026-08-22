package main

import (
	"fmt"
	"net/url"

	api "github.com/FooNameBar/pokedexcli/internal/pokeapi"
)

func commandCatch(c *config, arg string) error {
	fmt.Printf("Throwing a Pokeball at %s...\n", arg)

	url, err := url.JoinPath(api.BASE_API_URL, "/pokemon/", arg)
	if err != nil {
		return fmt.Errorf("url.JoinPath error: %v\n", err)
	}

	pokemon, err := api.GetResource[api.Pokemon](c.Cache, url)
	if err != nil {
		return err
	}
	// TODO: catch logic based on experience
	// create pokedex

	fmt.Printf("You tried catching: %s with stats: %v\n" , pokemon.Name, pokemon.Stats)
	return nil
}
