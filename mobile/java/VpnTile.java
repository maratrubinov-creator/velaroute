package app.velaroute.mobile;

import android.app.PendingIntent;
import android.content.*;
import android.os.*;
import android.service.quicksettings.*;

public final class VpnTile extends TileService {
    private final Handler handler=new Handler(Looper.getMainLooper());
    private long busyUntil;
    private boolean targetRunning;
    private boolean listening;
    private final Runnable tick=new Runnable(){
        public void run(){
            if(!listening)return;
            Tile tile=getQsTile();
            if(tile==null)return;
            boolean running=QuickVpn.running(VpnTile.this);
            if(running==targetRunning)busyUntil=0;
            boolean busy=SystemClock.elapsedRealtime()<busyUntil;
            tile.setState(busy?Tile.STATE_UNAVAILABLE:running?Tile.STATE_ACTIVE:Tile.STATE_INACTIVE);
            tile.setLabel("VelaRoute");
            if(Build.VERSION.SDK_INT>=29)tile.setSubtitle(busy?(targetRunning?"Запуск…":"Отключение…"):running?"Служба запущена":"Отключено");
            tile.updateTile();
            handler.postDelayed(this,busy?100:1000);
        }
    };
    public void onStartListening(){super.onStartListening();listening=true;handler.removeCallbacks(tick);tick.run();}
    public void onStopListening(){listening=false;handler.removeCallbacks(tick);super.onStopListening();}
    public void onDestroy(){listening=false;handler.removeCallbacks(tick);super.onDestroy();}
    public void onClick(){
        super.onClick();
        if(isLocked())unlockAndRun(this::toggle);else toggle();
    }
    private void toggle(){
        if(SystemClock.elapsedRealtime()<busyUntil)return;
        SharedPreferences prefs=getSharedPreferences("profiles",MODE_PRIVATE);
        try{
            targetRunning=!QuickVpn.running(this);
            if(!targetRunning)startService(new Intent(this,Tunnel.class).setAction("stop"));
            else if(QuickVpn.ready(this,prefs))QuickVpn.start(this,prefs);
            else {openApp();return;}
        }catch(IllegalStateException|SecurityException denied){openApp();return;}
        busyUntil=SystemClock.elapsedRealtime()+(targetRunning?3000:26000);
        handler.removeCallbacks(tick);tick.run();
    }
    @SuppressWarnings("deprecation")
    private void openApp(){
        Intent i=new Intent(this,Main.class).addFlags(Intent.FLAG_ACTIVITY_NEW_TASK|Intent.FLAG_ACTIVITY_CLEAR_TOP|Intent.FLAG_ACTIVITY_SINGLE_TOP);
        if(Build.VERSION.SDK_INT>=34)startActivityAndCollapse(PendingIntent.getActivity(this,7,i,PendingIntent.FLAG_IMMUTABLE));
        else startActivityAndCollapse(i);
    }
}
