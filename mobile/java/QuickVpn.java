package app.velaroute.mobile;

import android.app.ActivityManager;
import android.content.*;
import android.net.VpnService;

final class QuickVpn {
    private QuickVpn(){}
    @SuppressWarnings("deprecation")
    static boolean running(Context c){
        for(ActivityManager.RunningServiceInfo item:c.getSystemService(ActivityManager.class).getRunningServices(50))
            if(item.service.getClassName().equals(Tunnel.class.getName())&&item.started)return true;
        return false;
    }
    static boolean ready(Context c,SharedPreferences prefs){
        return prefs.contains("data"+prefs.getInt("selected",0))&&VpnService.prepare(c)==null;
    }
    static void start(Context c,SharedPreferences prefs){
        String blob=prefs.getString("data"+prefs.getInt("selected",0),null);
        if(blob==null)return;
        String[] routes=prefs.getStringSet("routeApps",java.util.Collections.emptySet()).toArray(new String[0]);
        c.startForegroundService(new Intent(c,Tunnel.class).setAction("start")
            .putExtra("routeMode",prefs.getInt("routeMode",0)).putExtra("routeApps",routes).putExtra("blob",blob).putExtra("guard",prefs.getBoolean("guard",false)).putExtra("dns",prefs.getInt("dns",0)));
    }
}
