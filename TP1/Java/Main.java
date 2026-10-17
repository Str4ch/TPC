import java.lang.Thread;
import java.util.ArrayList;


class MyThread extends Thread{
    
    // initiated run method for Thread
    public void run(){
        
      	String str = "Thread Started Running...";
        System.out.println(str);
        try {
            Thread.sleep(2000);
        } catch (Exception e){
            System.out.println(e);
        }

        System.out.println("Thread finished");
    }
}

public class Main {
    public static  void main(String[] args){
        System.out.println("Hello world!");
        ArrayList<MyThread> lmt = new ArrayList<MyThread>();
        for(int i = 0; i< 10000; i++){
            lmt.add(new MyThread());
        }
        try{
            for(int i = 0; i < 10000; i ++){
                lmt.get(i).start();
                
            }
            for(int i = 0; i < 10000; i ++){
                lmt.get(i).join();
            }
        }catch (Exception e){
            System.out.println(e);
        }

        System.out.println("Finished!");

    }
}
