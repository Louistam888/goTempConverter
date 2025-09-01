package main

import (
	"fmt"
	"strings"
)

func main() {
	var temp float64
	var fromUnit, toUnit string

	fmt.Print("Enter Temperature: ")
	fmt.Scanln(&temp)

	fmt.Print("Enter current unit (C, F or K): ")
	fmt.Scanln(&fromUnit)
	fromUnit = strings.ToUpper(fromUnit)

	fmt.Print("Enter unit to convert to (C, F or K): ")
	fmt.Scanln(&toUnit)
	toUnit = strings.ToUpper(toUnit) // fixed here

	convertedTemp := 0.0

	switch fromUnit {
	case "C":
		if toUnit == "F" {
			convertedTemp = temp*9/5 + 32 // C to F
		} else if toUnit == "K" {
			convertedTemp = temp + 273.15 // C to K
		}
	case "F":
		if toUnit == "C" {
			convertedTemp = (temp - 32) * 5 / 9 // F to C
		} else if toUnit == "K" {
			convertedTemp = (temp-32)*5/9 + 273.15 // F to K
		}
	case "K":
		if toUnit == "C" {
			convertedTemp = temp - 273.15 // K to C
		} else if toUnit == "F" {
			convertedTemp = (temp-273.15)*9/5 + 32 // K to F
		}
	}

	fmt.Printf("Converted temperature: %.2f %s\n", convertedTemp, toUnit)
}
