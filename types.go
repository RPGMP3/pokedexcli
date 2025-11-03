package main

// config holds REPL session state, like pagination URLs for PokeAPI mapping.
type config struct {
	next     *string
	previous *string
	pokedex  map[string]caughtPokemon
}

type caughtPokemon struct {
	Name           string
	Height         int
	Weight         int
	BaseExperience int
	Stats          []pokemonStat
	Types          []string
}

type pokemonStat struct {
	Name  string
	Value int
}

