package main

import (
	"fmt"
	"os"
	"regexp"
)


func main(){

	text1 := "Hello World! Welcome to Go"

	regGo, err := regexp.Compile(`Go`)
	if err != nil {

		fmt.Println(err)
		os.Exit(1)

	}

	fmt.Printf("Text: %s, mathches 'GO': %t\n", text1, regGo.MatchString(text1))

	text2 := "Products code: P123, X321, P789"

	rProductP := regexp.MustCompile(`P\d+`)
	firstProduct := rProductP.FindString(text2)
	fmt.Println(firstProduct)

	allPProducts := rProductP.FindAllString(text2, -1)
	fmt.Printf("%+v\n", allPProducts)

}