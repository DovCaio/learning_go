package main

import "fmt"

func migthPanic(shouldPanic bool) {

	if shouldPanic {

		panic("Something went wrong.")

	}

	fmt.Println("All go well")

}


func recoverable (){

	defer func(){

		if r := recover(); r != nil{
			fmt.Println("Recovered from panic", r)
		}

	}()

	migthPanic(true)

}


func main(){
	recoverable()
}