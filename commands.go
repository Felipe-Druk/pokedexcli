package main

import (
	"os"
	"os/exec"

	"github.com/Felipe-Druk/pokedexcli/internal"
	pokeapi "github.com/Felipe-Druk/pokedexcli/pokeApi"
	typesPokedex "github.com/Felipe-Druk/pokedexcli/types"
)

var globalCache internal.Cache = *internal.NewCache()
var globalPokedex internal.Pokedex = *internal.NewPokedex()

const last_map_key = "last_map"

type cliCommand struct {
	name        string
	description string
	callback    func(arg ...string) error
	numArgs     uint
}

func commandExit(args ...string) error {
	println("\nClosing the Pokedex... Goodbye!")
	os.Exit(0)
	return nil
}

func commadMap(args ...string) error {
	areas := pokeapi.GetLocationAreas()
	areas_cache := []byte{}
	for _, area := range areas {
		println(area.Name)
		areas_cache = append(areas_cache, []byte(area.Name+"\n")...)
	}
	globalCache.Add(last_map_key, areas_cache)
	return nil
}

func commadMapb(args ...string) error {
	names, found := globalCache.Get(last_map_key)
	if !found {
		println("No previous map data available in cache.")
		return nil
	}
	println(string(names))
	return nil
}

func commadExplore(args ...string) error {

	if len(args) < 2 {
		println("Please provide a location area name to explore. ")
		println("Use explore <location-area>")
		return nil
	}
	location_name := args[1]
	pokemons := pokeapi.ExploreLocationArea(location_name)
	println("Exploring", location_name+"...")
	println("Found Pokemon:")
	for _, pokemon := range pokemons {
		println("- ", pokemon.Name)
	}
	println()
	return nil
}

func commadCatch(args ...string) error {

	if len(args) < 2 {
		println("Please provide a pokemon area name or id catch. ")
		println("Use catch <Pokemon name or ID>")
		return nil
	}
	pokemon_name := args[1]
	pokemon := pokeapi.GetPokemon(pokemon_name)

	println("Throwing a Pokeball at", pokemon.Name+"...")
	if typesPokedex.ThrtryToCatchPokemon(pokemon) {
		println(pokemon_name, " was caught!")
		println("You may now inspect it with the inspect command.")
		internal.RegisterPokemon(&globalPokedex, pokemon)
		return nil
	}

	println(pokemon_name, " was not  caught!, try again")

	return nil
}

func commadInspect(args ...string) error {

	if len(args) < 2 {
		println("Please provide a pokemon name to inspect. ")
		println("Use inspect <Pokemon name or ID>")
		return nil
	}
	pokemon_name := args[1]
	pokemon, result := internal.GetPokemon(&globalPokedex, pokemon_name)

	if result {
		println("")
		println(typesPokedex.PokemonToString(pokemon))
		return nil
	}
	println("You dont have this pokemon, try to catch")
	return nil
}

func commadPokedex(args ...string) error {

	pokemons := internal.GetAllPokemons(&globalPokedex)
	println("Your Pokedex:")
	for p := range pokemons {
		println(" -", pokemons[p].Name)
	}

	return nil
}

func commadClear(args ...string) error {
	cmd := exec.Command("clear")
	cmd.Stdout = os.Stdout
	err := cmd.Run()
	if err != nil {
		println("Error in call to #clear# commad")
	}
	return err
}

var commands map[string]cliCommand

func commandHelp(args ...string) error {
	for _, commad := range commands {
		println(commad.name + ": ")
		println(commad.description)
		println()
	}
	return nil
}

func init() {
	commands = map[string]cliCommand{
		"exit": {
			name:        "exit",
			description: "Exit the Pokedex",
			callback:    commandExit,
			numArgs:     0,
		},
		"help": {
			name:        "help",
			description: "Displays a help message",
			callback:    commandHelp,
			numArgs:     0,
		},
		"map": {
			name:        "map",
			description: "Displays the 20 location areas from PokeAPI, in the next call shows the next 20",
			callback:    commadMap,
			numArgs:     0,
		},
		"mapb": {
			name:        "mapb",
			description: "Displays the previous 20 location areas from PokeAPI, only if available in cache",
			callback:    commadMapb,
			numArgs:     0,
		},
		"explore": {
			name:        "explore",
			description: "Explore a location area to see which pokemons are there",
			callback:    commadExplore,
			numArgs:     1,
		},
		"catch": {
			name:        "catch",
			description: "Try to catch de pokemon",
			callback:    commadCatch,
			numArgs:     1,
		},
		"inspect": {
			name:        "inspect",
			description: "inspect pokemon if alredy in the pokedex",
			callback:    commadInspect,
			numArgs:     1,
		},
		"pokedex": {
			name:        "pokedex",
			description: "list all pokemon name register in the pokedex",
			callback:    commadPokedex,
			numArgs:     0,
		},
		"clear": {
			name:        "clear",
			description: "clean the console",
			callback:    commadClear,
			numArgs:     0,
		},
	}
}
