package main

import (
	"fmt"
	"sync"
	"time"
)

func sayHello(message string, delay time.Duration, wg *sync.WaitGroup) {
	defer wg.Done()

	time.Sleep(delay)
	fmt.Println("sayHello", message)
	
}

func main(){


	var wg sync.WaitGroup

	wg.Add(4)

	fmt.Println("Hello from main() goroutine")

	go sayHello("Hello world 1", time.Second, &wg)
	go sayHello("Hello world 2", time.Second, &wg)
	go sayHello("Hello world from 2 seconds", 2 * time.Second, &wg)
	go sayHello("Hello world from 3", 3 * time.Second, &wg)

	fmt.Println("Last message from main() goroutine")

	wg.Wait()
}