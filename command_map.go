package main

import (
	"fmt"
	"strings"

	api "github.com/FooNameBar/pokedexcli/internal/pokeapi"
)

func stringNames(res []api.LAResult) string {
	var out strings.Builder
	for _, l := range res {
		out.WriteString(l.Name)
		out.WriteString("\n")
	}
	return out.String()
}

func commandMap(c *config) error {

	locations, err := api.GetResource[api.LocationAreas](*c.Next, c.Cache)
	if err != nil {
		return err
	}

	fmt.Print(stringNames(locations.Results))

	c.Previous = locations.Previous
	c.Next = locations.Next

	return nil
}

func commandMapb(c *config) error {
	if c.Previous == nil {
		return fmt.Errorf("you're on the first page\n")
	}

	locations, err := api.GetResource[api.LocationAreas](*c.Previous, c.Cache)
	if err != nil {
		return err
	}

	fmt.Print(stringNames(locations.Results))

	c.Previous = locations.Previous
	c.Next = locations.Next

	return nil
}
