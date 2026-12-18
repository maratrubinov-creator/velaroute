package app.velaroute.mobile;
import android.app.*;
import android.content.*;
import android.net.VpnService;
import android.os.*;
import org.json.*;
import java.util.Arrays;

public final class Tunnel extends VpnService {
    static final String EVENT="app.velaroute.mobile.STATE";
    private boolean started;
    private String state="Подключение…";
    private final Handler main=new Handler(Looper.getMainLooper());
    private void report(String text){
        state=text;
        sendBroadcast(new Intent(EVENT).setPackage(getPackageName()).putExtra("message",text));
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
            int h=Bridge.health();
            String detail=h==1?(protocol.equals("Hysteria 2")?"DNS через туннель подтверждён":"Обмен ключами подтверждён"):
                h==2?"Связь не подтверждена":"Проверка связи…";
            String next=protocol+" · VPN активен · "+detail;
            if(!next.equals(state))display(next);
            main.postDelayed(this,3000);
        }
    };
    private void shutdown(){
        if(stopping)return;
        stopping=true;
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
        if(intent==null||"stop".equals(intent.getAction())){shutdown();return START_NOT_STICKY;}
        if(stopping)return START_NOT_STICKY;
        if(started){report(state);return START_NOT_STICKY;}
        if(!"start".equals(intent.getAction())){shutdown();return START_NOT_STICKY;}
        started=true;
        display("Подключение…");
        worker.execute(()->{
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
                    if(fd==null||!Bridge.connect(fd.detachFd()))throw new Exception();
                }
                String label=config.getString("Protocol");
                main.post(()->{if(!stopping){protocol=label;observe.run();}});
            }catch(Exception|LinkageError e){
                String msg=failure;
                main.post(()->{if(!stopping){report(msg);shutdown();}});
            }
        });
        return START_NOT_STICKY;
    }
    public void onRevoke(){main.post(this::shutdown);}
    public void onDestroy(){
        destroyed=true;
        shutdown();
        stopForeground(STOP_FOREGROUND_REMOVE);
        super.onDestroy();
    }
}
