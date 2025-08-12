package main

import (
	"errors"
	"fmt"
)

func commandPokedex(cfg *config, args ...string) error {
	if len(cfg.pokedex) == 0 {
		return errors.New("Your pokedex is empty, go catch em all!")
	}

	for _, e := range cfg.pokedex {
		fmt.Printf(" - %s\n", e.Name)
	}

	return nil
}
