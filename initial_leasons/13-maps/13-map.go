package main

import "fmt"


func main(){

	studentsGrades := map[string]int{
		"Alice": 90,
		"James": 85,
		"Dan": 60,
	}

	fmt.Printf("%+v\n", studentsGrades)

	studentsGrades["Alice"] = 95

	fmt.Printf("%+v\n", studentsGrades)

	alice, ok := studentsGrades["Alice"]

	if ok {
		fmt.Printf("Alice: %+v\n", alice)
	}

	if value, ok := studentsGrades["Dan"]; ok{
		fmt.Printf("Dan: %+v\n", value)
	}

	delete(studentsGrades, "Alice")

	fmt.Printf("%+v\n", studentsGrades)

	configs := make(map[string]int)

	fmt.Printf("%+v %T\n", configs, configs)

	if configs == nil{
		fmt.Printf("Configs is nil.\n")
	}

}