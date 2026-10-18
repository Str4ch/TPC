package main

import (
	"fmt"
	"time"
	"sync"
	"sync/atomic"
) 

var var_partagee int = 0;
var mut sync.Mutex;
var var_partagee_atomic atomic.Int32 = atomic.Int32{};


func incrementer(){
	var_partagee ++;
}

func incrementer_avec_mutex(){
	mut.Lock()
	var_partagee++
	mut.Unlock()
}

func incrementer_atomic(){
	var_partagee_atomic.Add(1)
}

func main() {
	start := time.Now()

	var wg sync.WaitGroup

	for range 1000 {
		wg.Go(func() {
			incrementer()
		})
	}
	wg.Wait()

	fmt.Println("Resultat(no sync): ", var_partagee)
	fmt.Println("temps d'execution: ", time.Since(start))
	var_partagee = 0
	for range 1000 {
		wg.Go(func() {
			incrementer_avec_mutex()
		})
	}
	wg.Wait()

	fmt.Println("Resultat(mutex): ", var_partagee)
	fmt.Println("temps d'execution: ", time.Since(start))

	for range 1000 {
		wg.Go(func() {
			incrementer_atomic()
		})
	}
	wg.Wait()
	var var_partagee_atomic_copy = var_partagee_atomic.Load()
	fmt.Println("Resultat(atomic): ", var_partagee_atomic_copy)
	fmt.Println("temps d'execution: ", time.Since(start))
}

/*
1) Afficher le résultat après la terminaison de toutes les go routines. Exécuter le code et observer le résultat sur différentes exécutions. Mesurer le temps d’exécution
Execution 1:
 Resultat:  970
 temps d'execution:  369.779µs
Execution 2:
 Resultat:  961
 temps d'execution:  447.434µs

2) Lancer l’analyseur de race condition avec l’option -race pour retrouver où le problème se situe.
go run -race main.go
==================
WARNING: DATA RACE
Read at 0x00000060f118 by goroutine 8:
  main.incrementer()
      ~/tpc/TP2/GO/main.go:12 +0x24
  main.main.func1()
      ~/tpc/TP2/GO/main.go:22 +0x18

Previous write at 0x00000060f118 by goroutine 10:
  main.incrementer()
      ~/tpc/TP2/GO/main.go:12 +0x3c
  main.main.func1()
      ~/tpc/TP2/GO/main.go:22 +0x18

Goroutine 8 (running) created at:
  sync.(*WaitGroup).Go()
      ~/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.27.0.linux-amd64/src/sync/waitgroup.go:238 +0x72

Goroutine 10 (finished) created at:
  sync.(*WaitGroup).Go()
      ~/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.27.0.linux-amd64/src/sync/waitgroup.go:238 +0x72
==================
==================
WARNING: DATA RACE
Write at 0x00000060f118 by goroutine 14:
  main.incrementer()
      ~/tpc/TP2/GO/main.go:12 +0x3c
  main.main.func1()
      ~/tpc/TP2/GO/main.go:22 +0x18

Previous write at 0x00000060f118 by goroutine 11:
  main.incrementer()
      ~/tpc/TP2/GO/main.go:12 +0x3c
  main.main.func1()
      ~/tpc/TP2/GO/main.go:22 +0x18

Goroutine 14 (running) created at:
  sync.(*WaitGroup).Go()
      ~/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.27.0.linux-amd64/src/sync/waitgroup.go:238 +0x72

Goroutine 11 (finished) created at:
  sync.(*WaitGroup).Go()
      ~/go/pkg/mod/golang.org/toolchain@v0.0.1-go1.27.0.linux-amd64/src/sync/waitgroup.go:238 +0x72
==================
Resultat:  888
temps d'execution:  3.46248ms
Found 2 data race(s)
exit status 66

3) Comparer les temps avec un entier atomique et avec un mutex

Resultat(no sync):  954
temps d'execution:  406.397µs

Resultat(mutex):  1000
temps d'execution:  599.667µs

Resultat(atomic):  1000
temps d'execution:  851.386µs

*/