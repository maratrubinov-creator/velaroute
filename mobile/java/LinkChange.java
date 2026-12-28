package app.velaroute.mobile;

// Network callbacks and retry decisions run on main. The worker can only
// read the revision and mark the cancellable preparation phase.
final class LinkChange {
    static final int SETTLE_MS=350;
    private volatile long revision;
    private volatile boolean preparing;
    private long changedAt;
    // A replacement on the same network also invalidates pending exit-IP results.
    long nextAttempt(){return ++revision;}
    long snapshot(){return revision;}
    boolean obsolete(long attempt){return attempt!=revision;}
    boolean change(long now){
        changedAt=now;
        revision++;
        return preparing;
    }
    boolean begin(long attempt){
        preparing=true;
        if(!obsolete(attempt))return true;
        preparing=false;
        return false;
    }
    void end(){preparing=false;}
    long delay(long now){return Math.max(0,SETTLE_MS-(now-changedAt));}
    // A retry can expire before the first network callback. Keep it
    // pending for onCapabilitiesChanged, unless registration failed.
    boolean waitForNetwork(boolean watching,boolean online){
        return watching&&!online;
    }
    static int checkInterval(int health,long elapsed){
        if(health!=0)return 1500;
        return elapsed<2000?100:elapsed<5000?200:1500;
    }
}
