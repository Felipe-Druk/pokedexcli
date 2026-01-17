package internal

import (
	"testing"
	"time"
)

func TestPokeCache(t *testing.T) {

	cache := NewCache()
	if cache == nil {
		t.Errorf("Expected non-nil PokeCache, got nil")
	}

	cache_other := NewCache()
	if cache != cache_other {
		t.Errorf("Expected singleton PokeCache instances to be the same, got different instances")
	}

	pokemonName := "pikachu"
	pokemonData := []byte(`{"name": "pikachu", "type": "electric"}`)

	cache.Add(pokemonName, pokemonData)

	retrievedData, found := cache.Get(pokemonName)
	if !found {
		t.Errorf("Expected to find cached data for %q, but it was not found", pokemonName)
	}
	if string(retrievedData) != string(pokemonData) {
		t.Errorf("Expected cached data %q, got %q", string(pokemonData), string(retrievedData))
	}

	_, notFound := cache.Get("bulbasaur")
	if notFound {
		t.Errorf("Expected not to find cached data for bulbasaur, but it was found")
	}
	cache.Add("charmander", []byte(`{"name": "charmander", "type": "fire"}`))
	cache.Add("squirtle", []byte(`{"name": "squirtle", "type": "water"}`))

	time.Sleep(seconToclean + 1*time.Second)

	_, foundAfterReap := cache.Get("charmander")
	if foundAfterReap {
		t.Errorf("Expected not to find cached data for charmander after reap, but it was found")
	}
	_, foundAfterReap = cache.Get("squirtle")
	if foundAfterReap {
		t.Errorf("Expected not to find cached data for squirtle after reap, but it was found")
	}
}
