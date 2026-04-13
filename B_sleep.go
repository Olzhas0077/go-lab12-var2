package main

import (
	"fmt"
	"io"
	"net/http"
	"time"
)

func responseSizePrint(url string) {
	resp, err := http.Get(url)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		fmt.Println("Error:", err)
		return
	}

	fmt.Printf("%-40s %8d bytes\n", url, len(body))
}

func main() {
	urls := []string{
		"https://example.com",
		"https://golang.org",
		"https://httpbin.org/get",
		"https://jsonplaceholder.typicode.com/posts",
	}

	for _, url := range urls {
		go responseSizePrint(url)
	}

	time.Sleep(1 * time.Second) // специально "плохой" способ
}