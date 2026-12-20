package app.velaroute.mobile;

import android.content.*;

public final class BootVpn extends BroadcastReceiver {
    @Override public void onReceive(Context c,Intent intent){
        if(!Intent.ACTION_BOOT_COMPLETED.equals(intent.getAction()))return;
        SharedPreferences prefs=c.getSharedPreferences("profiles",Context.MODE_PRIVATE);
        try{
            if(prefs.getBoolean("bootVpn",false)&&!QuickVpn.running(c)&&QuickVpn.ready(c,prefs))
                QuickVpn.start(c,prefs);
        }catch(IllegalStateException|SecurityException denied){
            android.util.Log.w("VelaRoute","System declined startup. Open VelaRoute to connect.");
        }
    }
}
