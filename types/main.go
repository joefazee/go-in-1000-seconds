package main

import (
	"fmt"
	"unicode/utf8"
)

func main() {
	var sold uint8 = 255
	sold++
	fmt.Println("sold:", sold)

	bags := 3
	weight := 22.5
	total := weight * float64(bags)
	fmt.Printf("%v kg is a %T\n", total, total)

	city := "Zürich"
	fmt.Println(len(city), utf8.RuneCountInString(city))
}
