package main

import "fmt"

func Boarding(seats int) string {
	switch {
	case seats <= 0:
		return "full"
	case seats < 10:
		return "last call"
	default:
		return "open"
	}
}

func main() {
	fmt.Println(Boarding(186), Boarding(4), Boarding(0))
}
