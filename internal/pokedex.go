package internal

import (
	"maps"
	"slices"
	"sync"

	"github.com/Felipe-Druk/pokedexcli/types"
)

type Pokedex struct {
	registers map[string]types.Pokemon
	mux       *sync.Mutex
}

var pokedex *Pokedex = nil

func NewPokedex() *Pokedex {
	if pokedex != nil {
		return pokedex
	}
	pokedex = &Pokedex{
		registers: make(map[string]types.Pokemon),
		mux:       &sync.Mutex{},
	}
	return pokedex
}

func RegisterPokemon(p *Pokedex, pokemon types.Pokemon) bool {
	if pokedex == nil {
		return false
	}
	p.mux.Lock()
	defer p.mux.Unlock()

	_, exists := p.registers[pokemon.Name]
	if !exists {
		p.registers[pokemon.Name] = pokemon
	}
	return true
}

func GetPokemon(p *Pokedex, pokemon_name string) (types.Pokemon, bool) {
	if pokedex == nil {
		return types.Pokemon{}, false
	}
	p.mux.Lock()
	defer p.mux.Unlock()
	pokemon, exists := p.registers[pokemon_name]
	if !exists {
		return pokemon, false
	}
	return pokemon, true
}

func GetAllPokemons(p *Pokedex) []types.Pokemon {
	p.mux.Lock()
	defer p.mux.Unlock()
	return slices.Collect(maps.Values(p.registers))
}
