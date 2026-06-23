package main

import "fmt"

func main(){
	
	names := []string{"Alice", "Jonh", "Mark"}

	fmt.Printf("%+v\n", names)
 

	items := make([]int, 3, 5)

	fmt.Printf("Items: %+v\n, Len: %d, Cap: %d\n", items, len(items), cap(items))

	items = append(items, 1)
	items = append(items, 2)
	items = append(items, 3)
	items = append(items, 3)

	fmt.Printf("Items: %+v\n, Len: %d, Cap: %d\n", items, len(items), cap(items))

	fmt.Printf("%+v", items[3:7])


}