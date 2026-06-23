package main

import "fmt"

func modifyValue(val *int){
	if val == nil {
		fmt.Printf("val is nil")
		return
	}

	*val = *val * 10


	fmt.Printf("modifytvalue: %+v\n", *val)

}


func main(){

	age := 10

	agePrt := &age

	fmt.Printf("age: %d\n", &age)
	fmt.Printf("age: %d\n", agePrt)

	num := 10

	modifyValue(&num)
	fmt.Println(num)

	grade := 50
	gradePtr := &grade
	fmt.Printf("gradePtr: %+v\n", &gradePtr)

}