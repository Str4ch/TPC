
package main

import (
	"fmt"
	"math/rand"
	"time"
	"sync"
) 

func main() {
	var p float32 = 0.1
	for range 8 {
		b1 := Banque{}
		b1.AddCompteVide()
		b1.AddCompteVide()

		var wg sync.WaitGroup
		fmt.Println("P =",p)
		start := time.Now()
		for range 100 {
			wg.Go(func() {
				var rnd float32
				for range 100 {
					rnd = rand.Float32()
					if (rnd < p) {
						somme := rand.Int31n(10) + 1
						b1.Virement(0, 1, somme)
					} else {
						b1.Solde(0)
					}
				}
				
			})
		}
		wg.Wait()
		fmt.Println("temps d'execution: ", time.Since(start))
		p += 0.1
	}
	//Problème : virements simultanés
	/*wg.Go(func() {
			for range 1000 {
				b1.Virement(0, 1, 10)
			}
			
	})

	wg.Go(func() {
		for range 1001 {
			b1.Virement(1, 0, 10)
		}
	})

	wg.Wait()
	b1.PrintComptes()*/
}

/*


exécuter le programme. Que constatez-vous sur le solde final de la banque ?
0 100
1 100
Somme de soldes:  200
0 -547974
1 548421
Somme de soldes:  447



exécuter le code Go avec l’option go run -race main.go pour déterminer d’où vient le problème
0 100
1 100
Somme de soldes:  200
==================
WARNING: DATA RACE
Read at 0x00c00011c034 by goroutine 11:
  main.(*Compte).Retrait()
      tpc/TP3/GO/Compte.go:13 +0x14a
  main.(*Banque).Virement()
      tpc/TP3/GO/Banque.go:33 +0x120
  main.main.func1()
      tpc/TP3/GO/main.go:80 +0xda

Previous write at 0x00c00011c034 by goroutine 10:
  main.(*Compte).Retrait()
      tpc/TP3/GO/Compte.go:13 +0x164
  main.(*Banque).Virement()
      tpc/TP3/GO/Banque.go:33 +0x120
  main.main.func1()
      tpc/TP3/GO/main.go:80 +0xda

Goroutine 11 (running) created at:
  sync.(*WaitGroup).Go()
      go/pkg/mod/golang.org/toolchain@v0.0.1-go1.27.0.linux-amd64/src/sync/waitgroup.go:238 +0x72

Goroutine 10 (running) created at:
  sync.(*WaitGroup).Go()
      go/pkg/mod/golang.org/toolchain@v0.0.1-go1.27.0.linux-amd64/src/sync/waitgroup.go:238 +0x72
==================
==================
WARNING: DATA RACE
Write at 0x00c00011c034 by goroutine 11:
  main.(*Compte).Retrait()
      tpc/TP3/GO/Compte.go:13 +0x164
  main.(*Banque).Virement()
      tpc/TP3/GO/Banque.go:33 +0x120
  main.main.func1()
      tpc/TP3/GO/main.go:80 +0xda

Previous write at 0x00c00011c034 by goroutine 12:
  main.(*Compte).Retrait()
      tpc/TP3/GO/Compte.go:13 +0x164
  main.(*Banque).Virement()
      tpc/TP3/GO/Banque.go:33 +0x120
  main.main.func1()
      tpc/TP3/GO/main.go:80 +0xda

Goroutine 11 (running) created at:
  sync.(*WaitGroup).Go()
      go/pkg/mod/golang.org/toolchain@v0.0.1-go1.27.0.linux-amd64/src/sync/waitgroup.go:238 +0x72

Goroutine 12 (running) created at:
  sync.(*WaitGroup).Go()
      go/pkg/mod/golang.org/toolchain@v0.0.1-go1.27.0.linux-amd64/src/sync/waitgroup.go:238 +0x72
==================
==================
WARNING: DATA RACE
Read at 0x00c00011c03c by goroutine 9:
  main.(*Compte).Depot()
      tpc/TP3/GO/Compte.go:17 +0x1ad
  main.(*Banque).Virement()
      tpc/TP3/GO/Banque.go:34 +0x179
  main.main.func1()
      tpc/TP3/GO/main.go:80 +0xda

Previous write at 0x00c00011c03c by goroutine 11:
  main.(*Compte).Depot()
      tpc/TP3/GO/Compte.go:17 +0x1c4
  main.(*Banque).Virement()
      tpc/TP3/GO/Banque.go:34 +0x179
  main.main.func1()
      tpc/TP3/GO/main.go:80 +0xda

Goroutine 9 (running) created at:
  sync.(*WaitGroup).Go()
      go/pkg/mod/golang.org/toolchain@v0.0.1-go1.27.0.linux-amd64/src/sync/waitgroup.go:238 +0x72

Goroutine 11 (running) created at:
  sync.(*WaitGroup).Go()
      go/pkg/mod/golang.org/toolchain@v0.0.1-go1.27.0.linux-amd64/src/sync/waitgroup.go:238 +0x72
==================
==================
WARNING: DATA RACE
Write at 0x00c00011c03c by goroutine 9:
  main.(*Compte).Depot()
      tpc/TP3/GO/Compte.go:17 +0x1c4
  main.(*Banque).Virement()
      tpc/TP3/GO/Banque.go:34 +0x179
  main.main.func1()
      tpc/TP3/GO/main.go:80 +0xda

Previous write at 0x00c00011c03c by goroutine 18:
  main.(*Compte).Depot()
      tpc/TP3/GO/Compte.go:17 +0x1c4
  main.(*Banque).Virement()
      tpc/TP3/GO/Banque.go:34 +0x179
  main.main.func1()
      tpc/TP3/GO/main.go:80 +0xda

Goroutine 9 (running) created at:
  sync.(*WaitGroup).Go()
      go/pkg/mod/golang.org/toolchain@v0.0.1-go1.27.0.linux-amd64/src/sync/waitgroup.go:238 +0x72

Goroutine 18 (running) created at:
  sync.(*WaitGroup).Go()
      go/pkg/mod/golang.org/toolchain@v0.0.1-go1.27.0.linux-amd64/src/sync/waitgroup.go:238 +0x72
==================
0 -444592
1 238469
Somme de soldes:  -206123
Found 4 data race(s)
exit status 66




lancer simultanément deux goroutines distinctes qui répètent plusieurs fois (100). que se passe-t-il ?
fatal error: all goroutines are asleep - deadlock!
pourquoi? :
1) Gorutine 1 verrouille mutex de compte 0
2) Gorutine 2 verrouille mutex de compte 1
3) Gorutine 1 attends pour verrouiller mutex de compte 1
4) Gorutine 2 attends pour verrouiller mutex de compte 0
5) Aucune gorutine ne peux progresser, chacun attends pour verroullier autre mutex qui est verroullie dans un autre goroutine
6) Deadlock

probleme (verrouillage non ordre): 

b.comptes[source].Mut.Lock();
defer b.comptes[source].Mut.Unlock();

b.comptes[destination].Mut.Lock();
defer b.comptes[destination].Mut.Unlock();

b.comptes[source].Retrait(somme);
b.comptes[destination].Depot(somme);

Solution (verrouillage par ordrement):
if(source > destination){
	b.comptes[source].Mut.Lock();
	defer b.comptes[source].Mut.Unlock();

	b.comptes[destination].Mut.Lock();
	defer b.comptes[destination].Mut.Unlock();
}else {
	b.comptes[destination].Mut.Lock();
	defer b.comptes[destination].Mut.Unlock();

	b.comptes[source].Mut.Lock();
	defer b.comptes[source].Mut.Unlock();
}
b.comptes[source].Retrait(somme);
b.comptes[destination].Depot(somme);

*/

/*Comparer les performances entre mutex ordinaire simple et mutex de lecture/écriture. Pourquoi la solution
avec un mutex de lecture/écriture est-elle plus efficace ?

Mutex ordinaire:
P = 0.1
temps d'execution:  385.126µs
P = 0.2
temps d'execution:  348.859µs
P = 0.3
temps d'execution:  337.628µs
P = 0.4
temps d'execution:  440.63µs
P = 0.5
temps d'execution:  535.787µs
P = 0.6
temps d'execution:  542.418µs
P = 0.7
temps d'execution:  781.404µs
P = 0.8
temps d'execution:  687.708µs

mutex de lecture/écriture:
P = 0.1
temps d'execution:  377.863µs
P = 0.2
temps d'execution:  347.616µs
P = 0.3
temps d'execution:  373.164µs
P = 0.4
temps d'execution:  408.861µs
P = 0.5
temps d'execution:  463.152µs
P = 0.6
temps d'execution:  473.902µs
P = 0.70000005
temps d'execution:  522.672µs
P = 0.8000001
temps d'execution:  626.445µs

Pourquoi la solution avec un mutex de lecture/écriture est-elle plus efficace?
Parce que RWMutex permet d'executer plusieur operation concurrante de lecture en meme temps
*/