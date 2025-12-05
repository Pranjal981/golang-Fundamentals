package main

import "fmt"

func age() int {
	var agee int

	fmt.Println("Enter your age: ")
	fmt.Scanln(&agee)

	return agee
}
