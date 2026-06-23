package main

import "fmt"

func simpleDefer(){

	fmt.Println("Function simpleDefer:  Start")

	defer fmt.Println("Function simpleDefer: End")

	fmt.Println("Function simpeDefer:  Middle")

}

func lifoSimpleDefer(){
	fmt.Println("Function simpleDefer:  Start")

	defer fmt.Println("Second to be executed")
	defer fmt.Println("First to be executed")


	fmt.Println("Function simpleDefer:  Middle")

}


func main () {

	//simpleDefer()

	lifoSimpleDefer()


}