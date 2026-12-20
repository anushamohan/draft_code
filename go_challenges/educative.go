package main

import "fmt"

var a = "G"

func k() {
	fmt.Println(a)
}

func m() {
	a := "O"
	fmt.Println(a)
}

func n() {
	a = "O"
	fmt.Println(a)
}

func educative() {
	n()
	k()
	m()

	str2 := "Japanese: 日本語"
	length := len(str2)

	for idx := 0; idx < length; idx++ {
		fmt.Println("Character on position %d is %c \n", idx, str2[idx])
	}

	for idx, c := range str2 {
		fmt.Println("Character on position %d is %c \n", idx, c)
	}
}
