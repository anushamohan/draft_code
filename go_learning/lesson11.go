package main

import "fmt"

var score = 99.5

func lesson_11() {
	sayHello("maria")
	showScore()
	fmt.Println(score)

	for _, v := range points {
		fmt.Println(v)
	}
}
