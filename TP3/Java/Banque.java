import java.util.ArrayList;

public class Banque {
    public ArrayList<Compte> comptes = new ArrayList<Compte>();

    public void AddCompte() {
        comptes.add(new Compte(Integer.valueOf(comptes.size()),Integer.valueOf( 100)));
    }

    public void PrintComptes() {
        Integer sommeSolde = 0;
        for (var compte : comptes) {
            System.out.println(compte.GetId()+ " "+ compte.Solde());
            sommeSolde += compte.Solde();
        }
        System.out.println("Somme de soldes: "+ sommeSolde);
    }

    public Integer Solde (Integer source) {
        Integer tmp;
        comptes.get(source).lock.lock();
        tmp = comptes.get(source).Solde();
        comptes.get(source).lock.unlock();
        return tmp;
    }

    public void Virement (Integer source, Integer destination, Integer somme){
        if(source != destination) {
            if(source > destination){
                comptes.get(source).lock.lock();
                comptes.get(destination).lock.lock();
                
                comptes.get(source).Retrait(somme);
                comptes.get(destination).Depot(somme);

                comptes.get(source).lock.unlock();
                comptes.get(destination).lock.unlock();
            } else {
                comptes.get(destination).lock.lock();
                comptes.get(source).lock.lock();

                comptes.get(source).Retrait(somme);
                comptes.get(destination).Depot(somme);

                comptes.get(destination).lock.unlock();
                comptes.get(source).lock.unlock();
            }
        }
    }
}