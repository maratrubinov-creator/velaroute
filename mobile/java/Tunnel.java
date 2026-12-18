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
    // The system stays bound to a VpnService while its tunnel is open, so stopSelf() alone
    // never reaches onDestroy and the detached fd keeps the VPN alive. End the isolated
    // :vpn process explicitly; the system then tears the tunnel down.
    private void shutdown(){
        stopForeground(STOP_FOREGROUND_REMOVE);
        stopSelf();
        main.postDelayed(()->android.os.Process.killProcess(android.os.Process.myPid()),300);
    }
    public int onStartCommand(Intent intent,int flags,int id){
        if(intent==null||"stop".equals(intent.getAction())){shutdown();return START_NOT_STICKY;}
        if(started){report(state);return START_NOT_STICKY;}
        if(!"start".equals(intent.getAction())){shutdown();return START_NOT_STICKY;}
        started=true;
        display("Подключение…");
        new Thread(()->{
            String failure="Не удалось подготовить профиль или DNS";
            try{
                byte[] raw=Vault.open(intent.getStringExtra("blob"));
                String result;
                try{result=Bridge.prepare(raw,intent.getIntExtra("dns",0));}finally{Arrays.fill(raw,(byte)0);}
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
                try(ParcelFileDescriptor fd=b.establish()){
                    if(fd==null||!Bridge.connect(fd.detachFd()))throw new Exception();
                }
                String label=config.getString("Protocol")+" · VPN активен";
                main.post(()->display(label));
            }catch(Exception|LinkageError e){
                String msg=failure;
                main.post(()->{report(msg);shutdown();});
            }
        },"VPN").start();
        return START_NOT_STICKY;
    }
    public void onRevoke(){shutdown();}
    public void onDestroy(){
        stopForeground(STOP_FOREGROUND_REMOVE);
        super.onDestroy();
        // Only this isolated VPN process owns the detached fd and Go worker threads.
        android.os.Process.killProcess(android.os.Process.myPid());
    }
}
