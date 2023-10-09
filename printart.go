package main

import (
	"fmt"
	"strings"
)

func PrintArt(s string, tab map[rune][]string) {
	lines := strings.Split(strings.ReplaceAll(s, "\\n", "\n"), "\n")

	for _, line := range lines {

		if line == "" {
			fmt.Println()
			continue
		}
		ma := []rune(s)
		if len(ma) != len(s) {
			fmt.Println("les caracteres ne sont prises en compte")
			return
		}
		//Parcour chaque ligne d map avec comme taille max 8
		for i := 0; i < 8; i++ {
			//Parcourir chaque ligne du caractère
			for x := 0; x < len(line); x++ {
				fmt.Print(tab[rune(line[x])][i])
			}
			fmt.Println()

		}
	}
}
