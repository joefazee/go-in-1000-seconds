package main

import (
	"errors"
	"fmt"
)

var ErrFull = errors.New("flight is full")

func book(free, want int) (int, error) {
	if want > free {
		return free, fmt.Errorf("want %d, have %d: %w", want, free, ErrFull)
	}
	return free - want, nil
}

func main() {
	free, err := book(3, 2)
	if err != nil {
		fmt.Println("sorry,", err)
		return
	}
	fmt.Println("seats left:", free)

	_, err = book(free, 2)
	if errors.Is(err, ErrFull) {
		fmt.Println("sorry,", err)
	}
}
