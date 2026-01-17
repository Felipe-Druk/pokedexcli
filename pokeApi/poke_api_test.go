package pokeapi

import "testing"

func TestPokeApi(t *testing.T) {
	areas := GetLocationAreas()
	if len(areas) == 0 {
		t.Errorf("Expected non-empty location areas, got empty slice")
	}
	if len(areas) < 20 {
		t.Errorf("Expected at least 20 location areas, got %d", len(areas))
	}
	if areas[0].Name == "" || areas[0].URL == "" {
		t.Errorf("Expected valid name and URL for the first location area, got name: %q, URL: %q", areas[0].Name, areas[0].URL)
	}
	println("First location area:", areas[0].Name, areas[0].URL)
}

func TestPokeApiExploreLocation(t *testing.T) {
	pokemons := ExploreLocationArea("pastoria-city-area")
	if len(pokemons) == 0 {
		t.Errorf("Expected non-empty pokemons in location area, got empty slice")
	}
	if pokemons[0].Name == "" || pokemons[0].URL == "" {
		t.Errorf("Expected valid name and URL for the first pokemon, got name: %q, URL: %q", pokemons[0].Name, pokemons[0].URL)
	}
	found := false
	for p := range pokemons {
		if pokemons[p].Name == "tentacool" || pokemons[p].URL == "tentacruel" {
			found = true
		}
	}
	if !found {
		t.Errorf("Expected to find 'tentacool' or 'tentacruel' in pokemons, but did not")
	}
}

func TestPokeApiGetPokemon(t *testing.T) {

}
