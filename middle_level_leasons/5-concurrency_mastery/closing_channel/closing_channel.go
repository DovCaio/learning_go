package main

import "fmt"


func main(){

	jobs := make(chan int, 5)
	done := make(chan bool)

	go func(){
		
		for {

			j, ok := <- jobs //The ok is for verify if the channel is full, if is, then ok gonna be false

			if ok {

				fmt.Println("Got this message", j)

			}else {

				fmt.Println("Channel closed")
				done <- true
				return
			}

		}

	}()

	for i := 1; i <= 3 ; i++{

		jobs <- i

		fmt.Println("Sending", i)

	}

	close(jobs)

	<-done //work like Wait group, this do not let the main thread passing throught util someone fill the channel done



}