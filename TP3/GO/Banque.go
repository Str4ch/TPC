package main


import (
    "errors"
    "fmt"
	"sync"
)

type Banque struct {
	comptes []Compte
}

func (b* Banque) Solde (source int) (int32, error) {
	if ( source >= len(b.comptes) || source < 0 ) {
		return 0, errors.New("ERROR: Index out of range")
	}
	b.comptes[source].Mut.Lock()
	defer b.comptes[source].Mut.Unlock()
	return b.comptes[source].Solde(), nil
}

func (b* Banque) Virement (source int, destination int, somme int32) (error){
	if (source == destination) {
		return errors.New("ERROR: Impossible to do a transfer; source == destination")
	}
	
	if ( source >= len(b.comptes) || source < 0 ) {
		return errors.New("ERROR: Source index out of range")
	}

	if ( destination >= len(b.comptes) || destination < 0 ) {
		return errors.New("ERROR: Destination index out of range")
	}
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

	return nil
}

func (b* Banque) AddCompte (c Compte) ( error) {
	b.comptes = append(b.comptes, c)
	return  nil
}
func (b* Banque) AddCompteVide () ( error) {
	b.comptes = append(b.comptes, Compte{int32(len(b.comptes)), 100, sync.Mutex{}})
	return  nil
}

func (b* Banque) PrintComptes (){
	var sommeSoldes int32 = 0
	for _, compte := range b.comptes {
		fmt.Println(compte.GetId(),compte.Solde())
		sommeSoldes += compte.Solde() 
	}
	fmt.Println("Somme de soldes: ", sommeSoldes,)
}