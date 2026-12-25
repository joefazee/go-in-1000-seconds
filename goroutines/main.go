package main

import (
	"fmt"
	"time"
)

func status(code string) string {
	time.Sleep(300 * time.Millisecond) // stands in for a slow network call
	return code + " on time"
}

func main() {
	start := time.Now()
	codes := []string{"GO127", "GO128", "GO129"}

	for _, code := range codes {
		fmt.Println(status(code))
	}

	fmt.Println(time.Since(start).Round(100 * time.Millisecond))
}
