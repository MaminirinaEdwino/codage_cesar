package module

import (
	"fmt"
	"slices"
	"strings"
)

const Dictionnary = "ABCDEFGHIJKLMNOPQRSTUVWXYZ"

func DecryptPosition(encrypt int, key int) int {
	return (26 - (encrypt - key)) % 26
}

func DecryptWithUnkownkey(dataSource string) {
	dico := strings.Split(Dictionnary, "")
	data := strings.Split(dataSource, "")

	choice := "o"
	keyCount := 1
	for choice == "o" {
		for _, encrypt := range data {
			fmt.Println(dico[DecryptPosition(slices.Index(dico, encrypt), keyCount)])
		}
		fmt.Print("Continue : ")
		fmt.Scan(&choice)
		if choice == "" {
			keyCount++
		}
	}
}
