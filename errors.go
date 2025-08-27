package main

import (
	"errors"
	"fmt"
)

type userError struct {
	name string
}

// adding Error() means that the userError is now implementing the Error interface
func (e userError) Error() string {
	return fmt.Sprintf("%v has a problem with their account", e)
}

// func sendSMS(msg, userName string) error {
// 	if true {
// 		return userError{name: userName}
// 	}
// }

// Error package from go
var err error = errors.New("somthing went wrong")
