package main

import "fmt"


func Sum[T int|float64|float32](numbers ...T) T {

	var total T


	for _, number := range numbers{
		
		total += number

	}

	return  total

}

func main(){


	fmt.Printf("%+v\n", Sum(1.1, 2.2, 3.1, 4.4))


}