package main

import (
	"errors"
	"fmt"
	"time"
)

var ErrDivisionByZero = error.New("divide by zero")
var ErrAToLarge = errors.New("a is to large")


type OpError struct {
	Op string
	Code int
	Message string
	Time time.Time

}

func (op OpError) Error() string{
	return op.Message
}



func newOpError(op string, code int, message string, t time.Time) *OpError{
	return &OpError{
		Op: op,
		Code: code,
		Message: message,
		Time: t,
	}
}


func DoSomething() error{
	return newOpError("daedaed", 1, "aeddaedea", time.now())
}

func divide(a, b int ) (int, error) { //do not have a for the quantity of returs

	if b == 0 {
		return 0, ErrDivisionByZero
	}

	if a > 1000 {
		return 0, ErrAToLarge
	}

	return a / b, nil
}


func main(){

	value, err := divide(1001, 1)

	if err != nil {

		if errors.Is(err, ErrDivisionByZero){
			fmt.Println("division by zero")
		}

		if errors.Is(err, ErrAToLarge){
			fmt.Println("a it too large")
		}

	}

}
