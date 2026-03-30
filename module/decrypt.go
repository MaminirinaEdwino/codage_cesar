package module

import (
	"fmt"
	"slices"
	"strings"
)

const Dictionnary = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"

func DecryptPosition(encrypt int, key int) int {
	return (26 + (encrypt - key)) % 26
}

func DecryptWithUnkownkey(dataSource string) {
	dico := strings.Split(Dictionnary, "")
	data := strings.Split(dataSource, "")

	choice := "o"
	keyCount := 0
	for choice == "o" {
		fmt.Printf("clé : %d\n", keyCount)
		for _, encrypt := range data {
			if slices.Index(dico, encrypt) > -1 {
				if DecryptPosition(slices.Index(dico, encrypt), keyCount) >= 0 {
					fmt.Print(dico[DecryptPosition(slices.Index(dico, encrypt), keyCount)])
				}
			}else{
				fmt.Print(encrypt)
			}
		}
		fmt.Print("\nContinue : ")
		fmt.Scan(&choice)
		if choice == "o" {
			keyCount++
		}
	}
}
