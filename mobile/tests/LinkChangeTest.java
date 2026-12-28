package app.velaroute.mobile;

public final class LinkChangeTest {
    private static void check(boolean ok){if(!ok)throw new AssertionError();}
    public static void main(String[] args){
        LinkChange link=new LinkChange();
        check(link.waitForNetwork(true,false));
        check(!link.waitForNetwork(true,true));
        check(!link.waitForNetwork(false,false));
        long session=link.nextAttempt();
        check(!link.obsolete(session));
        long first=link.nextAttempt();
        check(link.obsolete(session)&&!link.obsolete(first));
        check(link.begin(first));
        check(link.change(1000));
        check(link.obsolete(first));
        link.end();
        check(!link.change(1150));
        check(!link.begin(first));
        check(link.delay(1250)==250&&link.delay(1500)==0&&link.delay(3000)==0);
        long current=link.snapshot();
        check(link.begin(current));
        link.end();
        check(!link.obsolete(current));
        check(!link.change(3100)&&link.obsolete(current));
        check(LinkChange.checkInterval(0,10)==100);
        check(LinkChange.checkInterval(1,10)==1500);
        check(LinkChange.checkInterval(0,2500)==200);
        check(LinkChange.checkInterval(0,6000)==1500);
        // Rapid changes while DNS is in flight must invalidate only the old attempt.
        for(int i=0;i<100;i++){
            long previous=link.snapshot();
            check(link.begin(previous));
            check(link.change(4000+i*10));
            link.end();
            check(!link.begin(previous));
        }
        check(link.delay(5000)==340&&link.begin(link.snapshot()));
        link.end();
    }
}
