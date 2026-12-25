package main

import "fmt"

type Flight struct {
	Code  string
	From  string
	To    string
	Seats int
}

func (f Flight) Route() string {
	return f.From + " to " + f.To
}

func (f *Flight) Book(n int) {
	f.Seats -= n
}

func main() {
	f := Flight{Code: "GO127", From: "Lagos", To: "Frankfurt", Seats: 186}
	f.Book(2)
	fmt.Println(f.Route(), f.Seats)
}
