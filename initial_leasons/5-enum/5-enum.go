package main

import "fmt"

const (
	Sunday=0 
	Monday=1
	Tuesday=2
	Wednesday=4
	Thursday
	Friday=5
	Saturday=6
)

type LogLevel int

const (
	LogError=0
	LogWarn=1
	LogInfo=2
	LogDebug=3
	LogFatal=4
)

func main(){

	fmt.Println(Sunday)
	fmt.Println(Monday)
	fmt.Println(Tuesday)
	fmt.Println(Wednesday)
	fmt.Println(Friday)
	fmt.Println(Thursday)
	fmt.Println(Saturday)

}