import java.lang.Thread;
import java.util.ArrayList;
import java.util.concurrent.atomic.AtomicInteger;
import java.util.concurrent.locks.ReentrantLock;
import java.util.concurrent.ThreadLocalRandom;

public class Main {
    public static void main(String[] args){
        float p = 0.1f;
        var rand = new java.util.Random();
        for(int j = 0; j < 8; j++)
        {
            ArrayList<Thread> lmt = new ArrayList<Thread>();
            Banque b1 = new Banque();
            b1.AddCompte();
            b1.AddCompte();
            //b1.PrintComptes();
            System.out.println("P = "+p);
            float P = p;
            for(int i = 0; i < 10; i++){
                lmt.add(new Thread(new Thread(() -> {
                    float rnd = ThreadLocalRandom.current().nextFloat();
                    for(int k = 0; k < 100; k++){
                        rnd =  ThreadLocalRandom.current().nextFloat();
                        if (rnd < P) {
                            Integer somme = ThreadLocalRandom.current().nextInt(1, 11);
                            b1.Virement(k%2, (k + 1) % 2, somme);
                        } else {
                            b1.Solde(k % 2);
                        }
                    }
                })));
            }

            long startTime = System.nanoTime();

            try{
                for(int i = 0; i < 10; i ++){
                    lmt.get(i).start();
                    
                }
                for(int i = 0; i < 10; i ++){
                    lmt.get(i).join();
                }
            } catch (Exception e){
                System.out.println(e);
            }
            long endTime = System.nanoTime();
            long executionTime = (endTime - startTime) / 10000;
            System.out.println("Temps d'execution: "+ executionTime + "milis");
            p += 0.1;
        }
        
    }
}
/*
Mutex:
P = 0.1
Temps d'execution: 173milis
P = 0.2
Temps d'execution: 68milis
P = 0.3
Temps d'execution: 75milis
P = 0.4
Temps d'execution: 94milis
P = 0.5
Temps d'execution: 125milis
P = 0.6
Temps d'execution: 122milis
P = 0.70000005
Temps d'execution: 113milis
P = 0.8000001
Temps d'execution: 77milis

RW mutex:
P = 0.1
Temps d'execution: 242milis
P = 0.2
Temps d'execution: 160milis
P = 0.3
Temps d'execution: 169milis
P = 0.4
Temps d'execution: 131milis
P = 0.5
Temps d'execution: 180milis
P = 0.6
Temps d'execution: 101milis
P = 0.70000005
Temps d'execution: 82milis
P = 0.8000001
Temps d'execution: 77milis
*/