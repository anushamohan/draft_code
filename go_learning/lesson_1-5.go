package main

import "fmt"

func lesson1() {
	fmt.Println("Hello World!")
	var number float32 = 5.2
	fmt.Println(number)
	fmt.Println(int(number))

	type Gender int
	const (
		UNKNOW Gender = iota
		FEMALE
		MALE
	)
	fmt.Println(MALE)
	num := 20
	fmt.Println(num)
	decision := true
	fmt.Println(decision)

	var nameOne string = "mario"
	var nameTwo = "luigi"
	var nameThree string
	fmt.Print(nameOne, nameTwo, nameThree)
	fmt.Print("\n")

	// var a int8 25
	var b float32 = 196.25
	fmt.Printf("new number %f \n", b)
	fmt.Printf("new number %0.1f \n", b)

	var f_str = fmt.Sprintf("my age is %v and my name is %v \n", num, nameOne)
	fmt.Println("the saved string is", f_str)

	var ages = [3]int{20, 25, 30}
	names := [3]string{"yo", "ma", "lu"}

	fmt.Println(ages)
	fmt.Println(names)
	fmt.Println(len(names))

	var scores = []int{100, 20, 30}
	scores[2] = 40
	scores = append(scores, 35)

	fmt.Println(scores)

	rangeOne := names[1:3]
	fmt.Printf("The type of rangeOne is %T \n", rangeOne)
	rangeOne = append(rangeOne, "koo")
	fmt.Println(rangeOne)

}
