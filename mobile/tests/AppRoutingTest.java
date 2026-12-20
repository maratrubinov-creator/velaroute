package app.velaroute.mobile;
import java.util.Set;

public class AppRoutingTest {
    static void reject(int mode,String... names){
        try { new AppRouting("self",mode,names); throw new AssertionError(); }
        catch(IllegalArgumentException expected){}
    }
    public static void main(String[] args){
        AppRouting all=new AppRouting("self",0,null);
        AppRouting skip=new AppRouting("self",1,new String[]{"one","one"});
        AppRouting only=new AppRouting("self",2,new String[]{"two"});
        if(all.allowList||!all.packages.equals(Set.of("self"))||
           skip.allowList||!skip.packages.equals(Set.of("one","self"))||
           !only.allowList||!only.packages.equals(Set.of("two")))throw new AssertionError();
        reject(3,"one"); reject(1); reject(2); reject(1,"self"); reject(2,"self");
        reject(2,""); reject(1,new String[257]); reject(2,(String[])null);
    }
}
