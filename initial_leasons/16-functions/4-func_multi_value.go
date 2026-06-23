package main

import (
	"errors"
	"fmt"
)

func divide(a, b int ) (int, error) { //do not have a for the quantity of returs

	if b == 0 {
		return 0, errors.New("divide by zero")
	}
	return a / b, nil
}


func main(){

	value, err := divide(10, 0)

	if err != nil {
		fmt.Println(err)
	}

	fmt.Println(divide(1, 0))

}
