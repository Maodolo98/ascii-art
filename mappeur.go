package main

import (
	"fmt"
	"os"
	"strings"
	//"strings"
)

func Read(file string) (map[rune][]string, error) {
	input, err := os.ReadFile(file)
	if err != nil {
		return nil, fmt.Errorf("Erreur de lecture %v", err)
	}

	tab := map[rune][]string{}

	rep := strings.ReplaceAll(string(input), "\r", "")
	div := strings.Split(rep, "\n")

	key := ' '
	lignes := []string{}

	for i, ligne := range div {
		i++

		if i%9 == 0 {
			lignes = append(lignes, ligne)
			tab[key] = lignes
			key++
			lignes = nil
		}
		if ligne != "" {
			lignes = append(lignes, ligne)
		}
	}
	return tab, nil
}
