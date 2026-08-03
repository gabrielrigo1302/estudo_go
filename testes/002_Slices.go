package main

import (
	"fmt"
)

func testes_slice() {
	array := [10]int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10}
	var slice []int = array[1:4]

	fmt.Println("Array = ", array)
	fmt.Println("Slice = ", slice)
}
