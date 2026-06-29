package main

import (
	"context"
	"fmt"
	"time"
)


func ping(ctx context.Context, ch chan string){

	for{

		select {

		case <-ctx.Done():
			return
		case ch <- fmt.Sprint("ping: %v", time.Now()):
			time.Sleep(1 * time.Second)



		}

	}

}

func pong(ctx context.Context, ch chan string){

	for{

		select {

		case <-ctx.Done():
			return
		case ch <- fmt.Sprint("pong: %v", time.Now()):
			time.Sleep(1 * time.Second)



		}

	}

}

func main (){


	ctx, cancel := context.WithCancel(context.Background())
	defer cancel()

	pinger := make(chan string)

	done := make(chan struct{})

	go ping(ctx, pinger)
	go pong(ctx, pinger)


	go func (){
		timeout := time.After(5 * time.Second)	
		for {
			select{
			case <- timeout:
				fmt.Println("operations completed")
				close(pinger)
				done <- struct{}{}
				return

			case msg := <- pinger:
				fmt.Println(msg)
			}
		}
	}()
		
	<-done

	fmt.Println("done")

}