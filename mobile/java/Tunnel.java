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
    private boolean started,watching,replacing,changed,guard;
    private ParcelFileDescriptor hold;
    private long failedSince,attemptAt,tunReadyAt,confirmedAt;
    private volatile boolean unsupportedGuard;
    private int retry;
    private void retain(ParcelFileDescriptor next){
        if(hold!=null)try{hold.close();}catch(java.io.IOException ignored){}
        hold=next;
    }
    private AppRouting routing;
    private void routeApps(Builder builder) throws android.content.pm.PackageManager.NameNotFoundException {
        for(String pkg:routing.packages){
            if(routing.allowList)builder.addAllowedApplication(pkg);
            else builder.addDisallowedApplication(pkg);
        }
    }
    private void blockTraffic() throws java.io.IOException,android.content.pm.PackageManager.NameNotFoundException{
        Builder block=new Builder().setSession("VelaRoute · Kill Switch").setBlocking(false)
            .addAddress("192.0.2.1",32).addAddress("2001:db8::1",128)
            .addRoute("0.0.0.0",0).addRoute("::",0);
        routeApps(block);
        ParcelFileDescriptor fd=block.establish();
        if(fd==null)throw new java.io.IOException();
        retain(fd);
    }
    private final LinkChange link=new LinkChange();
    private Network physical;
    private String networkType="Сеть не определена";
    private int handovers;
    private void invalidateNetwork(){
        changed=true;
        quality=0;confirmedAt=0;retry=0;
        main.removeCallbacks(observe);
        main.removeCallbacks(reconnect);
        if(link.change(SystemClock.elapsedRealtime()))Bridge.cancelAttempt();
    }
    private void scheduleHandover(){
        main.removeCallbacks(reconnect);
        if(!stopping&&!unsupportedGuard&&physical!=null&&!replacing)
            main.postDelayed(reconnect,link.delay(SystemClock.elapsedRealtime()));
    }
    private Intent profile;
    private long since,rx,tx;
    private int quality;
    private long sampleAt,previousDown,previousUp;
    private String speed="";
    private String metrics(){
        if(since==0)return "";
        long sec=(SystemClock.elapsedRealtime()-since)/1000;
        String t=String.format(java.util.Locale.ROOT,"%02d:%02d:%02d",sec/3600,(sec/60)%60,sec%60);
        int uid=android.os.Process.myUid();
        long down=TrafficStats.getUidRxBytes(uid)-rx,up=TrafficStats.getUidTxBytes(uid)-tx;
        if(rx<0||tx<0||down<0||up<0)return t;
        long now=SystemClock.elapsedRealtime(),ms=now-sampleAt;
        if(sampleAt==0||ms>=900){
            speed=sampleAt!=0&&ms<=10000&&down>=previousDown&&up>=previousUp?
                String.format(java.util.Locale.ROOT,"\n↓ %.2f   ↑ %.2f Мбит/с",(down-previousDown)*0.008/ms,(up-previousUp)*0.008/ms):"";
            sampleAt=now;previousDown=down;previousUp=up;
        }
        return t+"   ·   VelaRoute ↓ "+Formatter.formatShortFileSize(this,down)+"  ↑ "+Formatter.formatShortFileSize(this,up)+speed;
    }
    private String exit="";
    private boolean probing;
    private void checkExit(){
        if(stopping||replacing||changed||quality!=1||probing)return;
        long session=link.snapshot();
        probing=true;exit="Проверка IP…";report(state);
        new Thread(()->{
            byte[] data=reality?xray.exitInfo():Bridge.exitInfo();
            main.post(()->{
                probing=false;
                if(stopping||destroyed||link.obsolete(session)||replacing||changed||quality!=1)return;
                exit=data==null?"IP через VPN недоступен":new String(data,java.nio.charset.StandardCharsets.UTF_8);
                report(state);
            });
        },"VPN exit").start();
    }
    private String state="Подключение…";
    private final Handler main=new Handler(Looper.getMainLooper());
    private void report(String text){
        if(quality!=1||replacing||changed)exit="";
        state=text;
        sendBroadcast(new Intent(EVENT).setPackage(getPackageName()).putExtra("networkType",networkType).putExtra("handovers",handovers).putExtra("tunReadyAt",tunReadyAt).putExtra("confirmedAt",confirmedAt).putExtra("message",text).putExtra("health",quality).putExtra("stats",metrics()+(exit.isEmpty()?"":"\n"+exit)));
    }
    private void display(String text){
        NotificationManager nm=getSystemService(NotificationManager.class);
        nm.createNotificationChannel(new NotificationChannel("vpn","VPN",NotificationManager.IMPORTANCE_LOW));
        PendingIntent open=PendingIntent.getActivity(this,1,new Intent().setClassName(this,"app.velaroute.mobile.Main"),PendingIntent.FLAG_IMMUTABLE);
        PendingIntent stop=PendingIntent.getService(this,2,new Intent(this,Tunnel.class).setAction("stop"),PendingIntent.FLAG_IMMUTABLE);
        startForeground(9,new Notification.Builder(this,"vpn").setSmallIcon(android.R.drawable.ic_lock_lock)
          .setContentTitle("VelaRoute").setContentText(text).setOngoing(true).setContentIntent(open)
          .addAction(new Notification.Action.Builder((android.graphics.drawable.Icon)null,"Отключить",stop).build()).build());
        report(text);
    }
    private static final java.util.concurrent.ExecutorService worker=java.util.concurrent.Executors.newSingleThreadExecutor();
    private volatile boolean stopping,nativeReady;
    private boolean destroyed;
    private String protocol;
    private final RealityClient xray=new RealityClient(this);
    private volatile boolean reality;
    private void closeEngines(){
        if(reality){reality=false;xray.close();}
        Bridge.disconnect();
    }
    private final Runnable observe=new Runnable(){
        public void run(){
            if(stopping||protocol==null||replacing)return;
            if((watching||watchingLinks)&&changed)return; // Only the replacement can report fresh health.
            int h=reality?xray.health():Bridge.health();quality=h;
            long now=SystemClock.elapsedRealtime();
            if(h==1){if(confirmedAt==0)confirmedAt=now;failedSince=0;retry=0;}
            if(h==2){
                if(failedSince==0)failedSince=now;
                long wait=(reality||protocol.equals("Hysteria 2"))?20000:60000;
                if(now-failedSince>=wait&&now-attemptAt>=Math.min(180000L,wait<<retry)&&(!(watching||watchingLinks)||physical!=null)){
                    retry=Math.min(3,retry+1);failedSince=0;
                    reconnectNow();return;
                }
            }
            String detail=h==1?((reality||protocol.equals("Hysteria 2"))?"DNS через туннель подтверждён":"Обмен ключами подтверждён"):
                h==2?"Связь не подтверждена":"Проверка связи…";
            String next=protocol+" · VPN активен · "+detail;
            if(!next.equals(state))display(next);else if(h!=0||now-attemptAt>=5000)report(next);
            main.postDelayed(this,LinkChange.checkInterval(h,now-attemptAt));
        }
    };
    private final Runnable reconnect=this::reconnectNow;
    private void reconnectNow(){
        if(stopping||unsupportedGuard||replacing)return;
        if(link.waitForNetwork(watching||watchingLinks,physical!=null)){
            changed=true;
            return;
        }
        if(changed)handovers++;
        changed=false;replacing=true;quality=0;
        main.removeCallbacks(observe);
        display("Переподключение…");
        launch(profile,true);
    };
    private void available(Network n,NetworkCapabilities caps){
        if(stopping||unsupportedGuard||!caps.hasCapability(NetworkCapabilities.NET_CAPABILITY_NOT_VPN)||n.equals(physical))return;
        if(physical!=null||changed)invalidateNetwork();
        physical=n;
        networkType=caps.hasTransport(NetworkCapabilities.TRANSPORT_WIFI)?"Wi-Fi":
            caps.hasTransport(NetworkCapabilities.TRANSPORT_CELLULAR)?"Мобильная сеть":"Другая сеть";
        if(changed){
            display("Смена сети · Переподключение…");
            scheduleHandover();
        }
    }
    private void lost(Network n){
        if(stopping||unsupportedGuard||!n.equals(physical))return;
        physical=null;networkType="Нет сети";
        invalidateNetwork();
        display("Нет сети · Ожидание подключения");
    }
    private final ConnectivityManager.NetworkCallback networks=new ConnectivityManager.NetworkCallback(){
        public void onCapabilitiesChanged(Network n,NetworkCapabilities caps){available(n,caps);}
        public void onLost(Network n){lost(n);}
    };
    // Default callbacks can miss a handover while VPN is active. A physical
    // network event is only a hint: the backup link may not be the default.
    private boolean watchingLinks;
    private final Runnable reconcile=()->{
        if(stopping||unsupportedGuard)return;
        ConnectivityManager cm=getSystemService(ConnectivityManager.class);
        try{
            Network active=cm.getActiveNetwork();
            if(active==null){
                if(physical!=null)lost(physical);
            }else if(!active.equals(physical)){
                NetworkCapabilities caps=cm.getNetworkCapabilities(active);
                if(caps!=null)available(active,caps);
            }
        }catch(SecurityException ignored){}
    };
    private final ConnectivityManager.NetworkCallback links=new ConnectivityManager.NetworkCallback(){
        private void refresh(){
            if(stopping||unsupportedGuard)return;
            main.removeCallbacks(reconcile);
            main.postDelayed(reconcile,LinkChange.SETTLE_MS);
        }
        public void onAvailable(Network n){refresh();}
        public void onLost(Network n){refresh();}
        public void onCapabilitiesChanged(Network n,NetworkCapabilities caps){refresh();}
    };
    private boolean listening;
    private final BroadcastReceiver wake=new BroadcastReceiver(){
        public void onReceive(Context c,Intent i){
            if(!Intent.ACTION_SCREEN_ON.equals(i.getAction())||stopping||replacing||changed||protocol==null||unsupportedGuard)return;
            main.removeCallbacks(observe);
            main.postDelayed(observe,350);
        }
    };
    private void shutdown(){
        if(stopping)return;
        stopping=true;quality=0;profile=null;
        xray.cancelPending();
        if(nativeReady)try{Bridge.cancelAttempt();}catch(LinkageError ignored){}
        main.removeCallbacks(reconnect);
        main.removeCallbacks(reconcile);
        if(watchingLinks){
            try{getSystemService(ConnectivityManager.class).unregisterNetworkCallback(links);}
            catch(IllegalArgumentException ignored){}
            watchingLinks=false;
        }
        if(watching){
            try{getSystemService(ConnectivityManager.class).unregisterNetworkCallback(networks);}
            catch(IllegalArgumentException ignored){}
            watching=false;
        }
        main.removeCallbacks(observe);
        // Only a hung native worker may force the isolated VPN process to exit.
        Runnable emergency=()->android.os.Process.killProcess(android.os.Process.myPid());
        main.postDelayed(emergency,25000);
        worker.execute(()->{
            try{if(nativeReady)closeEngines();}catch(LinkageError ignored){}finally{retain(null);}
            main.post(()->{
                main.removeCallbacks(emergency);
                if(!destroyed){
                    stopForeground(STOP_FOREGROUND_REMOVE);
                    stopSelf();
                    sendBroadcast(new Intent(EVENT).setPackage(getPackageName()).putExtra("closed",true));
                }
            });
        });
    }
    public int onStartCommand(Intent intent,int flags,int id){
        if(intent!=null&&"exit-info".equals(intent.getAction())){
            if(started)checkExit();else stopSelf(id);
            return START_NOT_STICKY;
        }
        if(intent!=null&&"status".equals(intent.getAction())){
            if(started&&!stopping)report(state);else if(!started)stopSelf(id);
            return START_NOT_STICKY;
        }
        if(intent==null||"stop".equals(intent.getAction())){shutdown();return START_NOT_STICKY;}
        if(stopping)return START_NOT_STICKY;
        if(started){report(state);return START_NOT_STICKY;}
        if(!"start".equals(intent.getAction())){shutdown();return START_NOT_STICKY;}
        started=true;
        try{
            IntentFilter filter=new IntentFilter(Intent.ACTION_SCREEN_ON);
            if(Build.VERSION.SDK_INT>=33)registerReceiver(wake,filter,RECEIVER_NOT_EXPORTED);
            else registerReceiver(wake,filter);
            listening=true;
        }catch(SecurityException ignored){}
        display("Подключение…");
        profile=intent;guard=intent.getBooleanExtra("guard",false);
        try{
            getSystemService(ConnectivityManager.class).registerDefaultNetworkCallback(networks,main);
            watching=true;
        }catch(RuntimeException ignored){}
        try{
            NetworkRequest request=new NetworkRequest.Builder()
                .addCapability(NetworkCapabilities.NET_CAPABILITY_INTERNET)
                .addCapability(NetworkCapabilities.NET_CAPABILITY_NOT_VPN).build();
            getSystemService(ConnectivityManager.class).registerNetworkCallback(request,links,main);
            watchingLinks=true;
        }catch(RuntimeException ignored){}
        launch(intent,false);
        return START_NOT_STICKY;
    }
    private void launch(Intent intent,boolean replacement){
        long revision=link.nextAttempt();
        replacing=true;attemptAt=SystemClock.elapsedRealtime();failedSince=0;confirmedAt=0;
        worker.execute(()->{
            boolean switched=false;
            String failure="Не удалось подготовить профиль или DNS";
            try{
                if(stopping)return;
                failure="Не удалось применить правила приложений. Проверьте список в настройках";
                if(routing==null)routing=new AppRouting(getPackageName(),intent.getIntExtra("routeMode",0),intent.getStringArrayExtra("routeApps"));
                if(guard&&hold==null){
                    failure="Не удалось создать блокирующий VPN. Проверьте разрешение и правила приложений";
                    blockTraffic();
                }
                if(stopping)return;
                failure="Не удалось подготовить профиль или DNS";
                Bridge.beginAttempt();nativeReady=true;
                if(stopping){Bridge.cancelAttempt();return;}
                failure="Не удалось открыть сохранённый профиль";
                byte[] raw=Vault.open(intent.getStringExtra("blob"));
                String result;
                failure="Не удалось подготовить профиль или определить адрес сервера. Проверьте сеть и DNS";
                try{
                    if(!link.begin(revision))throw new InterruptedException();
                    if(stopping)return;
                    result=Bridge.prepare(raw,intent.getIntExtra("dns",0));
                    if(result==null)throw new IllegalArgumentException();
                }finally{link.end();Arrays.fill(raw,(byte)0);}
                if(stopping)return;
                JSONObject config=new JSONObject(result);
                failure="Не удалось создать VPN. Проверьте разрешение и режим блокировки сети";
                Builder b=new Builder().setSession("VelaRoute").setMtu(config.getInt("MTU")).setBlocking(false);
                failure="Не удалось применить правила приложений. Проверьте список в настройках";
                routeApps(b);
                failure="Не удалось создать VPN. Проверьте разрешение и режим блокировки сети";
                for(String group:new String[]{"Addresses","Routes","Servers"}){
                    JSONArray list=config.getJSONArray(group);
                    for(int i=0;i<list.length();i++){
                        String[] pair=list.getString(i).split("/");
                        if(group.equals("Addresses"))b.addAddress(pair[0],Integer.parseInt(pair[1]));
                        else if(group.equals("Routes")){if(!guard)b.addRoute(pair[0],Integer.parseInt(pair[1]));}
                        else b.addDnsServer(pair[0]);
                    }
                }
                if(guard){
                    if(!config.getBoolean("Full")){unsupportedGuard=true;failure="Не удалось включить Kill Switch для раздельных маршрутов";throw new Exception();}
                    b.addRoute("0.0.0.0",0);b.addRoute("::",0);
                }
                if(stopping)return;
                if(link.obsolete(revision))throw new InterruptedException();
                ParcelFileDescriptor established=b.establish();
                if(established==null)throw new Exception();
                switched=true;
                // Keep the new TUN even if duplication or engine startup fails.
                if(guard)retain(established);
                try(ParcelFileDescriptor fd=guard?ParcelFileDescriptor.dup(established.getFileDescriptor()):established){
                    if(stopping)return;
                    failure="Движок не запустился. Проверьте профиль и доступ к серверу";
                    String protocol=config.getString("Protocol");
                    if("VLESS REALITY".equals(protocol)||"VLESS XHTTP TLS".equals(protocol)||"VLESS XHTTP REALITY".equals(protocol)){
                        closeEngines();
                        byte[] secret=Vault.open(intent.getStringExtra("blob"));
                        try{
                            reality=xray.open(secret,fd,config.getString("Endpoint"),config.getJSONArray("Servers").getString(0));
                            if(!reality)throw new Exception();
                        }finally{Arrays.fill(secret,(byte)0);}
                    }else{
                        if(reality){reality=false;xray.close();}
                        if(!Bridge.connect(fd.detachFd()))throw new Exception();
                    }
                }
                long ready=SystemClock.elapsedRealtime();
                String label=config.getString("Protocol");
                main.post(()->{if(!stopping){
                    if(since==0){
                        since=SystemClock.elapsedRealtime();
                        sampleAt=0;speed="";exit="";
                        rx=TrafficStats.getUidRxBytes(android.os.Process.myUid());
                        tx=TrafficStats.getUidTxBytes(android.os.Process.myUid());
                    }
                    protocol=label;replacing=false;
                    if(changed){
                        scheduleHandover();
                        return;
                    }
                    if(tunReadyAt==0)tunReadyAt=ready;
                    confirmedAt=0;
                    observe.run();
                }});
            }catch(Exception|LinkageError e){
                if(stopping)return;
                if(!switched&&(!guard||hold!=null)&&!unsupportedGuard&&link.obsolete(revision)){
                    main.post(()->{if(!stopping){replacing=false;scheduleHandover();}});
                    return;
                }
                if(guard&&hold!=null&&!stopping){
                    if(switched){try{closeEngines();}catch(LinkageError ignored){}}
                    String reason=failure;
                    main.post(()->{if(!stopping){
                        replacing=false;quality=0;
                        if(changed&&!unsupportedGuard){scheduleHandover();return;}
                        display(reason+" · Kill Switch включён");
                        if(!unsupportedGuard){
                            main.removeCallbacks(reconnect);
                            main.postDelayed(reconnect,15000);
                        }
                    }});
                    return;
                }
                if(replacement&&!switched&&protocol!=null){
                    String reason=failure;
                    main.post(()->{if(!stopping){
                        replacing=false;
                        if(changed){scheduleHandover();return;}
                        display(reason+" · Повтор через 15 с");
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
        if(listening){unregisterReceiver(wake);listening=false;}
        destroyed=true;
        shutdown();
        stopForeground(STOP_FOREGROUND_REMOVE);
        super.onDestroy();
    }
}
