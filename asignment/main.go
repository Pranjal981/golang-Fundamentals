package main

import "fmt"

func main() {

	for i := 1; i <= 10; i++ {
		for j := i; j <= 10; j++ {
			fmt.Print(" ")
		}
		for k := 1; k <= i; k++ {
			fmt.Print(" *")
		}
		fmt.Println()
	}

}
