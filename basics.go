package main

import (
	"errors"
	"fmt"
)

// functions
func getLength(value int) int {
	return value
}

func sub(x int, y int) int {
	return x - y
}

// Similar variables
func add(x, y int, name string) string {
	age := x + y
	res := fmt.Sprintf("My name is %v and i am %d years old", name, age)
	return res
}

// Functions with multiple return values
func getPoint() (x int, y int) {
	return 3, 4
}

func getCoords() (x, y int) {
	return
	//Same as:
	// return x, y
}

// function that can return an error
func divide(dividend, divisor int) (int, error) {
	if divisor == 0 {
		return 0, errors.New("Can't divide by zero")
	}
	return dividend / divisor, nil //nil means no error
}

func main() {
	//String array
	messagesFromDoris := []string{
		"You doing anything later??",
		"Did you get my last message?",
		"Don't leave me hanging...",
		"Please respond I'm lonely!",
	}
	numMessages := float64(len((messagesFromDoris)))
	costPerMessage := .02

	totalCost := costPerMessage * numMessages

	fmt.Printf("Doris spent %.2f on text messages today\n", totalCost)

	var username string = "wagslane"
	var password string = "20947382822"

	fmt.Println("Authorization: Basic", username+":"+password)

	var smsSendingLimit int
	var costPerSMS float64
	var hasPermission bool

	fmt.Printf(
		"%v %f %v %q\n",
		smsSendingLimit, // %v — default format
		costPerSMS,      // %f — floating-point number
		hasPermission,   // %v — default format
		username,        // %q — quoted string
	)

	empty := ""
	numCars := 10
	temperature := 0.0
	var isFunny = true

	fmt.Println(empty)
	fmt.Println(numCars)
	fmt.Println(temperature)
	fmt.Println(isFunny)
	//If working formatting directly
	fmt.Printf("%T\n", temperature)
	fmt.Printf("The data type of isFunny is %T\n", isFunny)

	//Multiple declaration on the same line
	averageOpenRate, displayMessage := 80000, "Hello World"
	fmt.Println(averageOpenRate, displayMessage)

	//Converting int to float
	temperatureInt := 88
	temperatureFloat := float64(temperatureInt)
	fmt.Printf("%T\n", temperatureFloat)

	//Creating constant: Must be known in compile time...
	const premiumPlanName = "Premium Plan"
	const secondsInMinute = 60
	const minutesInHour = 60

	fmt.Println(secondsInMinute * minutesInHour)
	//(interpolation)
	fmt.Printf("I am %f years old", 10.523)
	//-2 Decimal places
	fmt.Printf("I am %.2f years old", 10.523)
	//Print integer value
	fmt.Printf("I am %d years old", 89)

	const name = " Saul Goodman"
	const openRate = 30.5

	///Concatenate or Interpolate and assign as a value
	msg := fmt.Sprintf("\nHi %s, your open rate is %.1f percent", name, openRate)

	fmt.Println(msg)

	///if  statements...
	messgeLen := 10
	maxMessageLen := 20
	fmt.Println("Trying to send a message of length:", messgeLen)

	if messgeLen > maxMessageLen {
		fmt.Println("message sent")
	} else if messgeLen == maxMessageLen {
		fmt.Println("Message pending")
	} else {
		fmt.Println("Message not sent")
	}

	///Alternate way of writing if statements....
	if length := getLength(7); length < 1 {
		fmt.Println("Email is invalid")
	}

	length := sub(900, -1000)
	fmt.Printf("The result is %d\n", length)

	res := add(9, 8, "Lol!!!")
	println(res)

	x, _ := getPoint()
	fmt.Printf("%d\n", x)

	y, _ := getCoords()
	fmt.Printf("%d\n", y)

	i, exception := divide(10, 0)
	fmt.Println(i)
	fmt.Printf("Results %T", exception)

	r := rect{
		width:  5,
		height: 10,
	}

	fmt.Println(r.area())
	test(authenticationInfo{username: "Miracle", password: "Godisgood/1"})
}
