package main

import "fmt"

var i int

func loops() {

	for i := 1; i <= 5; i++ {
		fmt.Printf("Hello World! %v \n", i)
	}

}
