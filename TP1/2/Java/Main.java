import java.lang.Thread;
import java.util.ArrayList;


class MyThread implements Runnable{
    private int fibonacci(int n){
        if (n == 0){
            return 1;
        }
        return n + fibonacci(n - 1);
    }
    public void run(){
          fibonacci(30);
    }
}

public class Main {
    public static  void main(String[] args){
        Integer[] threadCount = {1, 2, 3, 4, 5, 6, 7, 8, 9, 10, 20, 30, 40, 50, 60, 70, 80, 90, 100};

        for(var tc : threadCount){
            System.out.print("Thread count: " + tc);

            ArrayList<Thread> lmt = new ArrayList<Thread>();

            for(int i = 0; i < tc; i++){
                lmt.add(new Thread(new MyThread()));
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
            long executionTime = (endTime - startTime) / 1000;

            System.out.println(" execution time: "+ executionTime + "milis");

        }
    }
}
// Quels sont les temps obtenus avec 1, 2, 3, 4, 5,..., 20, 30, 40, 50..., 100 threads?
/*
Thread count: 1 execution time: 66milis
Thread count: 2 execution time: 68milis
Thread count: 3 execution time: 95milis
Thread count: 4 execution time: 146milis
Thread count: 5 execution time: 202milis
Thread count: 6 execution time: 153milis
Thread count: 7 execution time: 250milis
Thread count: 8 execution time: 273milis
Thread count: 9 execution time: 273milis
Thread count: 10 execution time: 401milis
Thread count: 20 execution time: 742milis
Thread count: 30 execution time: 1064milis
Thread count: 40 execution time: 1628milis
Thread count: 50 execution time: 1853milis
Thread count: 60 execution time: 3084milis
Thread count: 70 execution time: 2371milis
Thread count: 80 execution time: 2410milis
Thread count: 90 execution time: 2947milis
Thread count: 100 execution time: 3040milis

Que peut-on en conclure? Le temps d'exécution dépend du nombre de goroutines.
*/