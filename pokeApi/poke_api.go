package pokeapi

import (
	"encoding/json"
	"io"
	"log"
	"net/http"

	"github.com/Felipe-Druk/pokedexcli/types"
)

type LocationArea struct {
	Name               string             `json:"name"`
	Pokemon_encounters []PokemonEncounter `json:"pokemon_encounters"`
	URL                string             `json:"url"`
}

type locationAreasBody struct {
	Next    string         `json:"next"`
	Results []LocationArea `json:"results"`
}

type PokemonEncounter struct {
	Pokemon         types.Pokemon `json:"pokemon"`
	Version_details []interface{} `json:"version_details"`
}

const locationAreaAPIURL = "https://pokeapi.co/api/v2/location-area"

const pokemonAPIURL = "https://pokeapi.co/api/v2/pokemon/"

var nextLocationAreaURL string = "https://pokeapi.co/api/v2/location-area"

func GetLocationAreas() []LocationArea {
	apiURL := nextLocationAreaURL
	response, err := http.Get(apiURL)
	if err != nil {
		log.Fatalf("Error in reques location-area : %v", err)
	}
	defer response.Body.Close()

	body, err := io.ReadAll(response.Body)
	if err != nil {
		log.Fatalf("Error in read body location-area: %v", err)
	}
	var areas locationAreasBody
	err = json.Unmarshal(body, &areas)

	if err != nil {
		log.Fatalf("Error in parse JSON of location-ara: %v", err)
	}
	nextLocationAreaURL = areas.Next
	return areas.Results
}

func ExploreLocationArea(area_name string) []types.Pokemon {
	apiURL := locationAreaAPIURL + "/" + area_name
	response, err := http.Get(apiURL)
	if err != nil {
		log.Fatalf("Error in reques location-area %s : %v", area_name, err)
	}
	defer response.Body.Close()

	body, err := io.ReadAll(response.Body)
	if err != nil {
		log.Fatalf("Error in read body location-area %s: %v", area_name, err)
	}
	var area LocationArea
	err = json.Unmarshal(body, &area)
	if err != nil {
		log.Fatalf("Error in parse JSON of location-ara %s: %v", area_name, err)
	}
	var pokemons []types.Pokemon
	for _, encounter := range area.Pokemon_encounters {
		pokemons = append(pokemons, encounter.Pokemon)
	}
	return pokemons
}

func GetPokemon(pokemon_name string) types.Pokemon {
	apiURL := pokemonAPIURL + pokemon_name
	response, err := http.Get(apiURL)
	if err != nil {
		log.Fatalf("Error in reques to pokemon  %s : %v", pokemon_name, err)
	}
	defer response.Body.Close()

	body, err := io.ReadAll(response.Body)
	if err != nil {
		log.Fatalf("Error in read body to pokemon  %s: %v", pokemon_name, err)
	}

	var pokemon types.Pokemon
	err = json.Unmarshal(body, &pokemon)
	if err != nil {
		log.Fatalf("Error in parse JSON of pokemon %s: %v", pokemon_name, err)
	}
	return pokemon
}
