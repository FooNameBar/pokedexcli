package main

import (
	"encoding/json"
	"fmt"
	"net/http"
)

type LocationCall struct {
	Count    int              `json:"count"`
	Next     *string           `json:"next"`
	Previous *string           `json:"previous"`
	Results  []map[string]any `json:"results"`
}

func commandMap(c *config) error {

	req, err := http.NewRequest("GET", *c.Next, nil)
	if err != nil {
		return fmt.Errorf("NewReqest error: %v\n", err)
	}

	req.Header["Content-Type"] = []string{"application/json"}

	var client http.Client
	res, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("Do(req) error: %v\n", err)
	}
	defer res.Body.Close()

	var locations LocationCall
	decoder := json.NewDecoder(res.Body)
	if err = decoder.Decode(&locations); err != nil {
		return fmt.Errorf("json.Decode error: %v\n", err)
	}

	names := make([]string, 0)
	for _, l := range locations.Results {
		name, ok := l["name"].(string)
		if !ok {
			continue
		}
		names = append(names, name)
	}

	for _, s := range names {
		fmt.Println(s)
	}

	c.Previous = locations.Previous
	c.Next = locations.Next

	return nil
}

func commandMapb(c *config) error {

	if c.Previous == nil {
		return fmt.Errorf("you're on the first page\n")
	}

	req, err := http.NewRequest("GET", *c.Previous, nil)
	if err != nil {
		return fmt.Errorf("NewReqest error: %v\n", err)
	}

	req.Header["Content-Type"] = []string{"application/json"}

	var client http.Client
	res, err := client.Do(req)
	if err != nil {
		return fmt.Errorf("Do(req) error: %v\n", err)
	}
	defer res.Body.Close()

	var locations LocationCall
	decoder := json.NewDecoder(res.Body)
	if err = decoder.Decode(&locations); err != nil {
		return fmt.Errorf("json.Decode error: %v\n", err)
	}

	names := make([]string, 0)
	for _, l := range locations.Results {
		name, ok := l["name"].(string)
		if !ok {
			continue
		}
		names = append(names, name)
	}

	for _, s := range names {
		fmt.Println(s)
	}

	c.Previous = locations.Previous
	c.Next = locations.Next

	return nil
}
