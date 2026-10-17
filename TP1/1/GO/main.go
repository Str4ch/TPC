package main

import (
	"fmt"
	"time"
	"sync"
) 

func test() {
	time.Sleep(2000 * time.Millisecond)
}

func main() {
	var goroutines_count = [...]int{100, 1000, 10000, 100000};
	for _, N := range goroutines_count{
		fmt.Print("Gorutines count:", N)

		start := time.Now()
		var wg sync.WaitGroup

		for range N {
			wg.Go(func() {
				test()
			})
		}
		wg.Wait()

		fmt.Println(" execution time: ", time.Since(start))
	}
}
// Pourquoi le temps reste-t-il proche de 2 secondes malgré le nombre massif de goroutines?
// Parce que goroutines sont gerés par Go runtime et goroutines sont multiplexées sur plusieurs threads OS.
// Si un goroutine doit bloquer, les autres peuvent continuer leur execution (https://go.dev/doc/effective_go#goroutines)