package main

import "fmt"





func main () {


	messages := make(chan string, 3)


	fmt.Println("Sending messages to buffered channel")

	messages <- "Hello from messages channel"
	messages <- "send message"
	messages <- "third message"

	fmt.Println(<-message)
	fmt.Println(<-message)
	fmt.Println(<-message)

	



}