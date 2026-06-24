package main

import "fmt"

type ConfigItem struct {
	Key string
	Value interface{}

	IsSet bool

}

/*
	%v - the default formatting
	%+v
	%#v
	%T
	%s
	%d
	%f (%.2f)
	%t
	%q
	%%  

*/

func (c ConfigItem) String() string{

	return fmt.Sprintf("Key: %s, Value: %s, IsSet: %t", c.Key, c.Value, c.IsSet)

}

func main (){

	appName := "EnvParse"
	version := 1.2
	port := 8080
	isEnable := true

	status := fmt.Sprintf("Application: %s (Version: %.1f) running on port %d. Enabled: %t", appName, version, port, isEnable)

	fmt.Println(status)


}