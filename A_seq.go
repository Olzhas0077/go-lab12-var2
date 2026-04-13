package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
)

func responseSize(url string) (int, error) {
	resp, err := http.Get(url)
	if err != nil {
		return 0, err
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		return 0, err
	}

	return len(body), nil
}

func main() {
	urls := []string{
		"https://example.com",
		"https://golang.org",
		"https://httpbin.org/get",
		"https://jsonplaceholder.typicode.com/posts",
	}

	total := 0

	for _, url := range urls {
		size, err := responseSize(url)
		if err != nil {
			log.Fatal(err)
		}
		fmt.Printf("%-40s %8d bytes\n", url, size)
		total += size
	}

	fmt.Printf("\nTotal: %d bytes\n", total)
}