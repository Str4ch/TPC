import java.lang.Thread;
import java.util.ArrayList;
import java.util.concurrent.atomic.AtomicInteger;
import java.util.concurrent.locks.ReentrantLock;
import java.util.concurrent.ThreadLocalRandom;
import java.util.concurrent.locks.Condition;
import java.util.concurrent.Semaphore;

public class Main {

    public final static int N = 5;
    public final static int reps = 100;
    // Common
    public static void manger() {
        try {
            Thread.sleep(30);
        } catch (Exception e){
            System.out.println(e);
        }
    }

    public static void mediter() {
        try {
            Thread.sleep(50);
        } catch (Exception e){
            System.out.println(e);
        }
    }

    // Attente passive

    public static boolean demandeBaguette(Baguettes2 b, int idx) {
        if(b.baguettes2[idx] && b.baguettes2[(idx + 1) % N]){
            b.baguettes2[idx] = false;
            b.baguettes2[(idx + 1) % N] = false;
            return true;
        } else {
            return false;
        }
    }

    public static void prendreBaguettes(Baguettes2 b, int idx, Condition cond) {
        try {
            b.mut.lock();
            while (!demandeBaguette(b, idx))
                cond.await();
        } catch (Exception e){
                System.out.println(e);
        }
        finally {
            b.mut.unlock();
        }
    }

    public static void libereBaguettes (Baguettes2 b, int idx, Condition cond) {
        b.mut.lock();
        try {
            b.baguettes2[idx] = true;
            b.baguettes2[(idx + 1) % N] = true;

            cond.signal();
        } finally {
            b.mut.unlock();
        }
    }
    // Pigeon-hole
    private static final Semaphore sema = new Semaphore(N - 1, true);

    public static void prendreBaguettesSema (ReentrantLock droite, ReentrantLock gauche) {
        try {
            sema.acquire();
            droite.lock();
            gauche.lock();
        } catch (Exception e){
                System.out.println(e);
        }
    }

    public static void reposerBaguettesSema (ReentrantLock droite, ReentrantLock gauche) {
        try {
            droite.unlock();
            gauche.unlock();
            sema.release();
        } catch (Exception e){
                System.out.println(e);
        }
    }

    // Le prêtre gaucher
    public static void prendreBaguettesDroitFirst (ReentrantLock droite, ReentrantLock gauche) {
        try {
            droite.lock();
            gauche.lock();
        } catch (Exception e){
            System.out.println(e);
        }
    }

    public static void prendreBaguettesGaucheFirst (ReentrantLock droite, ReentrantLock gauche) {
        try {
            gauche.lock();
            droite.lock();
        } catch (Exception e){
            System.out.println(e);
        }
    }

    public static void reposerBaguettesDroitFirst (ReentrantLock droite, ReentrantLock gauche) {
        try {
            gauche.unlock();
	        droite.unlock();
        } catch (Exception e){
            System.out.println(e);
        }
    }

    public static void reposerBaguettesGaucheFirst (ReentrantLock droite, ReentrantLock gauche) {
        try {
	        droite.unlock();
            gauche.unlock();
        } catch (Exception e){
            System.out.println(e);
        }
    }
    
    public static void main(String[] args){
        // Attente passive
        {
            Baguettes2 baguettes2 = new Baguettes2();
            Condition cv  = baguettes2.mut.newCondition();
            ArrayList<Thread> lmt = new ArrayList<Thread>();

            for (int i = 0; i < N; i++){
                var tmp = i;
                lmt.add(new Thread(new Thread(() -> {
                    
                    for(int j = 0; j < reps; j ++){
                        mediter();
                        prendreBaguettes(baguettes2, tmp, cv);
                        manger();
                        libereBaguettes(baguettes2, tmp, cv);
                    }
                
            })));
            }
            try{
                for(int i = 0; i < N; i ++){
                    lmt.get(i).start();
                    
                }
                for(int i = 0; i < N; i ++){
                    lmt.get(i).join();
                }
            } catch (Exception e){
                System.out.println(e);
            }

            System.out.println("Attente passive fini");
        }
        
        // Pigeon-hole
        {
            ArrayList<Thread> lmt = new ArrayList<Thread>();
            ReentrantLock[] baguettes ={
                                    new ReentrantLock(), 
                                    new ReentrantLock(),
                                    new ReentrantLock(), 
                                    new ReentrantLock(),
                                    new ReentrantLock() 
            };

            for (int i = 0; i < N; i++){
                var tmp = i;
                lmt.add(new Thread(new Thread(() -> {
                    for(int j = 0; j < reps; j ++){
                        mediter();
                        prendreBaguettesSema(baguettes[tmp], baguettes[(tmp + 1)%N]);
                        manger();
                        reposerBaguettesSema(baguettes[tmp], baguettes[(tmp + 1)%N]);
                    }
                
            })));
            }
            try{
                for(int i = 0; i < N; i ++){
                    lmt.get(i).start();
                    
                }
                for(int i = 0; i < N; i ++){
                    lmt.get(i).join();
                }
            } catch (Exception e){
                System.out.println(e);
            }

            System.out.println("Pigeon-hole fini");
        }

        // Le prêtre gaucher
        {
            ArrayList<Thread> lmt = new ArrayList<Thread>();
            ReentrantLock[] baguettes ={
                                    new ReentrantLock(), 
                                    new ReentrantLock(),
                                    new ReentrantLock(), 
                                    new ReentrantLock(),
                                    new ReentrantLock() 
            };

            for (int i = 0; i < N - 1; i++){
                var tmp = i;
                lmt.add(new Thread(new Thread(() -> {
                    for(int j = 0; j < reps; j ++){
                        mediter();
                        prendreBaguettesDroitFirst(baguettes[tmp], baguettes[(tmp + 1)%N]);
                        manger();
                        reposerBaguettesDroitFirst(baguettes[tmp], baguettes[(tmp + 1)%N]);
                    }
                
            })));
            }

            lmt.add(new Thread(new Thread(() -> {
                    for(int j = 0; j < reps; j ++){
                        mediter();
                        prendreBaguettesGaucheFirst(baguettes[N - 1], baguettes[0]);
                        manger();
                        reposerBaguettesGaucheFirst(baguettes[N - 1], baguettes[0]);
                    }
                
            })));

            try{
                for(int i = 0; i < N; i ++){
                    lmt.get(i).start();
                    
                }
                for(int i = 0; i < N; i ++){
                    lmt.get(i).join();
                }
            } catch (Exception e){
                System.out.println(e);
            }

            System.out.println("Le prêtre gaucher fini");
        }
    }
}