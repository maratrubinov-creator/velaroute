package app.velaroute.mobile;
import android.app.*;
import android.content.*;
import android.net.*;
import android.text.format.Formatter;
import android.os.*;
import org.json.*;
import java.util.Arrays;

public final class Tunnel extends VpnService {
    static final String EVENT="app.velaroute.mobile.STATE";
    private boolean started,watching,replacing,changed;
    private Network physical;
    private Intent profile;
    private long since,rx,tx;
    private int quality;
    private String metrics(){
        if(since==0)return "";
        long sec=(SystemClock.elapsedRealtime()-since)/1000;
        String t=String.format(java.util.Locale.ROOT,"%02d:%02d:%02d",sec/3600,(sec/60)%60,sec%60);
        int uid=android.os.Process.myUid();
        long down=TrafficStats.getUidRxBytes(uid)-rx,up=TrafficStats.getUidTxBytes(uid)-tx;
        if(rx<0||tx<0||down<0||up<0)return t;
        return t+"   ·   VelaRoute ↓ "+Formatter.formatShortFileSize(this,down)+"  ↑ "+Formatter.formatShortFileSize(this,up);
    }
    private String state="Подключение…";
    private final Handler main=new Handler(Looper.getMainLooper());
    private void report(String text){
        state=text;
        sendBroadcast(new Intent(EVENT).setPackage(getPackageName()).putExtra("message",text).putExtra("health",quality).putExtra("stats",metrics()));
    }
    private void display(String text){
        NotificationManager nm=getSystemService(NotificationManager.class);
        nm.createNotificationChannel(new NotificationChannel("vpn","VPN",NotificationManager.IMPORTANCE_LOW));
        PendingIntent open=PendingIntent.getActivity(this,1,new Intent(this,Main.class),PendingIntent.FLAG_IMMUTABLE);
        PendingIntent stop=PendingIntent.getService(this,2,new Intent(this,Tunnel.class).setAction("stop"),PendingIntent.FLAG_IMMUTABLE);
        startForeground(9,new Notification.Builder(this,"vpn").setSmallIcon(android.R.drawable.ic_lock_lock)
          .setContentTitle("VelaRoute").setContentText(text).setOngoing(true).setContentIntent(open)
          .addAction(new Notification.Action.Builder((android.graphics.drawable.Icon)null,"Отключить",stop).build()).build());
        report(text);
    }
    private static final java.util.concurrent.ExecutorService worker=java.util.concurrent.Executors.newSingleThreadExecutor();
    private volatile boolean stopping;
    private boolean destroyed;
    private String protocol;
    private final Runnable observe=new Runnable(){
        public void run(){
            if(stopping||protocol==null)return;
            if(watching&&changed&&physical==null){main.postDelayed(this,3000);return;}
            int h=Bridge.health();quality=h;
            String detail=h==1?(protocol.equals("Hysteria 2")?"DNS через туннель подтверждён":"Обмен ключами подтверждён"):
                h==2?"Связь не подтверждена":"Проверка связи…";
            String next=protocol+" · VPN активен · "+detail;
            if(!next.equals(state))display(next);else report(next);
            main.postDelayed(this,3000);
        }
    };
    private final Runnable reconnect=()->{
        if(stopping||physical==null||protocol==null||replacing)return;
        changed=false;replacing=true;quality=0;
        main.removeCallbacks(observe);
        display("Смена сети · Переподключение…");
        launch(profile,true);
    };
    private final ConnectivityManager.NetworkCallback networks=new ConnectivityManager.NetworkCallback(){
        public void onCapabilitiesChanged(Network n,NetworkCapabilities caps){
            if(stopping||!caps.hasCapability(NetworkCapabilities.NET_CAPABILITY_NOT_VPN)||n.equals(physical))return;
            if(physical!=null)changed=true;
            physical=n;
            if(changed){main.removeCallbacks(reconnect);main.postDelayed(reconnect,1200);}
        }
        public void onLost(Network n){
            if(n.equals(physical)){
                changed=true;physical=null;quality=0;
                main.removeCallbacks(reconnect);
                if(!stopping)display("Нет сети · Ожидание подключения");
            }
        }
    };
    private void shutdown(){
        if(stopping)return;
        stopping=true;quality=0;profile=null;
        main.removeCallbacks(reconnect);
        if(watching){getSystemService(ConnectivityManager.class).unregisterNetworkCallback(networks);watching=false;}
        main.removeCallbacks(observe);
        // Only a hung native worker may force the isolated VPN process to exit.
        Runnable emergency=()->android.os.Process.killProcess(android.os.Process.myPid());
        main.postDelayed(emergency,25000);
        worker.execute(()->{
            try{Bridge.disconnect();}catch(LinkageError ignored){}
            main.post(()->{
                main.removeCallbacks(emergency);
                if(!destroyed){
                    stopForeground(STOP_FOREGROUND_REMOVE);
                    stopSelf();
                }
            });
        });
    }
    public int onStartCommand(Intent intent,int flags,int id){
        if(intent!=null&&"status".equals(intent.getAction())){
            if(started&&!stopping)report(state);else if(!started)stopSelf(id);
            return START_NOT_STICKY;
        }
        if(intent==null||"stop".equals(intent.getAction())){shutdown();return START_NOT_STICKY;}
        if(stopping)return START_NOT_STICKY;
        if(started){report(state);return START_NOT_STICKY;}
        if(!"start".equals(intent.getAction())){shutdown();return START_NOT_STICKY;}
        started=true;
        display("Подключение…");
        profile=intent;
        try{
            getSystemService(ConnectivityManager.class).registerDefaultNetworkCallback(networks,main);
            watching=true;
        }catch(RuntimeException ignored){}
        launch(intent,false);
        return START_NOT_STICKY;
    }
    private void launch(Intent intent,boolean replacement){
        worker.execute(()->{
            boolean switched=false;
            String failure="Не удалось подготовить профиль или DNS";
            try{
                byte[] raw=Vault.open(intent.getStringExtra("blob"));
                String result;
                try{result=Bridge.prepare(raw,intent.getIntExtra("dns",0));}finally{Arrays.fill(raw,(byte)0);}
                if(stopping)return;
                JSONObject config=new JSONObject(result);
                failure="Не удалось создать VPN. Проверьте разрешение и режим блокировки сети";
                Builder b=new Builder().setSession("VelaRoute").setMtu(config.getInt("MTU")).setBlocking(false);
                b.addDisallowedApplication(getPackageName());
                for(String group:new String[]{"Addresses","Routes","Servers"}){
                    JSONArray list=config.getJSONArray(group);
                    for(int i=0;i<list.length();i++){
                        String[] pair=list.getString(i).split("/");
                        if(group.equals("Addresses"))b.addAddress(pair[0],Integer.parseInt(pair[1]));
                        else if(group.equals("Routes"))b.addRoute(pair[0],Integer.parseInt(pair[1]));
                        else b.addDnsServer(pair[0]);
                    }
                }
                failure="Движок не запустился. Проверьте профиль и доступ к серверу";
                if(stopping)return;
                try(ParcelFileDescriptor fd=b.establish()){
                    if(fd==null)throw new Exception();
                    switched=true;
                    if(!Bridge.connect(fd.detachFd()))throw new Exception();
                }
                String label=config.getString("Protocol");
                main.post(()->{if(!stopping){
                    if(since==0){
                        since=SystemClock.elapsedRealtime();
                        rx=TrafficStats.getUidRxBytes(android.os.Process.myUid());
                        tx=TrafficStats.getUidTxBytes(android.os.Process.myUid());
                    }
                    protocol=label;replacing=false;observe.run();
                    if(changed&&physical!=null){main.removeCallbacks(reconnect);main.postDelayed(reconnect,1200);}
                }});
            }catch(Exception|LinkageError e){
                if(replacement&&!switched){
                    main.post(()->{if(!stopping){
                        replacing=false;display("Не удалось обновить маршрут · Повтор через 15 с");
                        main.removeCallbacks(reconnect);main.postDelayed(reconnect,15000);
                    }});
                    return;
                }
                String msg=failure;
                main.post(()->{if(!stopping){report(msg);shutdown();}});
            }
        });
    }
    public void onRevoke(){main.post(this::shutdown);}
    public void onDestroy(){
        destroyed=true;
        shutdown();
        stopForeground(STOP_FOREGROUND_REMOVE);
        super.onDestroy();
    }
}
