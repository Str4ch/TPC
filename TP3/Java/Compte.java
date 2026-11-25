import java.util.concurrent.locks.ReentrantLock;
import java.util.concurrent.locks.ReentrantReadWriteLock;

public class Compte {
    public Integer Id;
    public Integer Solde;
    public ReentrantLock lock = new ReentrantLock();
    //public ReentrantReadWriteLock lock = new ReentrantReadWriteLock();

    public Integer Solde() {
        return Solde;
    }

    public void Retrait(Integer somme){
        Solde -= somme;
    }

    public void Depot (Integer somme) {
        Solde += somme;
    }
    public Integer GetId() {
        return Id;
    }

    public Compte(Integer id, Integer solde) {
        Id = id;
        Solde = solde;
    }
}