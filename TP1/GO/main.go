package main

import (
	"fmt"
	"net/http"
	"sync"
) 

func test(i int ) {
	req, err := http.Get("http://localhost:8080")

	if err != nil {
		return
	} 
	defer req.Body.Close()
	fmt.Println(req.Status)
	fmt.Println(i)
}

func main() {
	var wg sync.WaitGroup
	for i := 0; i < 10000; i++ {
		wg.Go(func() {
            test(i)
        })
	}
	wg.Wait()
}