package main

import (
	"fmt"
)

type Celsius float32
type Fahrenheit float32

func toFahrenheit(t Celsius) Fahrenheit {
	return Fahrenheit((t * 9 / 5) + 32)
}

func temp() {
	var tempCelsius Celsius = 100

	tempFahr := toFahrenheit(tempCelsius)
	fmt.Printf("%f ˚C is equal to %f ˚F", tempCelsius, tempFahr)

}
