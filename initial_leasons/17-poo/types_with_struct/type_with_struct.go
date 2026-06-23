package main

import (
	"fmt"
	"time"
)

type Employee struct {

	ID int
	FirstName string
	LastName string
	Position string
	Salary int
	IsActive bool
	JoinedAt time.Time

}

func (e *Employee) FullName() string{
	return e.FirstName + " " + e.LastName

}

func (e *Employee) Deactivate() { //the type must be consistent, if one is a pointer, the another one have to be either

	e.IsActive = false

}


func NewEmployee(id int, firstName, lastName, position string, isActive bool) Employee{

	return Employee{
		
		ID: id,
		FirstName: firstName,
		LastName: lastName,
		Position: position,
		IsActive: isActive,
		JoinedAt: time.Now(),

	}
}


func main() {

	jane := Employee{
		ID: 1,
		FirstName: "Jane",
		LastName: "Doe",
		Position: "Night",
		Salary: 100,
		IsActive: true,
		JoinedAt: time.Now(),

	}


	fmt.Printf("%+v\n", jane)



	caio := NewEmployee(2, "Caio Jhonatan", "Alves Pereira", "Day", true)

	fmt.Printf("%+v\n", caio)


	fmt.Println(caio.FullName())

}