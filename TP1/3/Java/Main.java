import java.lang.Thread;
import java.net.URI;
import java.net.http.HttpClient;
import java.net.http.HttpRequest;
import java.net.http.HttpResponse;
import java.net.http.HttpResponse.BodyHandlers;
import java.util.ArrayList;

public class Main {
    public static  void main(String[] args){
        System.out.println("Hello world!");
        ArrayList<Thread> lmt = new ArrayList<Thread>();
        for(int i = 0; i < 100; i++){
            int tmp = i;
            new Thread();
            lmt.add(
                Thread.ofVirtual().unstarted(() -> {
                    try {
                    HttpResponse<String> response = HttpClient.newHttpClient().send(HttpRequest.newBuilder().
                                            uri(new URI("http://localhost:8080")).
                                            GET().build(), BodyHandlers.ofString());
                    System.out.print(response.statusCode());
                    } catch (Exception e){
                        System.out.println(e);
                    }
                    System.out.println(" " + tmp);
                })
            );
        }
        try{
            for(int i = 0; i < 100; i ++){
                lmt.get(i).start();
                
            }
            for(int i = 0; i < 100; i ++){
                lmt.get(i).join();
            }
        }catch (Exception e){
            System.out.println(e);
        }

        System.out.println("Finished!");

    }
}
