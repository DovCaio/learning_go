package main

import (
	"fmt"
	"time"
)

func main(){

	day := "Thursday"
	fmt.Println("Today is ", day)

	switch day{

	case "Sunday", "Saturday":
		fmt.Println("Weekend! Not Work")
	case "Monday", "TuesDay":
		fmt.Println("Work days. Lots of meetings")
	default:
		fmt.Println("Mid-week")

	}

	switch hour := time.Now().Hour();  {
	case hour < 12:
		fmt.Println("Good Mornign")
	case hour < 17:
		fmt.Println("Good afternon")
	default:
		fmt.Println("Good evening")

	}

	checkType := func(i interface{}){
		switch v := i.(type) {
		case int:
			fmt.Printf("Integer %d\n", v)
		case string:
			fmt.Printf("Integer %s\n", v)
		case bool:
			fmt.Printf("Integer %t\n", v)
		default :
			fmt.Printf("UNknown type %T\n", v)
		}
	}

	checkType(21)
	checkType("test")
	checkType(true)
	checkType(3.14)


}
