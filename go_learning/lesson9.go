package main

import (
	"fmt"
	"math"
)

func sayGreeting(n string) {
	fmt.Printf("Good morning %v \n", n)
}

func sayBye(n string) {
	fmt.Printf("Bye %v \n", n)
}

func cyclenames(n []string, f func(string)) {
	for _, v := range n {
		f(v)
	}
}

func circleArea(r float64) float64 {
	return math.Pi * r * r
}

func lesson9() {
	sayGreeting("mario")
	sayBye("anu")
	cyclenames([]string{"anu", "parth", "bimal"}, sayGreeting)

	a1 := circleArea(2.5)
	fmt.Printf("circle area is %0.3f", a1)
}
