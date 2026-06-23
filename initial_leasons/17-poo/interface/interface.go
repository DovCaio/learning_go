package main

import "fmt"

type Person interface {

	GetName() string
}

type Employee struct {

	ID int
	Name string

}

func (b Employee ) GetName() string{
	return b.Name
}

type BusinessPerson struct {

	ID int
	Name string

}

func (b BusinessPerson ) GetName() string{
	return b.Name
}


func displayName(p Person) {

	fmt.Println(p.GetName())

}

func main(){

	joe := Employee{
		ID: 1,
		Name: "Joe",

	}

	jane := BusinessPerson{
		ID:1,
		Name : "Jane",
	}

	displayName(joe)
	displayName(jane)


}