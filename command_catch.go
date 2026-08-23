package main

import (
	"fmt"
	"math/rand/v2"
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
	//
	caught := attemptCatch(pokemon.Base_experience)
	dialogue := fmt.Sprintf("You did not catch %s\n", pokemon.Name)
	if caught {
		dialogue = fmt.Sprintf("%s was caught!\nYou may now inspect it with the inspect command\n", pokemon.Name)
		c.Pokedex[pokemon.Name] = pokemon
	}
	fmt.Print(dialogue)
	return nil
}

func attemptCatch(input int) bool {
	exp := float64(input)
	div := 15.0
	percent := 0.0
	if exp < 100 {
		percent = 50.0 - (exp / div)
		// fmt.Printf("tier 1:\tinput: %d\tpercent: %.2f\n", input, percent)
	} else if exp >= 100 && exp < 200 {
		percent = 25.0 - ((exp - 100) / div)
		// fmt.Printf("tier 2:\tinput: %d\tpercent: %.2f\n", input, percent)
	} else if exp >= 200 && exp < 300 {
		percent = 15.0 - ((exp - 200) / div)
		// fmt.Printf("tier 3:\tinput: %d\tpercent: %.2f\n", input, percent)
	} else {
		percent = 5 - ((exp - 300) / 50)
		// fmt.Printf("tier 4:\tinput: %d\tpercent: %.2f\n", input, percent)
	}
	return rand.Float64() < (percent / 100)
}
