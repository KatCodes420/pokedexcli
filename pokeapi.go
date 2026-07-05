package main

import (
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"net/http"
)

type locationResponse struct {
	Next     string `json:"next"`
	Previous string `json:"previous"`
	Results  []struct {
		Name string `json:"name"`
	} `json:"results"`
}

type locationAreaResponse struct {
	PokemonEncounters []struct {
		Pokemon struct {
			Name string `json:"name"`
		} `json:"pokemon"`
	} `json:"pokemon_encounters"`
}

type pokemonResponse struct {
	Name           string `json:"name"`
	BaseExperience int    `json:"base_experience"`
}

func getData(url string, cfg *config) ([]byte, error) {
	if data, ok := cfg.cache.Get(url); ok {
		return data, nil
	}

	res, err := http.Get(url)
	if err != nil {
		return nil, err
	}
	defer res.Body.Close()

	body, err := io.ReadAll(res.Body)
	if err != nil {
		return nil, err
	}

	cfg.cache.Add(url, body)
	return body, nil
}

func commandMap(cfg *config, args ...string) error {
	url := cfg.nextURL
	if url == "" {
		url = "https://pokeapi.co/api/v2/location-area/?offset=0&limit=20"
	}

	body, err := getData(url, cfg)
	if err != nil {
		return err
	}

	var data locationResponse
	if err := json.Unmarshal(body, &data); err != nil {
		return err
	}

	cfg.nextURL = data.Next
	cfg.previousURL = data.Previous

	for _, loc := range data.Results {
		fmt.Println(loc.Name)
	}

	return nil
}

func commandMapBack(cfg *config, args ...string) error {
	if cfg.previousURL == "" {
		fmt.Println("you're on the first page")
		return nil
	}

	body, err := getData(cfg.previousURL, cfg)
	if err != nil {
		return err
	}

	var data locationResponse
	if err := json.Unmarshal(body, &data); err != nil {
		return err
	}

	cfg.nextURL = data.Next
	cfg.previousURL = data.Previous

	for _, loc := range data.Results {
		fmt.Println(loc.Name)
	}

	return nil
}

func commandExplore(cfg *config, args ...string) error {
	if len(args) == 0 {
		fmt.Println("please provide a location area")
		return nil
	}

	area := args[0]
	url := "https://pokeapi.co/api/v2/location-area/" + area

	fmt.Printf("Exploring %s...\n", area)

	body, err := getData(url, cfg)
	if err != nil {
		return err
	}

	var data locationAreaResponse
	if err := json.Unmarshal(body, &data); err != nil {
		return err
	}

	fmt.Println("Found Pokemon:")

	for _, enc := range data.PokemonEncounters {
		fmt.Println(" -", enc.Pokemon.Name)
	}

	return nil
}

func commandPokedex(cfg *config, args ...string) error {
	fmt.Println("Your Pokedex:")

	if len(cfg.pokedex) == 0 {
		fmt.Println(" - (empty)")
		return nil
	}

	for name := range cfg.pokedex {
		fmt.Println(" -", name)
	}

	return nil
}

func commandCatch(cfg *config, args ...string) error {
	if len(args) == 0 {
		fmt.Println("please provide a pokemon name")
		return nil
	}

	name := args[0]
	fmt.Printf("Throwing a Pokeball at %s...\n", name)

	url := "https://pokeapi.co/api/v2/pokemon/" + name

	body, err := getData(url, cfg)
	if err != nil {
		return err
	}

	var data pokemonResponse
	if err := json.Unmarshal(body, &data); err != nil {
		return err
	}

	chance := 100 - data.BaseExperience
	if chance < 10 {
		chance = 10
	}

	roll := rand.Intn(100)

	if roll < chance {
		fmt.Printf("%s was caught!\n", name)
		cfg.pokedex[name] = Pokemon{Name: name}
	} else {
		fmt.Printf("%s escaped!\n", name)
	}

	return nil
}