package main

import (
	"testing"

	pokeApi "github.com/Felipe-Druk/pokedexcli/pokeApi"
)

func TestCommands(t *testing.T) {

}

func TestCommnadMaps(t *testing.T) {
	areas := pokeApi.GetLocationAreas()
	if len(areas) == 0 {
		t.Errorf("Expected to get some areas from GetLocationAreas, got 0")
	}
	names_forCache := []byte{}
	for _, area := range areas {
		names_forCache = append(names_forCache, []byte(area.Name+"\n")...)
	}
	globalCache.Add(last_map_key, names_forCache)

	cachedData, found := globalCache.Get(last_map_key)
	if !found {
		t.Errorf("Expected to find cached data for key %q, but did not", last_map_key)
	}
	if string(cachedData) != string(names_forCache) {
		t.Errorf("Cached data does not match expected data.\nGot: %q\nExpected: %q", string(cachedData), string(names_forCache))
	}
}

func TestCommnadExplore(t *testing.T) {
	pokemons := pokeApi.ExploreLocationArea("pastoria-city-area")
	if len(pokemons) == 0 {
		t.Errorf("Expected to get some pokemons from ExploreLocationArea, got 0")
	}
	found := false
	for _, p := range pokemons {
		if p.Name == "tentacool" || p.Name == "tentacruel" {
			found = true
		}
	}
	if !found {
		t.Errorf("Expected to find 'tentacool' or 'tentacruel' in pokemons, but did not")
	}

	err := commadExplore("pastoria-city-area")
	if err != nil {
		t.Errorf("commadExplore returned an unexpected error: %v", err)
	}

}
