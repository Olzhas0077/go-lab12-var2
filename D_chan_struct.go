package main

import (
	"fmt"
	"io"
	"net/http"
)

type Result struct {
	URL  string
	Size int
	Err  error
}

func responseSize(url string, ch chan Result) {
	resp, err := http.Get(url)
	if err != nil {
		ch <- Result{URL: url, Size: 0, Err: err}
		return
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(resp.Body)
	if err != nil {
		ch <- Result{URL: url, Size: 0, Err: err}
		return
	}

	ch <- Result{URL: url, Size: len(body), Err: nil}
}

func main() {
	urls := []string{
		"https://example.com",
		"https://golang.org",
		"https://httpbin.org/get",
		"https://jsonplaceholder.typicode.com/posts",
	}

	ch := make(chan Result)

	for _, url := range urls {
		go responseSize(url, ch)
	}

	var maxResult Result

	for i := 0; i < len(urls); i++ {
		r := <-ch

		if r.Err != nil {
			fmt.Printf("%-40s ERROR: %v\n", r.URL, r.Err)
			continue
		}

		fmt.Printf("%-40s %8d bytes\n", r.URL, r.Size)

		if r.Size > maxResult.Size {
			maxResult = r
		}
	}

	fmt.Printf("\nMAX: %s (%d bytes)\n", maxResult.URL, maxResult.Size)
}