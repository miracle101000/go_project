package main

import (
	"errors"
	"fmt"
)

const (
	retry1 = "click here to sign up"
	retry2 = "pretty please click here"
	retry3 = "we beg you to sign up"
)

// Declaring an array not as flexible as flutter
var myIntegers [3]int

// or
func someMethodFour() {
	primes := [6]int{2, 3, 5, 7, 11, 13}
	mySlice := primes[1:4]
	fmt.Print(mySlice)
}

const (
	planFree = "free"
	planPro  = "pro"
)

func getMessageWithRetriesForPlan(plan string) ([]string, error) {
	allMessages := getMessageWithRetries()
	if plan == planPro {
		return allMessages[:], nil
	}
	if plan == planFree {
		return allMessages[0:2], nil
	}
	return nil, errors.New("unspported plan")
}

func getMessageWithRetries() [3]string {
	return [3]string{
		"string1",
		"string2",
		"string3",
	}
}

///Slices
// arrayname[lowIndex:highIndex]
// arrayname[lowIndex:]
// arrayname[:highIndex]
// arrayname[:]
