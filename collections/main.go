package main

import "fmt"

func main() {
	cities := []string{"Lagos", "Accra"}
	cities = append(cities, "New York")

	for i, city := range cities {
		fmt.Println(i, city)
	}

	seats := map[string]int{"GO127": 186, "GO128": 0}
	left, ok := seats["GO999"]
	fmt.Println(left, ok)
}
