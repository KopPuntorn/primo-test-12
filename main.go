package main

import (
	"fmt"
)

func main() {
	
	collection1 := []int{20, 15, 10, 5, 1}
	collection2 := []int{2, 4, 6, 8, 22}
	collection3 := []int{0, 3, 7, 9, 11}

	fmt.Println("--- Merge Demonstration ---")
	fmt.Println("Collection 1 (Desc):", collection1)
	fmt.Println("Collection 2 (Asc): ", collection2)
	fmt.Println("Collection 3 (Asc): ", collection3)
	fmt.Println("----------------------------------")

	result := Merge(collection1, collection2, collection3)

	fmt.Println("Result:", result)
	fmt.Println("----------------------------------")
}
