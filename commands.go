package main

import (
	"encoding/json"
	"fmt"
	"io"
	"math/rand"
	"net/http"
	"os"
	"sort"
	"strings"
	"time"
)

// The default first page for location-areas (20 per page)
const defaultLocationsURL = "https://pokeapi.co/api/v2/location-area?limit=20"

// cliCommand describes a REPL command
type cliCommand struct {
	name        string
	description string
	callback    func(*config, []string) error
}

// Commands registry (used by repl.go)
var commands = map[string]cliCommand{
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
		description: "List the next 20 location areas",
		callback:    commandMap,
	},
	"mapb": {
		name:        "mapb",
		description: "List the previous 20 location areas",
		callback:    commandMapb,
	},
	"explore": {
		name:        "explore",
		description: "Explore a location area to list its Pokémon (usage: explore <area_name>)",
		callback:    commandExplore,
	},
	"catch": {
		name:        "catch",
		description: "Try to catch a Pokémon (usage: catch <pokemon_name>)",
		callback:    commandCatch,
	},
	"inspect": {
		name:        "inspect",
		description: "Inspect a caught Pokémon (usage: inspect <pokemon_name>)",
		callback:    commandInspect,
	},
	"pokedex": {
		name:        "pokedex",
		description: "List all caught Pokémon",
		callback:    commandPokedex,
	},
}

// ---------- Command callbacks ----------

func commandHelp(_ *config, _ []string) error {
	fmt.Println("Welcome to the Pokedex!")
	fmt.Println("Usage:")

	// Print a stable list (avoid init cycles by not ranging over 'commands' here)
	keys := []string{"help", "exit", "map", "mapb", "explore", "catch", "inspect", "pokedex"}
	for _, k := range keys {
		switch k {
		case "help":
			fmt.Println("help: Displays a help message")
		case "exit":
			fmt.Println("exit: Exit the Pokedex")
		case "map":
			fmt.Println("map: List the next 20 location areas")
		case "mapb":
			fmt.Println("mapb: List the previous 20 location areas")
		case "explore":
			fmt.Println("explore: Explore a location area (usage: explore <area_name>)")
		case "catch":
			fmt.Println("catch: Try to catch a Pokémon (usage: catch <pokemon_name>)")
		case "inspect":
			fmt.Println("inspect: Inspect a caught Pokémon (usage: inspect <pokemon_name>)")
		case "pokedex":
			fmt.Println("pokedex: List all caught Pokémon")
		}
	}
	return nil
}

func commandExit(_ *config, _ []string) error {
	fmt.Println("Closing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commandMap(cfg *config, _ []string) error {
	// page to fetch: next if we have it, otherwise the default first page
	url := defaultLocationsURL
	if cfg.next != nil && *cfg.next != "" {
		url = *cfg.next
	}

	names, next, prev, err := fetchLocationPage(url)
	if err != nil {
		return fmt.Errorf("failed to fetch locations: %w", err)
	}

	for _, n := range names {
		fmt.Println(n)
	}

	// Update pagination pointers
	cfg.next = next
	cfg.previous = prev
	return nil
}

func commandMapb(cfg *config, _ []string) error {
	// must have a previous page
	if cfg.previous == nil || *cfg.previous == "" {
		fmt.Println("you're on the first page")
		return nil
	}

	url := *cfg.previous

	names, next, prev, err := fetchLocationPage(url)
	if err != nil {
		return fmt.Errorf("failed to fetch previous locations: %w", err)
	}

	for _, n := range names {
		fmt.Println(n)
	}

	// Update pagination pointers
	cfg.next = next
	cfg.previous = prev
	return nil
}

func commandExplore(_ *config, args []string) error {
	if len(args) < 1 {
		fmt.Println("usage: explore <area_name>")
		return nil
	}

	area := strings.TrimSpace(strings.ToLower(args[0]))
	if area == "" {
		fmt.Println("usage: explore <area_name>")
		return nil
	}

	fmt.Printf("Exploring %s...\n", area)

	// Build the endpoint for a single location area
	url := "https://pokeapi.co/api/v2/location-area/" + area

	res, err := http.Get(url)
	if err != nil {
		return fmt.Errorf("error requesting location-area: %w", err)
	}
	defer res.Body.Close()

	if res.StatusCode < 200 || res.StatusCode > 299 {
		return fmt.Errorf("non-OK response: %s", res.Status)
	}

	body, err := io.ReadAll(res.Body)
	if err != nil {
		return fmt.Errorf("error reading response: %w", err)
	}

	// Minimal struct for the pieces we need
	var detail struct {
		PokemonEncounters []struct {
			Pokemon struct {
				Name string `json:"name"`
			} `json:"pokemon"`
		} `json:"pokemon_encounters"`
	}

	if err := json.Unmarshal(body, &detail); err != nil {
		return fmt.Errorf("error decoding response: %w", err)
	}

	fmt.Println("Found Pokemon:")
	if len(detail.PokemonEncounters) == 0 {
		fmt.Println(" (none)")
		return nil
	}
	for _, enc := range detail.PokemonEncounters {
		if name := strings.TrimSpace(enc.Pokemon.Name); name != "" {
			fmt.Printf(" - %s\n", name)
		}
	}
	return nil
}

func commandCatch(cfg *config, args []string) error {
	if len(args) < 1 {
		fmt.Println("usage: catch <pokemon_name>")
		return nil
	}

	name := strings.ToLower(strings.TrimSpace(args[0]))
	if name == "" {
		fmt.Println("usage: catch <pokemon_name>")
		return nil
	}

	fmt.Printf("Throwing a Pokeball at %s...\n", name)

	url := "https://pokeapi.co/api/v2/pokemon/" + name
	res, err := http.Get(url)
	if err != nil {
		return fmt.Errorf("error getting pokemon: %w", err)
	}
	defer res.Body.Close()

	if res.StatusCode < 200 || res.StatusCode > 299 {
		fmt.Printf("could not find pokemon %s\n", name)
		return nil
	}

	body, err := io.ReadAll(res.Body)
	if err != nil {
		return fmt.Errorf("error reading response: %w", err)
	}

	// Decode enough fields to support inspect
	var p struct {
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
	if err := json.Unmarshal(body, &p); err != nil {
		return fmt.Errorf("error decoding pokemon: %w", err)
	}

	// Chance to catch: harder with higher base experience
	chance := 0.5 - float64(p.BaseExperience)/800.0
	if chance < 0.1 {
		chance = 0.1
	}
	if chance > 0.9 {
		chance = 0.9
	}

	rand.Seed(time.Now().UnixNano())
	if rand.Float64() <= chance {
		if cfg.pokedex == nil {
			cfg.pokedex = make(map[string]caughtPokemon)
		}

		// Convert stats/types to our stored types
		stats := make([]pokemonStat, 0, len(p.Stats))
		for _, s := range p.Stats {
			stats = append(stats, pokemonStat{
				Name:  s.Stat.Name,
				Value: s.BaseStat,
			})
		}
		types := make([]string, 0, len(p.Types))
		for _, t := range p.Types {
			types = append(types, t.Type.Name)
		}

		cfg.pokedex[name] = caughtPokemon{
			Name:           p.Name,
			Height:         p.Height,
			Weight:         p.Weight,
			BaseExperience: p.BaseExperience,
			Stats:          stats,
			Types:          types,
		}
		fmt.Printf("%s was caught!\n", name)
		fmt.Println("You may now inspect it with the inspect command.")
	} else {
		fmt.Printf("%s escaped!\n", name)
	}

	return nil
}

func commandInspect(cfg *config, args []string) error {
	if len(args) < 1 {
		fmt.Println("usage: inspect <pokemon_name>")
		return nil
	}

	name := strings.ToLower(strings.TrimSpace(args[0]))
	if name == "" {
		fmt.Println("usage: inspect <pokemon_name>")
		return nil
	}

	if cfg.pokedex == nil {
		fmt.Println("you have not caught that pokemon")
		return nil
	}

	mon, ok := cfg.pokedex[name]
	if !ok {
		fmt.Println("you have not caught that pokemon")
		return nil
	}

	fmt.Printf("Name: %s\n", mon.Name)
	fmt.Printf("Height: %d\n", mon.Height)
	fmt.Printf("Weight: %d\n", mon.Weight)
	fmt.Println("Stats:")
	for _, s := range mon.Stats {
		fmt.Printf("  -%s: %d\n", s.Name, s.Value)
	}
	fmt.Println("Types:")
	for _, t := range mon.Types {
		fmt.Printf("  - %s\n", t)
	}

	return nil
}

func commandPokedex(cfg *config, _ []string) error {
	fmt.Println("Your Pokedex:")
	if cfg.pokedex == nil || len(cfg.pokedex) == 0 {
		// Nothing else to print; spec doesn't require an explicit "empty" line
		return nil
	}
	names := make([]string, 0, len(cfg.pokedex))
	for k := range cfg.pokedex {
		names = append(names, k)
	}
	sort.Strings(names)
	for _, n := range names {
		fmt.Printf(" - %s\n", n)
	}
	return nil
}

// ---------- PokeAPI fetch helper ----------

// Minimal shape of PokeAPI location-area list response
type locationListResp struct {
	Next     *string `json:"next"`
	Previous *string `json:"previous"`
	Results  []struct {
		Name string `json:"name"`
		URL  string `json:"url"`
	} `json:"results"`
}

func fetchLocationPage(url string) (names []string, next, prev *string, err error) {
	res, err := http.Get(url)
	if err != nil {
		return nil, nil, nil, err
	}
	defer res.Body.Close()

	if res.StatusCode < 200 || res.StatusCode > 299 {
		return nil, nil, nil, fmt.Errorf("non-OK status: %s", res.Status)
	}

	var payload locationListResp
	if err := json.NewDecoder(res.Body).Decode(&payload); err != nil {
		return nil, nil, nil, err
	}

	names = make([]string, 0, len(payload.Results))
	for _, r := range payload.Results {
		names = append(names, r.Name)
	}
	return names, payload.Next, payload.Previous, nil
}

