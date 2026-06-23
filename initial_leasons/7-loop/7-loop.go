package main

import "fmt"

func main(){

	// for, do not have another loop keyword like while, and not even do while

	for i := 1; i <= 10; i++{
		fmt.Println(i)
	}

	// while-style

	k := 3
	for k > 0 {
		fmt.Println(k)
		k--
	}

	fmt.Println("---------- infinit loop ------------")


	counter := 0

	for {

		fmt.Println("Counter: ", counter)
		counter++
		if (counter >= 5) {
			break
		}

	}

	fmt.Println("-------------- skipping -----------")

	for i := 1; i <= 10; i++{

		if i%2 == 0 {
			continue
		}

		fmt.Println(i)

	}

	fmt.Println("-------------- array -----------")

	items := [3]string {"Go", "Python", "Java"}

	for index, value := range items{ //If we do not need some of this variables we use _ in his place
		fmt.Println(index, value)
		fmt.Println(items[index])
	}
	

}
