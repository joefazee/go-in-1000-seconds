package main

import "fmt"

func Filter[T any](items []T, keep func(T) bool) []T {
	var kept []T
	for _, item := range items {
		if keep(item) {
			kept = append(kept, item)
		}
	}
	return kept
}

func main() {
	seats := Filter([]int{186, 4, 0}, func(n int) bool { return n > 0 })
	codes := Filter([]string{"FRA", "", "LOS"}, func(s string) bool { return s != "" })
	fmt.Println(seats, codes)
}
