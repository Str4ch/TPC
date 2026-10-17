package main

import (
	"fmt"
	"time"
	"sync"
) 

func fibonacci(n int) int {
	if(n == 0){
		return 1;
	}
	return n + fibonacci(n - 1)
}

func main() {
	var goroutines_count = [...]int{1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 20, 30, 40, 50, 60, 70, 80, 90, 100};
	for _, N := range goroutines_count{
		fmt.Print("Gorutines count:", N)

		start := time.Now()
		var wg sync.WaitGroup

		for range N {
			wg.Go(func() {
				fibonacci(30)
			})
		}
		wg.Wait()

		fmt.Println(" execution time: ", time.Since(start))
	}
}
// Quels sont les temps obtenus avec 1, 2, 3, 4, 5,..., 20, 30, 40, 50..., 100 routines?
/*
Gorutines count:2 execution time:  2.291µs
Gorutines count:3 execution time:  2.25µs
Gorutines count:4 execution time:  2.041µs
Gorutines count:5 execution time:  2.875µs
Gorutines count:6 execution time:  4.084µs
Gorutines count:7 execution time:  10.833µs
Gorutines count:8 execution time:  2.75µs
Gorutines count:9 execution time:  1.917µs
Gorutines count:10 execution time:  1.667µs
Gorutines count:20 execution time:  7.875µs
Gorutines count:30 execution time:  9.541µs
Gorutines count:40 execution time:  26.708µs
Gorutines count:50 execution time:  40.75µs
Gorutines count:60 execution time:  35.083µs
Gorutines count:70 execution time:  27.625µs
Gorutines count:80 execution time:  16.084µs
Gorutines count:90 execution time:  14.708µs
Gorutines count:100 execution time:  35.042µs

Que peut-on en conclure? Le temps d'exécution ne dépend pas du nombre de goroutines.
*/