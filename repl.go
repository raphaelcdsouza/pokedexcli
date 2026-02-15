package main

import (
	"encoding/json"
	"fmt"
	"io"
	"net/http"
	"os"
	"strings"
	"math/rand/v2"

	"github.com/raphaelcdsouza/pokedexcli/internal/pokecache"
)

type cliCommand struct {
	name string
	description string
	callback func(c *config, params ...string) error
}

type config struct {
	Next string
	Previous string
	cache *pokecache.Cache
}


var commands = map[string]cliCommand{}

func init() {
	commands = map[string]cliCommand{
		"help": { name: "help", description: "Display a help message", callback: commandHelp },
		"exit": { name: "exit", description: "Exit the Pokedex", callback: commandExit },
		"map": { name: "map", description: "Display a list of 20 Pokemon locations", callback: commandMap },
		"mapb": { name: "mapb", description: "Display the previous list of 20 Pokemon locations", callback: commandMapb },
		"explore": { name: "explore", description: "Display a list of 20 Pokemon locations and the Pokemon that can be found there", callback: commandExplore },
		"catch": { name: "catch", description: "Catch a Pokemon by name", callback: commandCatch },
		"inspect": { name: "inspect", description: "Inspect a Pokemon in your Pokedex by name", callback: commandInspect },
		"pokedex": { name: "pokedex", description: "List the Pokemon in your Pokedex", callback: commandPokedex },
	}
}

func cleanInput(text string) []string {
	return strings.Fields(strings.ToLower(text))
}

func parseData[T any](data []byte) (T, error) {
	var response T
	
	err := json.Unmarshal(data, &response)
	if err != nil {
		return *new(T), err
	}

	return response, nil
}

func callEndpoint[T any](endpoint string) (T, []byte, error) {
	res, err := http.Get(endpoint)

	if err != nil {
		return *new(T), nil, err
	}

	defer res.Body.Close()

	data, err := io.ReadAll(res.Body)

	if err != nil {
		return *new(T), nil, err
	}

	response, err := parseData[T](data)

	if err != nil {
		return *new(T), nil, err
	}

	return response, data, nil
}

func callEndpointWithCache[T any](endpoint string, cache *pokecache.Cache) (T, error) {
	var response T
	var err error

	cachedData, ok := cache.Get(endpoint)

	if ok {
		response, err = parseData[T](cachedData)
		if err != nil {
			return *new(T), err
		}
	} else {
		var data []byte
		response, data, err = callEndpoint[T](endpoint)
		if err != nil {
			return *new(T), err
		}
		cache.Add(endpoint, data)
	}

	if err != nil {
		return *new(T), err
	}

	return response, nil
}

func callAndPrintWithCache[T any](endpoint string, printFunc func(data T), cache *pokecache.Cache) (T, error) {
	response, err := callEndpointWithCache[T](endpoint, cache)
	if err != nil {
		return *new(T), err
	}

	printFunc(response)
	return response, nil
}

func commandExit(c *config, params ...string) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commandHelp(c *config, params ...string) error {
	fmt.Print("Welcome to the Pokedex!\nUsage:\n\n")
	for _, command := range commands {
		fmt.Printf("%s:\t\t%s\n", command.name, command.description)
	}
	return nil
}

type pokemonGenericResource struct {
	Name string `json:"name"`
	URL string `json:"url"`
}

type pokemonLocationResponse struct {
	Count int `json:"count"`
	Next string `json:"next"`
	Previous string `json:"previous"`
	Results []pokemonGenericResource `json:"results"`
}

func printPokemonLocation(response pokemonLocationResponse) {
	for _, location := range response.Results {
		fmt.Printf("%s\n", location.Name)
	}
}

func commandMap(c *config, params ...string) error {
	response, err := callAndPrintWithCache(c.Next, printPokemonLocation, c.cache)
	if err != nil {
		return err
	}

	c.Next = response.Next
	if response.Previous != "" {
		c.Previous = response.Previous
	}
	return nil
}

func commandMapb(c *config, params ...string) error {
	response, err := callAndPrintWithCache(c.Previous, printPokemonLocation, c.cache)
	if err != nil {
		return err
	}

	c.Next = response.Next
	if response.Previous != "" {
		c.Previous = response.Previous
	}
	return nil
}

type pokemonLocationEncounter struct {
	Pokemon pokemonGenericResource `json:"pokemon"`
	VersionDetails []struct {
		EncounterDetails []struct {
			Chance int `json:"chance"`
			ConditionValues []pokemonGenericResource `json:"condition_values"`
			MaxLevel int `json:"max_level"`
			Method pokemonGenericResource `json:"method"`
			MinLevel int `json:"min_level"`
		} `json:"encounter_details"`
		Version pokemonGenericResource `json:"version"`
	  MaxChance int `json:"max_chance"`
	} `json:"version_details"`
}
	

type pokemonLocationEncounterMethodRatesResponse struct {
	EncounterMethodRates []struct {
		EncounterMethod pokemonGenericResource `json:"encounter_method"`
		VersionDetails []struct {
			Rate int `json:"rate"`
			Version pokemonGenericResource `json:"version"`
		} `json:"version_details"`
	} `json:"encounter_method_rates"`
	GameIndex int `json:"game_index"`
	ID int `json:"id"`
	Location pokemonGenericResource `json:"location"`
	Name string `json:"name"`
	Names []struct {
		Language pokemonGenericResource `json:"language"`
		Name string `json:"name"`
	} `json:"names"`
	PokemonEncounters []pokemonLocationEncounter `json:"pokemon_encounters"`
}

func printPokemonNames(response pokemonLocationEncounterMethodRatesResponse) {
	fmt.Println("Found Pokemon:")
	for _, encounter := range response.PokemonEncounters {
		fmt.Printf("- %s\n", encounter.Pokemon.Name)
	}
}

func commandExplore(c *config, params ...string) error {
	if len(params) < 1 {
		fmt.Println("Error: No location name provided.")
		return fmt.Errorf("please provide a location name")
	}

	locationName := params[0]
	endpoint := fmt.Sprintf("%s/location-area/%s", APIBaseURL, locationName)
	fmt.Printf("Exploring location %s...\n", locationName)

	_, err := callAndPrintWithCache(endpoint, printPokemonNames, c.cache) 
	if err != nil {
		return err
	}

	return nil
}

type pokemonResponse struct {
	Name string `json:"name"`
	BaseExperience float64 `json:"base_experience"`
	Height int `json:"height"`
	Weight int `json:"weight"`
	Stats []struct {
		Stat pokemonGenericResource `json:"stat"`
		BaseStat int `json:"base_stat"`
	} `json:"stats"`
	Types []struct {
		Type pokemonGenericResource `json:"type"`
	} `json:"types"`
}

func printPokemonCatch(response pokemonResponse) {
	pokemonName := response.Name

	baseExperience := int(response.BaseExperience)
	playerExperience := rand.IntN(100) + 80
	
	if playerExperience >= baseExperience {
		fmt.Printf("%s was caught!\n", pokemonName)
		fmt.Println("You may now inspect it with the 'inspect' command.")
	} else {
		fmt.Printf("%s escaped!\n", pokemonName)
	}
}

type pokedexEntry struct {
	Name string
	Height int
	Weight int
	Stats map[string]int
	Types []string
}

var pokedexEntries = make(map[string]pokedexEntry)

func commandCatch(c *config, params ...string) error {
	if len(params) < 1 {
		fmt.Println("Error: No Pokemon name provided.")
		return fmt.Errorf("please provide a Pokemon name")
	}

	pokemonName := params[0]
	endpoint := fmt.Sprintf("%s/pokemon/%s", APIBaseURL, pokemonName)
	fmt.Printf("Throwing a Pokeball at %s...\n", pokemonName)
	response, err := callAndPrintWithCache(endpoint, printPokemonCatch, c.cache)
	if err != nil {
		return err
	}

	pokedexEntries[pokemonName] = pokedexEntry{
		Name: response.Name,
		Height: response.Height,
		Weight: response.Weight,
		Stats: func() map[string]int {
			stats := make(map[string]int)
			for _, stat := range response.Stats {
				stats[stat.Stat.Name] = stat.BaseStat
			}
			return stats
		}(),
		Types: func() []string {
			var types []string
			for _, t := range response.Types {
				types = append(types, t.Type.Name)
			}
			return types
		}(),
	}

	return nil
}

func printPokedexEntry(entry pokedexEntry) {
	fmt.Printf("Name: %s\n", entry.Name)
	fmt.Printf("Height: %d\n", entry.Height)
	fmt.Printf("Weight: %d\n", entry.Weight)
	fmt.Printf("Stats:\n")
	for statName, statValue := range entry.Stats {
		fmt.Printf("  - %s: %d\n", statName, statValue)
	}
	fmt.Printf("Types:\n")
	for _, t := range entry.Types {
		fmt.Printf("  - %s\n", t)
	}
}

func commandInspect(_ *config, params ...string) error {
	if len(params) < 1 {
		fmt.Println("Error: No Pokemon name provided.")
		return fmt.Errorf("please provide a Pokemon name")
	}

	pokemonName := params[0]
	entry, ok := pokedexEntries[pokemonName]
	if !ok {
		fmt.Println("you have not caught that pokemon")
		return fmt.Errorf("%s is not in your Pokedex", pokemonName)
	}

	printPokedexEntry(entry)

	return nil
}

func commandPokedex(_ *config, _ ...string) error { 
	if len(pokedexEntries) == 0 {
		fmt.Println("Your Pokedex is empty. Catch some Pokemon to fill it up!")
		return nil
	}

	fmt.Println("Your Pokedex:")
	for name := range pokedexEntries {
		fmt.Printf(" - %s\n", name)
	}

	return nil
}
