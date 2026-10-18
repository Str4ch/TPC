import java.lang.Thread;
import java.util.ArrayList;
import java.util.concurrent.atomic.AtomicInteger;
import java.util.concurrent.locks.ReentrantLock;


public class Main {
    public static Integer var_partage = 0;
    private static ReentrantLock lock = new ReentrantLock();

    private static final AtomicInteger var_partage_atomic = new AtomicInteger(0);

    public static volatile Integer var_partage_volatile = 0;
    private static void increnenter() {
        var_partage++;
    }

    private static void increnenter_avec_lock() {
        lock.lock();
        var_partage++;
        lock.unlock(); 
    }

    private static void increnenter_atomic() {
        var_partage_atomic.incrementAndGet();
    }

    private synchronized static void increnenter_synchronized() {
        var_partage++;
    }

    private static void increnenter_volatile() {
        var_partage_volatile++;
    }
    public static void main(String[] args){
        {
            ArrayList<Thread> lmt = new ArrayList<Thread>();

            for(int i = 0; i < 1000; i++){
                lmt.add(new Thread(new Thread(() -> {
                    increnenter();
                })));
            }

            long startTime = System.nanoTime();

            try{
                for(int i = 0; i < 1000; i ++){
                    lmt.get(i).start();
                    
                }
                for(int i = 0; i < 1000; i ++){
                    lmt.get(i).join();
                }
            } catch (Exception e){
                System.out.println(e);
            }
            long endTime = System.nanoTime();
            long executionTime = (endTime - startTime) / 1000;
            System.out.println("Resultat(no sync): "+ var_partage);
            System.out.println("Temps d'execution: "+ executionTime + "milis");
        }
        var_partage = 0;
        {
            ArrayList<Thread> lmt = new ArrayList<Thread>();

            for(int i = 0; i < 1000; i++){
                lmt.add(new Thread(new Thread(() -> {
                    increnenter_avec_lock();
                })));
            }

            long startTime = System.nanoTime();

            try{
                for(int i = 0; i < 1000; i ++){
                    lmt.get(i).start();
                    
                }
                for(int i = 0; i < 1000; i ++){
                    lmt.get(i).join();
                }
            } catch (Exception e){
                System.out.println(e);
            }
            long endTime = System.nanoTime();
            long executionTime = (endTime - startTime) / 1000;
            System.out.println("Resultat(lock): "+ var_partage);
            System.out.println("Temps d'execution: "+ executionTime + "milis");
        }
        var_partage = 0;

        {
            ArrayList<Thread> lmt = new ArrayList<Thread>();

            for(int i = 0; i < 1000; i++){
                lmt.add(new Thread(new Thread(() -> {
                    increnenter_synchronized();
                })));
            }

            long startTime = System.nanoTime();

            try{
                for(int i = 0; i < 1000; i ++){
                    lmt.get(i).start();
                    
                }
                for(int i = 0; i < 1000; i ++){
                    lmt.get(i).join();
                }
            } catch (Exception e){
                System.out.println(e);
            }
            long endTime = System.nanoTime();
            long executionTime = (endTime - startTime) / 1000;
            System.out.println("Resultat(sync): "+ var_partage);
            System.out.println("Temps d'execution: "+ executionTime + "milis");
        }

        {
            ArrayList<Thread> lmt = new ArrayList<Thread>();

            for(int i = 0; i < 1000; i++){
                lmt.add(new Thread(new Thread(() -> {
                    increnenter_atomic();
                })));
            }

            long startTime = System.nanoTime();

            try{
                for(int i = 0; i < 1000; i ++){
                    lmt.get(i).start();
                    
                }
                for(int i = 0; i < 1000; i ++){
                    lmt.get(i).join();
                }
            } catch (Exception e){
                System.out.println(e);
            }
            long endTime = System.nanoTime();
            long executionTime = (endTime - startTime) / 1000;
            System.out.println("Resultat(atomic): "+ var_partage);
            System.out.println("Temps d'execution: "+ executionTime + "milis");
        }

        {
            ArrayList<Thread> lmt = new ArrayList<Thread>();

            for(int i = 0; i < 1000; i++){
                lmt.add(new Thread(new Thread(() -> {
                    increnenter_volatile();
                })));
            }

            long startTime = System.nanoTime();

            try{
                for(int i = 0; i < 1000; i ++){
                    lmt.get(i).start();
                    
                }
                for(int i = 0; i < 1000; i ++){
                    lmt.get(i).join();
                }
            } catch (Exception e){
                System.out.println(e);
            }
            long endTime = System.nanoTime();
            long executionTime = (endTime - startTime) / 1000;
            System.out.println("Resultat(volatile): "+ var_partage_volatile);
            System.out.println("Temps d'execution: "+ executionTime + "milis");
        }
    }
}
/*
Resultat(no sync): 887
Temps d'execution: 40476milis
Resultat(lock): 1000
Temps d'execution: 35473milis
Resultat(sync): 1000
Temps d'execution: 36538milis
Resultat(atomic): 1000
Temps d'execution: 38189milis
Resultat(volatile): 998
Temps d'execution: 37641milis

Pourquoi volatile à lui seul ne suffit pas? 

Volatile est une primitive de synchronisation qui peut assurer que les changement apportés à une variable sont visibles par tous les threads
Ça ne peut pas garantir l'atomicité des opérations, du coup on peut arriver à une situation comme celle-ci:
    var_partage_volatile = 0

    Thread 1 lit 0
    Thread 2 lit 0

    Thread 1 ajoute 1
    Thread 2 ajoute 1

    Thread 1 écrit 1 (var_partage_volatile était 0, maintenant 1)
    Thread 2 écrit 1 (var_partage_volatile était 1, maintenant 1)

*/