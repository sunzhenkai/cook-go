// Package oop
package oop

import "fmt"

type OopOverRideA struct{}

func (o *OopOverRideA) Echo(v string) {
	fmt.Printf("OopOverRideA.Echo %v\n", v)
}

type OopOverRideB struct {
	OopOverRideA
}

func (o *OopOverRideB) Echo(v string) {
	fmt.Printf("OopOverRideB.Echo %v\n", v)
}

func DoEcho() {
	v := OopOverRideB{}
	v.Echo("Hello")
	v.OopOverRideA.Echo("Hello")
} /* Output:
OopOverRideB.Echo Hello
OopOverRideA.Echo Hello
*/
