package main

import (
	"fmt"
	"io"
	"log"
	"net/http"
)

func responseSize(url string, ch chan int) {
	resp, err := http.Get(url)
	if err != nil {
		log.Println(err)
		ch <- 0
		return
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		log.Println(err)
		ch <- 0
		return
	}

	ch <- len(body)
}

func main() {
	urls := []string{
		"https://example.com",
		"https://golang.org",
		"https://httpbin.org/get",
		"https://jsonplaceholder.typicode.com/posts",
	}

	ch := make(chan int)

	for _, url := range urls {
		go responseSize(url, ch)
	}

	max := 0

	for i := 0; i < len(urls); i++ {
		size := <-ch
		fmt.Printf("Size: %d bytes\n", size)

		if size > max {
			max = size
		}
	}

	fmt.Printf("\nMax size: %d bytes\n", max)
}