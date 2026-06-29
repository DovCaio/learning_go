package main

import (
	"fmt"
	"unicode"
)


func main(){

	username := "test" //its better think in this as byte, and not as a caracateres, because of this 
	username2 := "愛藍" //The bytes are counted, it a coincidence (sort of), that "test" have each caracter of length of a one byte

	fmt.Println(len(username))
	fmt.Println(len(username2))

	fmt.Printf("%c\n", username[1])

	for _, value := range username2{

		fmt.Println(string(value), unicode.IsLetter(value))

	}

}