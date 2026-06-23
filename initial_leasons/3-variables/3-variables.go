package main

import "fmt"

func main(){

	var greeting string //zero-value is an empty string, means that if not gived a valuie this conna be ""
	greeting = "Hello, World"
	
	fmt.Println(greeting)

	var count int
	count = 10

	fmt.Println(count)

	var isRunning bool

	isRunning = true

	fmt.Println(isRunning)

	var firstName, lastName string

	firstName = "Caio Jhonatan"
	lastName = "Alves Pereira"

	fmt.Println(firstName, lastName)

	email := "test@test.com" //declare and give a value, they predict the type

	fmt.Println(email)

	age := 24

	fmt.Println(age)

	//var year int = 2025 work either
	var year  = 2025


	fmt.Println(year)

}
