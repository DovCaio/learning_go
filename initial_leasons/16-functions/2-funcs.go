package functions

import (
	"fmt"
)

func factorial(n int) int {

	if n <= 1 {
		return 1
	}

	return  n * factorial(n-1)

}

func intSeq() func() int {

	i := 0

	return func() int{
		i++
		return i
	}

}

func main(){

	fmt.Printf("%d\n", factorial(5))

	nextInt := intSeq()


	fmt.Printf("%d\n", nextInt())
	fmt.Printf("%d\n", nextInt())
	fmt.Printf("%d\n", nextInt())
	fmt.Printf("%d\n", nextInt())
	fmt.Printf("%d\n", nextInt())

	logger  := func (msg string){
		fmt.Println(msg)
	}

	logger("ola")

}