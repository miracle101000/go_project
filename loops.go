package main

import "fmt"

func someMethod() {
	//Any part of the for-loop can be omitted
	for i := 0; i < 13; i++ {
		age := i * 2
		fmt.Println("I am %v years old", age)
	}

}

// Any part of the for-loop can be omitted
func maxMessage(thresh float64) int {
	totalCost := .0
	for i := 0; ; i++ {
		totalCost += 1.0 + (.01 * float64(i))
		if totalCost > thresh {
			return i
		}
	}
}

func sampleWhileLoop() {
	isFetching := 1
	for isFetching < 8 {
		isFetching++
	}
}

//Modulus
// 7 % 3
// Logical Operators
// true && false (AND)
// true || false (OR)

// Continue (skip current round in the for loop)
func someMethodTwo() {
	for i := 0; i < 10; i++ {
		if i%2 == 0 {
			continue //(skip current round in the for loop)
		}
	}
}

// Break (opt out of the for loop)
func someMethodThird() {
	for i := 0; i < 10; i++ {
		if i%2 == 0 {
			break //(opt out of the for loop)
		}
	}
}
