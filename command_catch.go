package main

import (
	"errors"
	"fmt"
	"math/rand"
)

func commandCatch(cfg *config, args ...string) error {
	if len(args) < 1 {
		return errors.New("provide a pokemon name")
	}

	name := args[0]
	pokemon, err := cfg.pokeapiClient.CatchPokemon(name)
	if err != nil {
		return errors.New("Pokemon not found")
	}

	fmt.Printf("Throwing a Pokeball at %s...\n", pokemon.Name)
	chance := rand.Intn(pokemon.BaseExperience)
	if chance >= pokemon.BaseExperience - 15 {
		// catch
		fmt.Printf("%s was caught!\n", pokemon.Name)
		cfg.pokedex[pokemon.Name] = pokemon
	} else {
		// escaped
		fmt.Printf("%s escaped!\n", pokemon.Name)
	}

	return nil
}
