package main

import (
	"fmt"
	"time"
	"sync"
	"context"
	"golang.org/x/sync/semaphore"
)

const N = 5

// Common
func manger () {
	time.Sleep(30 * time.Millisecond)
}

func mediter () {
	time.Sleep(50 * time.Millisecond)
}

// Attente passive
type Baguettes2 struct {
	baguettes2 [N]bool 
	mut sync.Mutex
}

func demandeBaguette(b *Baguettes2, idx int) bool{
	if(b.baguettes2[idx] && b.baguettes2[(idx + 1) % N]){
		b.baguettes2[idx] = false
		b.baguettes2[(idx + 1) % N] = false
		return true
	} else {
		return false
	}
}

func libereBaguettes (b *Baguettes2, idx int, cond *sync.Cond) {
	b.mut.Lock()
	b.baguettes2[idx] = true
	b.baguettes2[(idx + 1) % N] = true
	b.mut.Unlock()
	cond.Broadcast()
}

func prendreBaguettes (b *Baguettes2, idx int, cond *sync.Cond) {
	b.mut.Lock()
	defer b.mut.Unlock()
	for (!demandeBaguette(b, idx)){
		cond.Wait()
	}
}

// Pigeon-hole
func prendreBaguettesSema (droite *sync.Mutex, gauche *sync.Mutex, sema *semaphore.Weighted, cntxt context.Context) {
	sema.Acquire(cntxt, 1)
	droite.Lock()
	gauche.Lock()
}

func reposerBaguettesSema (droite *sync.Mutex, gauche *sync.Mutex, sema *semaphore.Weighted) {
	droite.Unlock()
	gauche.Unlock()
	sema.Release(1)
}

// Le prêtre gaucher
func prendreBaguettesDroitFirst (droite *sync.Mutex, gauche *sync.Mutex) {
	droite.Lock()
	gauche.Lock()
}

func prendreBaguettesGaucheFirst (droite *sync.Mutex, gauche *sync.Mutex) {
	gauche.Lock()
	droite.Lock()
}

func reposerBaguettesDroitFirst (droite *sync.Mutex, gauche *sync.Mutex) {
	gauche.Unlock()
	droite.Unlock()
}

func reposerBaguettesGaucheFirst (droite *sync.Mutex, gauche *sync.Mutex) {
	droite.Unlock()
	gauche.Unlock()
}


func main() {
	var wg sync.WaitGroup
	var baguettes [N]sync.Mutex
	const reps = 100 
	// Attente passive
	{
		baguettes2 := Baguettes2{[N]bool{true, true, true, true, true},sync.Mutex{}}
		var cv = sync.NewCond(&baguettes2.mut)
				
		for i := range N {
			wg.Go(func() {
				for range reps{
					mediter()
					prendreBaguettes(&baguettes2, i, cv)
					manger()
					libereBaguettes(&baguettes2, i, cv)
				}
			})
		}
		wg.Wait()
		fmt.Println("Attente passive fini")
	}

	// Pigeon-hole
	{ 
		sema := semaphore.NewWeighted(N-1)
		ctx := context.Background()
		for i := range N {
			wg.Go(func() {
				for range reps{
					mediter()
					prendreBaguettesSema(&baguettes[i],&baguettes[(i + 1)%N], sema, ctx)
					manger()
					reposerBaguettesSema(&baguettes[i],&baguettes[(i + 1)%N], sema)
				}
			})
		}
		wg.Wait()
		fmt.Println("Pigeon-hole fini")
	}

	// Le prêtre gaucher
	{
		for i := range N - 1 {
			wg.Go(func() {
				for range reps{
					mediter()
					prendreBaguettesDroitFirst(&baguettes[i],&baguettes[i + 1])
					manger()
					reposerBaguettesDroitFirst(&baguettes[i],&baguettes[i + 1])
				}
			})
		}
		wg.Go(func() {
				for range reps{
					mediter()
					prendreBaguettesGaucheFirst(&baguettes[N - 1],&baguettes[0])
					manger()
					reposerBaguettesGaucheFirst(&baguettes[N - 1],&baguettes[0])
				}
			})
		wg.Wait()
		fmt.Println("Le prêtre gaucher fini")
	}
}

/*
qu’observez-vous ? Pourquoi tous les prêtres finissent-ils par s’arrêter de manger et de méditer ?

fatal error: all goroutines are asleep - deadlock!

1) pretre 0 prend baguette gauche(baguettes[0])
2) pretre 1 prend baguette gauche(baguettes[1])
3) pretre 2 prend baguette gauche(baguettes[2])
4) pretre 3 prend baguette gauche(baguettes[3])
5) pretre 4 prend baguette gauche(baguettes[4])
6) toutes les baguette sont pris(tous les mutexes sont verrou)
7) personne ne peut pas progresser et prendre baguette droite(deadlock)

*/