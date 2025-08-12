package main

import (
	"errors"
	"fmt"
)

func commandInspect(cfg *config, args ...string) error {
	if len(args) < 1 {
		return errors.New("provide a pokemon name")
	}

	name := args[0]
	pokemon, ok := cfg.pokedex[name]
	if !ok {
		return errors.New("you have not caught that pokemon")
	}

	fmt.Printf("Name: %s\nHeight: %d\nWeight: %d\nStats: \n", pokemon.Name, pokemon.Height, pokemon.Weight)
	
	statsStr := ""
	for _, stat := range pokemon.Stats {
		statsStr += fmt.Sprintf("  -%s: %d\n", stat.Stat.Name, stat.BaseStat)
	}

	fmt.Print(statsStr)

	fmt.Println("Types:")
	typesStr := ""

	for _, t := range pokemon.Types {
		typesStr += fmt.Sprintf("  - %s\n", t.Type.Name)
	}

	fmt.Print(typesStr)

	return nil
}
