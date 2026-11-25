package main

import (
	"sync"
) 

type Compte struct {
	id int32
	solde int32
	Mut sync.Mutex
}

func (c* Compte) Solde () int32 {
	return c.solde
}

func (c* Compte) Retrait (somme int32) {
	c.solde -= somme
}

func (c* Compte) Depot (somme int32) {
	c.solde += somme
}

func (c* Compte) GetId () int32{
	return c.id
}