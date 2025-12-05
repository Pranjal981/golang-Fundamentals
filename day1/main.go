package main

import "fmt"

func main() {
	var name string
	
	fmt.Println("Enter your name: ")
	fmt.Scanln(&name)

	fmt.Println("Name: ", name)

	agge := age()
	fmt.Println("Age: ", agge)
}
