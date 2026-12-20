package app.velaroute.mobile;

import java.util.LinkedHashSet;
import java.util.Set;

// A session snapshots these rules once, including all reconnections.
final class AppRouting {
    static final int ALL=0, EXCLUDE=1, INCLUDE=2;
    static final int MAX=256;
    final boolean allowList;
    final Set<String> packages;

    AppRouting(String self,int mode,String[] selected){
        if(mode<ALL||mode>INCLUDE)throw new IllegalArgumentException();
        allowList=mode==INCLUDE;
        LinkedHashSet<String> names=new LinkedHashSet<>();
        if(mode!=ALL){
            if(selected==null||selected.length>MAX)throw new IllegalArgumentException();
            for(String name:selected){
                if(name==null||name.isEmpty()||name.length()>255||name.equals(self))throw new IllegalArgumentException();
                names.add(name);
            }
            if(names.isEmpty())throw new IllegalArgumentException();
        }
        if(!allowList)names.add(self);
        packages=java.util.Collections.unmodifiableSet(names);
    }
}
