package main

import "fmt"

func updateNames(n *string) {
	*n = "wedge"
}

func lesson_14() {
	name := "tifa"

	fmt.Println("memory addess of name is: ", &name)

	m := &name
	fmt.Println("memory address:", m)
	fmt.Println("value at memory address:", *m)

	updateNames(m)
	fmt.Println(name)

}
