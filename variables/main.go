package main

import "fmt"

const airline = "Gopher Air"

func main() {
	var from string = "Lagos"
	var to = "Frankfurt"
	seats := 186

	var gate int
	var boarding bool

	seats = seats - 1
	fmt.Println(airline, from, to, seats)
	fmt.Println(gate, boarding)
}
