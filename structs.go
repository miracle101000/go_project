package main

import "fmt"

type user struct {
	name   string
	number int
}

type messageToSend struct {
	message   string
	sender    user
	recipient user
}

// /Anonymous structs
//
//	myCar := struct {
//		Make string
//		Model string
//	}{
//
//		Make: "tesla",
//		Model: "model 3"
//	}
//
// Nested structs....
type car struct {
	Make   string
	Model  string
	Height int
	Width  int
	Wheel  struct {
		Radius   int
		Material string
	}
}

// Embeded structs car struct inside truck struct
type truck struct {
	car
	bedSize int
}

// Use method on a struct
// ##############################################
type rect struct {
	width  int
	height int
}

func (r rect) area() int {
	return r.width * r.height
}

type authenticationInfo struct {
	username string
	password string
}

func (auth authenticationInfo) getBasicAuth() string {
	res := fmt.Sprintf("Authorization: Basic %v:%v", auth.username, auth.password)
	return res
}

func test(authInfo authenticationInfo) {
	fmt.Println(authInfo.getBasicAuth())
}

// ##############################################

///Initializing a structc
// lanesTruck := truck {
// 	bedSize: 10,
// 	car: car {
// 		make: "toyota",
// 		model: "camry",
// 	}
// }

// fmt.Println(lanesTruck.bedSize)

// func canSendMessage(mToSend messageToSend) bool {
// 	if mToSend.sender.name == "" {
// 		return false
// 	}
// 	if mToSend.recipient.name == "" {
// 		return false
// 	}
// 	if mToSend.sender.number == 0 {
// 		return false
// 	}
// 	if mToSend.recipient.number == 0 {
// 		return false
// 	}
// 	return true
// }

// func test(m messageToSend) {
// 	fmt.Printf("Sending message '%s' to: %v\n", m.message, m.sender.number)
// 	fmt.Println("=============================================")
// }
