package main

import (
	"encoding/json"
	"fmt"
	"io"
	"math/rand/v2"
	"net/http"
	"os"
	"pokedexcli/internal/pokecache"
	"strings"
)

type cliCommand struct {
	name        string
	description string
	callback    func(*config, []string) error
}

type config struct {
	cache               pokecache.Cache
	nextLocationUrl     *string
	previousLocationUrl *string
	caughtPokemon       map[string]Pokemon
}

type Pokemon struct {
	ID             int    `json:"id"`
	Name           string `json:"name"`
	BaseExperience int    `json:"base_experience"`
	Height         int    `json:"height"`
	Weight         int    `json:"weight"`
	Stats          []struct {
		BaseStat int `json:"base_stat"`
		Stat     struct {
			Name string `json:"name"`
		} `json:"stat"`
	} `json:"stats"`
	Types []struct {
		Type struct {
			Name string `json:"name"`
		} `json:"type"`
	} `json:"types"`
}

type PokemonEncounters struct {
	PokemonEncounters []struct {
		Pokemon struct {
			Name string `json:"name"`
		} `json:"pokemon"`
	} `json:"pokemon_encounters"`
}

type RespShallowLocation struct {
	Count    int     `json:"count"`
	Next     *string `json:"next"`
	Previous *string `json:"previous"`
	Results  []struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"results"`
}

func cleanInput(text string) []string {
	lowered := strings.ToLower(text)
	clean := strings.Fields(lowered)
	return clean
}

func commandExit(cfg *config, args []string) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commandHelp(cfg *config, args []string) error {
	fmt.Println("\nWelcome to the Pokedex!")
	fmt.Println("Usage:")
	fmt.Println("")

	for _, cmd := range getCommands() {
		fmt.Printf("%s: %s\n", cmd.name, cmd.description)
	}
	fmt.Println("")
	return nil
}

func commandMap(cfg *config, args []string) error {
	url := "https://pokeapi.co/api/v2/location-area"
	if cfg.nextLocationUrl != nil {
		url = *cfg.nextLocationUrl
	}

	res, err := http.Get(url)
	if err != nil {
		return err
	}
	defer res.Body.Close()

	locationResp := RespShallowLocation{}
	if err := json.NewDecoder(res.Body).Decode(&locationResp); err != nil {
		return err
	}

	cfg.nextLocationUrl = locationResp.Next
	cfg.previousLocationUrl = locationResp.Previous

	for _, area := range locationResp.Results {
		fmt.Println((area.Name))
	}

	return nil
}

func commandMapb(cfg *config, args []string) error {
	if cfg.previousLocationUrl == nil {
		fmt.Println("you're on the first page")
		return nil
	}

	res, err := http.Get(*cfg.previousLocationUrl)
	if err != nil {
		return err
	}
	defer res.Body.Close()

	locationResp := RespShallowLocation{}
	if err := json.NewDecoder(res.Body).Decode(&locationResp); err != nil {
		return err
	}

	cfg.nextLocationUrl = locationResp.Next
	cfg.previousLocationUrl = locationResp.Previous

	for _, area := range locationResp.Results {
		fmt.Println((area.Name))
	}

	return nil
}

func commandExplore(cfg *config, args []string) error {
	if len(args) == 0 {
		fmt.Println("you must provide a location area name")
		return nil
	}

	locName := args[0]
	url := "https://pokeapi.co/api/v2/location-area/" + locName

	fmt.Printf("Exploring %s...\n", locName)

	var exploreResp PokemonEncounters

	val, ok := cfg.cache.Get(url)
	if ok {
		if err := json.Unmarshal(val, &exploreResp); err != nil {
			return err
		}
	} else {
		res, err := http.Get(url)
		if err != nil {
			return err
		}
		defer res.Body.Close()

		if res.StatusCode > 299 {
			fmt.Printf("bad status code: %v\n", res.StatusCode)
			return nil
		}

		data, err := io.ReadAll(res.Body)
		if err != nil {
			return err
		}

		cfg.cache.Add(url, data)

		if err := json.Unmarshal(data, &exploreResp); err != nil {
			return err
		}
	}

	fmt.Println("Found Pokemon:")
	for _, encounter := range exploreResp.PokemonEncounters {
		fmt.Printf("- %s\n", encounter.Pokemon.Name)
	}

	return nil
}

func commandCatch(cfg *config, args []string) error {
	if len(args) == 0 {
		fmt.Println("you must provide a pokemon name")
		return nil
	}

	name := args[0]
	url := "https://pokeapi.co/api/v2/pokemon/" + name
	fmt.Printf("Throwing a Pokeball at %s...\n", name)

	var pokemon Pokemon

	val, ok := cfg.cache.Get(url)
	if ok {
		if err := json.Unmarshal(val, &pokemon); err != nil {
			return err
		}
	} else {
		res, err := http.Get(url)
		if err != nil {
			return err
		}
		defer res.Body.Close()

		if res.StatusCode > 299 {
			fmt.Printf("bad status code: %v\n", res.StatusCode)
		}

		data, err := io.ReadAll(res.Body)
		if err != nil {
			return err
		}

		cfg.cache.Add(url, data)

		if err := json.Unmarshal(data, &pokemon); err != nil {
			return err
		}

	}

	randomValue := rand.IntN(pokemon.BaseExperience)

	if randomValue > 40 {
		fmt.Printf("%s escaped\n", name)
		return nil
	}

	fmt.Printf("%s was caught!\n", name)
	cfg.caughtPokemon[name] = pokemon
	return nil
}

func commandInspect(cfg *config, args []string) error {
	if len(args) == 0 {
		fmt.Println("you must provide a pokemon name")
		return nil
	}

	name := args[0]
	fmt.Printf("Throwing a Pokeball at %s...\n", name)

	pokemon, ok := cfg.caughtPokemon[name]

	if !ok {
		fmt.Println("you have not caught that pokemon")
		return nil
	}

	fmt.Printf("Name: %s\n", pokemon.Name)
	fmt.Printf("Height: %d\n", pokemon.Height)
	fmt.Printf("Weight: %d\n", pokemon.Weight)

	fmt.Println("Stats:")
	for _, stats := range pokemon.Stats {
		fmt.Printf("  -%s: %d\n", stats.Stat.Name, stats.BaseStat)
	}

	fmt.Println("Types:")
	for _, types := range pokemon.Types {
		fmt.Printf("  -%s\n", types.Type.Name)
	}
	return nil
}

func commandPokedex(cfg *config, args []string) error {
	if len(cfg.caughtPokemon) == 0 {
		fmt.Println("Your Pokedex is empty. Go catch some Pokemon!")
		return nil
	}

	fmt.Println("Your Pokedex:")
	for name := range cfg.caughtPokemon {
		fmt.Printf(" - %s\n", name)
	}
	return nil
}

func getCommands() map[string]cliCommand {
	return map[string]cliCommand{
		"help": {
			name:        "help",
			description: "Displays a help message",
			callback:    commandHelp,
		},
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callback:    commandExit,
		},
		"map": {
			name:        "map",
			description: "Display the next 20 location areas",
			callback:    commandMap,
		},
		"mapb": {
			name:        "map",
			description: "Display the previous 20 location areas",
			callback:    commandMapb,
		},
		"explore": {
			name:        "explore <location_area>",
			description: "Explore a location area to see its Pokemon",
			callback:    commandExplore,
		},
		"catch": {
			name:        "catch <pokemon_name>",
			description: "Catch a Pokemon",
			callback:    commandCatch,
		},
		"inspect": {
			name:        "inspect <pokemon_name>",
			description: "Inspect a Pokemon",
			callback:    commandInspect,
		},
		"pokedex": {
			name:        "pokedex list",
			description: "Display the pokedex catched list",
			callback:    commandPokedex,
		},
	}
}
