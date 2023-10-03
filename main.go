package main

import (
	"fmt"
	"os"
)

//	func main(){
//	    print(art.String("HELLO"))
//	}
func main() {
	// Seed the random number generator for better randomness
	// rand.Seed(time.Now().UnixNano())

	// templates, err := Dictionnaire("standard.txt")
	// if err != nil {
	// 	fmt.Println("Erreur lors de la lecture du fichier de modèles:", err)
	// 	return
	// }

	// if len(templates) == 0 {
	// 	fmt.Println("Aucun modèle trouvé dans le fichier.")
	// 	return
	// }

	// // Choisissez un modèle au hasard
	// //selectedTemplate := templates[rand.Intn(len(templates))]

	// fmt.Println(templates[25])

	// text := "Hello WORD"
	// PrintArt(text)

	// tab, eroor := Dictionnaire("standard.txt")
	// if eroor != nil {
	// 	return
	// }
	// un := tab[33]
	// d:=tab[34]

	if len(os.Args) != 2 {
		fmt.Println("Usage: go run ascii_art.go <text>")
		return
	}

	text := os.Args[1]

	if len(text) == 0 {
		os.Exit(0)
	}

	var RuneText = []rune(text)

	var actif = false
	for i := 0; i < len(RuneText); i= i+2 {
		if RuneText[i] == '\\' && RuneText[i+1] == 'n' {
			actif = true
		} else {
			actif = false
			break
		}
		if i+1 == len(RuneText) {
			actif = true
			break
		}
	}
	if actif {
		for i := 0; i < len(RuneText); i++ {
			if i+1 == len(RuneText) {
				os.Exit(0)
			}
			if RuneText[i] == '\\' && RuneText[i+1] == 'n' {
				fmt.Println()
			}
		}
	}
	dict, _ := Read("standard.txt")
	PrintArt(text, dict)

}
