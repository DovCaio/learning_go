package main

import (
	"fmt"
	"time"
)

func sayHello(message string, delay time.Duration) {
	time.Sleep(delay)
	fmt.Println("sayHello", message)

}

func main(){


	fmt.Println("Hello from main() goroutine")

	go sayHello("Hello world", time.Second)
	go sayHello("Hello world from 2 seconds", 2 * time.Second)
	go sayHello("Hello world from 3", 3 * time.Second)

	fmt.Println("Last message from main() goroutine")
	time.Sleep(2  * time.Second)
}