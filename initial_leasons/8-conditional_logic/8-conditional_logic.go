package main

import "fmt"

func main(){

	tmp := 31

	if tmp > 30 {
		fmt.Println("greater than 30")
	}else {
		fmt.Println("less than 30")
	}

	score := 85

	if score >= 90 {
		fmt.Println("Grade: A")
	}else if score >= 80 {
		fmt.Println("Grade: B")
	}else if score >= 70{
		fmt.Println("Grade: C")
	}else if score >= 60 {
		fmt.Println("Grade: D")
	}else {
		fmt.Println("Failed")
	}

	userAcess := map[string]bool{
		"Jane" : true,
		"john": false,

	}

	if hasAccess, ok := userAcess["john"]; ok && hasAccess{
		fmt.Println("Jave can access the system.")
	} else {
		fmt.Println("access not granted")
	}

}