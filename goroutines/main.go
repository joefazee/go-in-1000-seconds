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

	results := make(chan string)
	for _, code := range codes {
		go func() { results <- status(code) }()
	}
	for range codes {
		fmt.Println(<-results)
	}

	fmt.Println(time.Since(start).Round(100 * time.Millisecond))
}
