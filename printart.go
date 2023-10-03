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
		//verify if line is vide

		// if len(line) < 1 {
		// 	if i != len(line)-1{
		// 		fmt.Print("\n")
		// 	} else {
		// 		return
		// 	}
		// 	continue
		// } else {
		//Parcour chaque ligne d map avec comme taille max 8
		for i := 0; i < 8; i++ {
			//Parcourir chaque ligne du caractère
			for x := 0; x < len(line); x++ {
				fmt.Print(tab[rune(line[x])][i])
			}
			fmt.Println(i)

		}
		//}
	}
}

// func PrintArt(text string, map[rune]string) {
// 	// ch := []rune(s)
// 	// dict, _ := Read("standard.txt")
// 	// var tab []string
// 	// var sortie string
// 	// for _, x := range ch {
// 	// 	tab = append(tab, dict[x])
// 	// }
// 	// sortie = strings.Join(tab, "")

// 	// fmt.Print(sortie)

// }
