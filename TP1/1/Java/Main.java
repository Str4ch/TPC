import java.lang.Thread;
import java.util.ArrayList;


class MyThread implements Runnable{
    public void run(){
        try {
            Thread.sleep(2000);
        } catch (Exception e){
            System.out.println(e);
        }
    }
}

public class Main {
    public static  void main(String[] args){
        Integer[] threadCount = {100, 1000, 10000};

        for(var tc : threadCount){
            System.out.print("Thread count: " + tc);

            ArrayList<Thread> lmt = new ArrayList<Thread>();

            for(int i = 0; i < tc; i++){
                lmt.add(Thread.ofVirtual().unstarted(new MyThread()));
            }

            long startTime = System.nanoTime();

            try{
                for(int i = 0; i < tc; i ++){
                    lmt.get(i).start();
                    
                }
                for(int i = 0; i < tc; i ++){
                    lmt.get(i).join();
                }
            } catch (Exception e){
                System.out.println(e);
            }
            long endTime = System.nanoTime();
            long executionTime = (endTime - startTime) / 1000000;

            System.out.println(" execution time: "+ executionTime + "ms");

        }
    }
}
// 2. Que se passe-t-il lorsque l’on tente de lancer 100.000 threads natifs? Le logicielle crash
// 3. Quelle exception est levée et pourquoi? 
// Exception: 
//      Failed to start the native thread for java.lang.Thread "Thread-5166"
//      Exception in thread "main" java.lang.OutOfMemoryError: unable to create native thread: possibly out of memory or process/resource limits reached
// Pourquoi: L'ordinatuer n'a pas d'espace de la memoire pour lancer 100.000 threads natif
// 4. En vous basant sur la taille par défaut de la pile d’un thread Java (stack size, généralement 1 Mo), calculez la
// mémoire théorique nécessaire pour 10.000 threads
// 1Mo * 10.000 = 10.000 Mo ~ 10 Go