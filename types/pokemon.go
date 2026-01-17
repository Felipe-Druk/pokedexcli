package types

import (
	"fmt"
	"math/rand"
	"strings"
)

type BaseInfo struct {
	Name string `json:"name"`
	Url  string `json:"url"`
}

type Type struct {
	Sloct uint     `json:"sloct"`
	Info  BaseInfo `json:"type"`
}

type BaseStat struct {
	Value    uint     `json:"base_stat"`
	BaseInfo BaseInfo `json:"stat"`
}

type Pokemon struct {
	Id   uint   `json:"id"`
	Name string `json:"name"`
	URL  string `json:"url"`

	Height     uint `json:"height"`
	Is_default bool `json:"is_default"`
	Order      uint `json:"order"`
	Weight     uint `json:"weight"`

	Types     []Type     `json:"types"`
	BaseStats []BaseStat `json:"stats"`
}

func ThrtryToCatchPokemon(objective Pokemon) bool {
	return (rand.Int()%int(objective.Height))%3 == 0
}

func BaseStatToString(baseStat BaseStat) string {
	return fmt.Sprintf("-%s: %d", baseStat.BaseInfo.Name, baseStat.Value)
}

func PokemonToString(pokemon Pokemon) string {

	var string_types strings.Builder
	string_types.WriteString("\nTypes:")
	for t := range pokemon.Types {
		string_types.WriteString("\n  - " + pokemon.Types[t].Info.Name)
	}

	var string_stats strings.Builder
	string_stats.WriteString("\nStats:")
	for s := range pokemon.BaseStats {
		string_stats.WriteString(("\n  " + BaseStatToString(pokemon.BaseStats[s])))
	}

	return fmt.Sprintf("Name: %s\nHeight: %d\nWeight: %d%s",
		pokemon.Name, pokemon.Height, pokemon.Weight, string_stats.String()) + string_types.String()
}
