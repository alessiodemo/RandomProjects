package main

import (
	"GoModules/Greetings"
	"fmt"
)

func main() {
	message := greetings.Hello("John")
	fmt.Println(message)
}
