import java.util.concurrent.locks.ReentrantLock;
import java.util.concurrent.locks.ReentrantReadWriteLock;
import java.util.ArrayList;


public class Baguettes2 {
    public boolean[] baguettes2 = {true, true, true, true, true};
    public ReentrantLock mut = new ReentrantLock();
}