package app.velaroute.mobile;
import android.content.Intent;
import android.net.VpnService;
import java.nio.charset.StandardCharsets;
import java.util.Arrays;
import android.util.Log;

// Compiled only in the emulator fixture, never in the distributed APK.
final class Smoke {
    static final String IMPORT="hy2://test@192.0.2.9:443?sni=example.org";
    static void importFixture(Main a){
        try{
            int n=320,stride=n+16;
            byte[] image=new byte[n*stride];
            if(QrScanner.decode(image,stride,n,n)!=null)throw new AssertionError("blank QR");
            var bits=new com.google.zxing.qrcode.QRCodeWriter().encode(IMPORT,com.google.zxing.BarcodeFormat.QR_CODE,n,n);
            for(int y=0;y<n;y++)for(int x=0;x<n;x++)image[y*stride+x]=(byte)(bits.get(x,y)?0:255);
            String decoded=QrScanner.decode(image,stride,n,n);
            if(!IMPORT.equals(decoded))throw new AssertionError("QR decode");
            Log.i("VelaTest","QR padded frame OK");
            a.getSystemService(android.content.ClipboardManager.class).setPrimaryClip(
                android.content.ClipData.newPlainText("fixture","\uFEFF "+IMPORT+"\n"));
            a.timer.postDelayed(new Runnable(){
                public void run(){
                    if(a.prefs.getInt("count",0)==2){a.timer.postDelayed(this,500);return;}
                    try{
                        if(a.selected()!=3||!Arrays.equals(Vault.open(a.prefs.getString("data3","")),IMPORT.getBytes(StandardCharsets.UTF_8)))
                            throw new AssertionError("import content");
                    }catch(Exception e){throw new AssertionError(e);}
                    Log.i("VelaTest","Clipboard import OK");
                    try{
                        java.io.File file=new java.io.File(a.getCacheDir(),"fixture.conf");
                        try(java.io.FileOutputStream out=new java.io.FileOutputStream(file)){
                            out.write(IMPORT.getBytes(StandardCharsets.UTF_8));
                        }
                        a.onActivityResult(2,android.app.Activity.RESULT_OK,new Intent().setData(android.net.Uri.fromFile(file)));
                        a.timer.postDelayed(new Runnable(){
                            public void run(){
                                if(a.prefs.getInt("count",0)==3){a.timer.postDelayed(this,500);return;}
                                file.delete();
                                try{
                                    if(a.selected()!=4||!Arrays.equals(Vault.open(a.prefs.getString("data4","")),IMPORT.getBytes(StandardCharsets.UTF_8)))
                                        throw new AssertionError("file content");
                                }catch(Exception e){throw new AssertionError(e);}
                                a.remove(4);
                                Log.i("VelaTest","File import OK");
                                a.onActivityResult(3,android.app.Activity.RESULT_OK,new Intent().putExtra("profile",decoded));
                                try{
                                    if(a.selected()!=5||!Arrays.equals(Vault.open(a.prefs.getString("data5","")),IMPORT.getBytes(StandardCharsets.UTF_8)))
                                        throw new AssertionError("QR content");
                                }catch(Exception e){throw new AssertionError(e);}
                                a.remove(5);
                                Log.i("VelaTest","QR import OK");
                            }
                        },500);
                    }catch(Exception e){throw new AssertionError(e);}
                }
            },500);
        }catch(Exception e){throw new AssertionError(e);}
    }
    static boolean once;
    static Runnable afterProbe;
    static void sample(String role){sample(role,1500);}
    static void sample(String role,int duration){
        new Thread(()->{
            long start=android.os.SystemClock.elapsedRealtime();
            long cpu=android.os.Process.getElapsedCpuTime();
            android.os.SystemClock.sleep(duration);
            long used=android.os.Process.getElapsedCpuTime()-cpu;
            long elapsed=android.os.SystemClock.elapsedRealtime()-start;
            Log.i("VelaTest","Resource role="+role+" window_ms="+elapsed+
                " pid="+android.os.Process.myPid()+" cpu_ms="+used+" pss_kib="+android.os.Debug.getPss());
        },"ResourceSample").start();
    }
    // Each cold run follows a force-stop. Use only profiles prepared by this fixture.
    static void cold(Main a,int id){
        if(id<1||id>3)throw new AssertionError("cold profile");
        if(id==3)a.prefs.edit().putString("data3",a.prefs.getString("coldXr",null))
            .putString("protocol3","VLESS REALITY").putString("name3","Test").putInt("count",3).commit();
        a.prefs.edit().putInt("selected",id).remove("timings").commit();
        a.ui.reload();
        a.toggle();
        a.timer.postDelayed(new Runnable(){
            int retries;
            public void run(){
                a.refresh();
                if(!a.active||!a.last.contains("VPN активен")||(id==2&&a.health!=1)){
                    if(++retries>=30)throw new AssertionError("cold startup");
                    a.timer.postDelayed(this,500);
                    return;
                }
                if(!a.last.contains(a.protocol(id)))throw new AssertionError("unexpected engine");
                a.timer.postDelayed(()->{
                    a.toggle();
                    a.timer.postDelayed(()->{
                        a.refresh();
                        if(a.active||!a.timings().contains("Отключение"))throw new AssertionError("cold stop");
                        Log.i("VelaTest","Cold done "+id+" "+a.timings().replace('\n',' '));
                    },3000);
                },3000);
            }
        },1000);
    }
    static void probeGuard(Main a,boolean blocked,Runnable next){
        afterProbe=()->a.timer.postDelayed(next,400);
        a.startActivityForResult(new Intent().setClassName("app.velaroute.probe","app.velaroute.probe.Probe")
            .putExtra("guardProbe",blocked),88);
    }
    static void guardFailure(Main a){
        probeGuard(a,false,()->{
            // A damaged fixture must leave the blocking interface active.
            a.startForegroundService(new Intent(a,Tunnel.class).setAction("start")
                .putExtra("guard",true).putExtra("blob","AA=="));
            a.timer.postDelayed(new Runnable(){
                int tries;
                public void run(){
                    if(!a.last.contains("Kill Switch включён")){
                        if(++tries>30)throw new AssertionError("guard not established");
                        a.timer.postDelayed(this,250);
                        return;
                    }
                    if(a.health==1||!QuickVpn.running(a))throw new AssertionError("invalid guard health");
                    probeGuard(a,true,()->{
                        a.startService(new Intent(a,Tunnel.class).setAction("stop"));
                        a.timer.postDelayed(()->{
                            if(QuickVpn.running(a))throw new AssertionError("VPN still running");
                            probeGuard(a,false,()->Log.i("VelaTest","Guard recovery OK"));
                        },2000);
                    });
                }
            },1000);
        });
    }
    // The local HY2 fixture confirms DNS independently of public connectivity.
    static void handover(Main a){
        a.prefs.edit().putInt("selected",2).commit();
        a.ui.reload();
        android.net.ConnectivityManager cm=a.getSystemService(android.net.ConnectivityManager.class);
        a.timer.post(new Runnable(){
            String previous="";
            public void run(){
                StringBuilder info=new StringBuilder("Default="+cm.getActiveNetwork());
                for(android.net.Network n:cm.getAllNetworks()){
                    android.net.NetworkCapabilities c=cm.getNetworkCapabilities(n);
                    if(c==null)continue;
                    info.append(" ").append(n).append(c.hasTransport(android.net.NetworkCapabilities.TRANSPORT_VPN)?" VPN":c.hasTransport(android.net.NetworkCapabilities.TRANSPORT_CELLULAR)?" cellular":c.hasTransport(android.net.NetworkCapabilities.TRANSPORT_WIFI)?" Wi-Fi":" other");
                }
                if(!previous.equals(info.toString()))Log.i("VelaTest",previous=info.toString());
                a.timer.postDelayed(this,500);
            }
        });
        String saved=a.prefs.getString("data2",null);
        if(saved==null)throw new AssertionError("missing HY2 fixture");
        android.content.BroadcastReceiver receiver=new android.content.BroadcastReceiver(){
            int stage,previous=-1;
            long confirmed;
            String lastNetwork="";
            public void onReceive(android.content.Context context,Intent event){
                if(a.selected()!=2||!saved.equals(a.prefs.getString("data2",null)))
                    throw new AssertionError("profile changed");
                if(event.getBooleanExtra("closed",false)){
                    if(stage!=3)throw new AssertionError("unexpected disconnect");
                    stage++;
                    Log.i("VelaTest","Handover stopped");
                    a.timer.postDelayed(()->{
                        if(QuickVpn.running(a))throw new AssertionError("VPN restarted after stop");
                        a.unregisterReceiver(this);
                        Log.i("VelaTest","Handover stop stable");
                    },8000);
                    return;
                }
                if(stage>3)throw new AssertionError("unexpected VPN event after stop");
                String network=event.getStringExtra("networkType");
                int count=event.getIntExtra("handovers",0);
                if(network!=null&&!network.equals(lastNetwork)){
                    lastNetwork=network;
                    Log.i("VelaTest","Transport "+network+" handovers="+count);
                }
                if(stage==3||event.getIntExtra("health",0)!=1)return;
                String expected=stage==1?"Мобильная сеть":"Wi-Fi";
                if(!expected.equals(network))return;
                long now=event.getLongExtra("confirmedAt",0);
                if(count<=previous||now<=confirmed||!event.getStringExtra("message").contains("Hysteria 2"))
                    throw new AssertionError("stale confirmation");
                previous=count;confirmed=now;
                Log.i("VelaTest","Handover confirmed "+(++stage)+" "+network+" count="+count);
                if(stage==3)a.timer.post(()->a.startService(new Intent(a,Tunnel.class).setAction("stop")));
            }
        };
        androidx.core.content.ContextCompat.registerReceiver(a,receiver,new android.content.IntentFilter(Tunnel.EVENT),
            androidx.core.content.ContextCompat.RECEIVER_NOT_EXPORTED);
        a.toggle();
    }
    static void run(Main a) {
        if(once)return;
        once=true;
        if(a.getIntent().getBooleanExtra("handover",false)){
            handover(a);
            return;
        }
        if(a.getIntent().getBooleanExtra("guardFailure",false)){
            a.timer.postDelayed(()->guardFailure(a),700);
            return;
        }
        int coldId=a.getIntent().getIntExtra("cold",0);
        if(coldId!=0){cold(a,coldId);return;}
        try{
            org.json.JSONArray releases=new org.json.JSONArray();
            for(String tag:new String[]{"v0.19.0-awg.1","v0.9.0-android.3","v0.19.0-android.20","v0.19.0-android.9","v1.0.0-android.1","v2.0.0-android.1"}){
                releases.put(new org.json.JSONObject().put("tag_name",tag).put("draft",false)
                    .put("prerelease",tag.startsWith("v1.")).put("assets",new org.json.JSONArray()
                    .put(new org.json.JSONObject().put("name",Updates.APK).put("state","uploaded").put("size",1024))
                    .put(new org.json.JSONObject().put("state","uploaded").put("size",125).put("name",tag.startsWith("v2.")?"other":"update.json"))));
            }
            for(String state:new String[]{"starter","uploaded"}){
                releases.put(new org.json.JSONObject().put("tag_name","v3.0.0-android.30")
                    .put("draft",false).put("prerelease",false).put("assets",new org.json.JSONArray()
                    .put(new org.json.JSONObject().put("name",Updates.APK).put("state",state).put("size","starter".equals(state)?1024:0))
                    .put(new org.json.JSONObject().put("name","update.json").put("state","uploaded").put("size",125))));
            }
            if(Main.validTitle("Test\u202Etxt")||Main.validTitle("North\nSouth")||!Main.validTitle("Север №1"))throw new AssertionError("profile title");
            if(!"v0.19.0-android.20".equals(Updates.androidTag(releases)))throw new AssertionError("Android channel");
            byte[] hy="hy2://test@192.0.2.9:443?sni=example.org".getBytes(StandardCharsets.UTF_8);
            android.content.pm.PackageInfo current=new Updates(a).installed();
            if(current.versionCode<=1||!Arrays.equals(hy,Vault.open(a.prefs.getString("data1","")))||a.prefs.getInt("dns",0)!=2)
                throw new AssertionError("upgrade lost state");
            if(!"Hysteria 2".equals(a.protocol(1))||!"192.0.2.9".equals(Bridge.prepare(hy,-2)))throw new AssertionError("protocol migration or ping address");
            Log.i("VelaTest","UPGRADED");
            android.content.pm.PackageInfo next=new android.content.pm.PackageInfo();
            next.packageName=current.packageName;
            next.versionCode=19626; // Last published 0.19.6 APK.
            next.signatures=current.signatures.clone();
            if(!Updates.valid(next,current)||Updates.valid(current,next))throw new AssertionError("0.19.6 update direction");
            next.versionCode=current.versionCode;
            if(Updates.valid(current,next))throw new AssertionError("same version");
            next.versionCode++;
            if(!Updates.valid(current,next))throw new AssertionError("upgrade");
            next.versionName="test";
            Updates.Expected selectedUpdate=new Updates.Expected(next.versionCode,"test","expected");
            if(!selectedUpdate.matches(next,"expected")||selectedUpdate.matches(next,"other"))throw new AssertionError("APK hash");
            next.versionName="other";
            if(selectedUpdate.matches(next,"expected"))throw new AssertionError("APK name");
            next.versionName="test";next.versionCode++;
            if(selectedUpdate.matches(next,"expected"))throw new AssertionError("APK code");
            next.versionCode--;
            class DelayedContext extends android.content.ContextWrapper {
                boolean released;
                DelayedContext(){super(a);}
                RealityClient client;
                @Override public boolean bindService(Intent i,android.content.ServiceConnection c,int flags){
                    new android.os.Handler(android.os.Looper.getMainLooper()).postDelayed(client::cancelPending,50);
                    return true;
                }
                @Override public void unbindService(android.content.ServiceConnection c){released=true;}
            }
            DelayedContext delayed=new DelayedContext();
            delayed.client=new RealityClient(delayed);
            new Thread(()->{
                long before=android.os.SystemClock.elapsedRealtime();
                try{
                    if(delayed.client.open(hy,null,"","")||!delayed.released)throw new AssertionError("binding cleanup");
                    long elapsed=android.os.SystemClock.elapsedRealtime()-before;
                    if(elapsed>=6000)throw new AssertionError("cancel waited for timeout");
                    Log.i("VelaTest","Binding cancel ms="+elapsed);
                }catch(InterruptedException e){throw new AssertionError(e);}
            }).start();
            RealityClient.Binding binding=new RealityClient.Binding();
            android.os.Binder binder=new android.os.Binder();
            binding.onServiceConnected(null,binder);
            if(binding.remote==null)throw new AssertionError("initial binding");
            binding.onServiceDisconnected(null);
            binding.onServiceConnected(null,new android.os.Binder());
            if(binding.remote!=null)throw new AssertionError("replacement service lacks a tunnel");
            RealityClient.Binding fresh=new RealityClient.Binding();
            fresh.onServiceConnected(null,binder);
            if(fresh.remote==null)throw new AssertionError("fresh session");
            Log.i("VelaTest","Update metadata and binder replacement OK");
            next.packageName="wrong";
            if(Updates.valid(current,next))throw new AssertionError("wrong package");
            next.packageName=current.packageName;
            next.signatures=new android.content.pm.Signature[]{new android.content.pm.Signature(new byte[]{1})};
            if(Updates.valid(current,next))throw new AssertionError("wrong signer");
            if(!"Hysteria 2".equals(Bridge.prepare(hy,-1)))throw new AssertionError();
            String profile="[Interface]\nPrivateKey=AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAE=\nAddress=10.4.0.2/32\nJc=3\nJmin=10\nJmax=40\nRandomTrailers=on\nDisableCookies=on\n[Peer]\nPublicKey=AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAI=\nEndpoint=192.0.2.9:443\nAllowedIPs=0.0.0.0/0";
            byte[] raw=profile.getBytes(StandardCharsets.UTF_8);
            if(!"AmneziaWG".equals(Bridge.prepare(raw,-1)))throw new AssertionError();
            String encrypted=Vault.seal(raw), hyBlob=Vault.seal(hy);
            if(!Arrays.equals(raw,Vault.open(encrypted)))throw new AssertionError();
            byte[] altered=android.util.Base64.decode(encrypted,android.util.Base64.NO_WRAP);
            altered[altered.length-1]^=1;
            for(String bad:new String[]{"AA==",android.util.Base64.encodeToString(altered,android.util.Base64.NO_WRAP)}){
                try{Vault.open(bad);throw new AssertionError("damaged profile accepted");}
                catch(java.security.GeneralSecurityException expected){}
            }
            if(!Arrays.equals(raw,Vault.open(encrypted)))throw new AssertionError("original profile lost");
            String feedUrl=Vault.seal("https://example.org/private-test-token".getBytes(StandardCharsets.UTF_8));
            java.util.List<String[]> feed=new java.util.ArrayList<>();
            feed.add(new String[]{"north","North","Hysteria 2",hyBlob});
            feed.add(new String[]{"south","South","Hysteria 2",hyBlob});
            a.feeds.apply(feedUrl,feed);
            if(a.selected()!=1||a.prefs.getInt("count",0)!=3||!a.prefs.contains("data3"))throw new AssertionError("subscription import");
            a.prefs.edit().putString("name2","Custom").putInt("selected",2).commit();
            feed.remove(1);
            String nextBlob=Vault.seal(hy);
            feed.get(0)[3]=nextBlob;
            a.feeds.apply(feedUrl,feed);
            if(!nextBlob.equals(a.prefs.getString("data2",""))||!"Custom".equals(a.prefs.getString("name2",""))||a.prefs.contains("data3"))throw new AssertionError("subscription refresh");
            a.feeds.detach();
            if(a.prefs.contains("feedUrl")||!a.prefs.contains("data2")||a.prefs.contains("feedKey2"))throw new AssertionError("subscription detach");
            if(Bridge.subscription("http://127.0.0.1/".getBytes(StandardCharsets.UTF_8),0)!=null)throw new AssertionError("unsafe feed");
            Log.i("VelaTest","Subscription refresh and detach OK");
            a.prefs.edit().remove("protocol1").putString("data1",encrypted).putString("name1","AmneziaWG").putString("data2",hyBlob).putString("name2","Hysteria 2").putInt("count",2)
                .putInt("selected",1).putInt("theme",1).putInt("dns",2).commit();
            a.ui.reload();
            if(!"AmneziaWG".equals(a.protocol(1))||!"Hysteria 2".equals(a.protocol(2)))throw new AssertionError("profile labels");
            int secure=android.view.WindowManager.LayoutParams.FLAG_SECURE;
            if((a.getWindow().getAttributes().flags&secure)!=0)throw new AssertionError("screenshots blocked");
            if(VpnService.prepare(a)!=null)throw new AssertionError("permission");
            byte[] xt="vless://12345678-1234-1234-1234-123456789abc@192.0.2.9:443?type=xhttp&security=tls&sni=example.com&fp=firefox&alpn=h2&mode=auto&path=%2Ftest".getBytes(StandardCharsets.UTF_8);
            if(!"VLESS XHTTP TLS".equals(Bridge.prepare(xt,-1))||!"192.0.2.9".equals(Bridge.prepare(xt,-6)))throw new AssertionError("XHTTP profile");
            Log.i("VelaTest","XHTTP TLS import OK");
            byte[] xr=("vless://12345678-1234-1234-1234-123456789abc@192.0.2.9:443?security=reality&sni=example.com&pbk=eHh4eHh4eHh4eHh4eHh4eHh4eHh4eHh4eHh4eHh4eHg&sid=aabb&flow=xtls-rprx-vision#Test").getBytes(StandardCharsets.UTF_8);
            if(!"VLESS REALITY".equals(Bridge.prepare(xr,-1))||!"192.0.2.9".equals(Bridge.prepare(xr,-6)))throw new AssertionError("VLESS profile");
            a.prefs.edit().putString("coldXr",Vault.seal(xr)).putString("data3",Vault.seal(xr)).putString("name3","Test").putString("protocol3","VLESS REALITY").putInt("count",3).commit();
            a.toggle();
            a.timer.postDelayed(new Runnable(){
              int tries=0, cycles=0;
              public void run(){
                a.refresh();
                if(!a.last.contains("VPN активен") && ++tries<30){
                    a.timer.postDelayed(this,1000);
                    return;
                }
                Log.i("VelaTest",a.last);
                if(!a.active||!a.last.contains("VPN активен"))return;
                if(tries<100&&cycles==0){
                    tries=100;
                    a.last="";
                    a.startService(new Intent(a,Tunnel.class).setAction("status"));
                    a.timer.postDelayed(this,1200);return;
                }
                if(cycles==2){
                    if(!a.last.contains("Hysteria 2"))throw new AssertionError("wrong engine");
                    if(a.health!=1){
                        if(++tries>20)throw new AssertionError("DoH through QUIC not confirmed");
                        a.timer.postDelayed(this,800);return;
                    }
                    Log.i("VelaTest","DoH through QUIC OK");
                    afterProbe=()->a.timer.postDelayed(()->{a.refresh();stop();},800);
                    a.startActivityForResult(new Intent().setClassName("app.velaroute.probe","app.velaroute.probe.Probe"),88);
                    return;
                }
                if(cycles==3&&(!a.last.contains("VLESS REALITY")||a.health==1))throw new AssertionError("wrong engine or false connectivity");
                stop();
              }
              void stop(){
                sample("UI-"+cycles);
                a.timer.postDelayed(this::finishStop,1700);
              }
              void finishStop(){
                a.toggle();
                a.timer.postDelayed(()->{
                    a.refresh();
                    if(a.active)return;
                    String times=a.timings();
                    java.util.regex.Matcher metrics=java.util.regex.Pattern.compile("(Запуск TUN|Отключение|Подтверждение связи) · ([0-9]+) мс").matcher(times);
                    java.util.Set<String> stages=new java.util.HashSet<>();
                    while(metrics.find()&&stages.add(metrics.group(1)))
                        Log.i("VelaTest","Timing cycle="+cycles+" "+metrics.group());
                    if(!times.contains("Запуск TUN")||!times.contains("Отключение"))throw new AssertionError("Missing connection timing");
                    android.net.ConnectivityManager cm=a.getSystemService(android.net.ConnectivityManager.class);
                    for(android.net.Network n:cm.getAllNetworks()){
                        android.net.NetworkCapabilities caps=cm.getNetworkCapabilities(n);
                        if(caps!=null&&caps.hasTransport(android.net.NetworkCapabilities.TRANSPORT_VPN))throw new AssertionError("VPN still registered");
                    }
                    if(++cycles==2){a.prefs.edit().putInt("selected",2).commit();a.ui.reload();}
                    if(cycles==3){a.prefs.edit().putInt("selected",3).commit();a.ui.reload();}
                    if(cycles<4){a.prefs.edit().remove("timings").apply();tries=0;a.toggle();a.timer.postDelayed(this,2000);return;}
                    a.prefs.edit().putInt("selected",2).putInt("count",2).remove("name3").remove("data3").remove("protocol3").commit();
                    Log.i("VelaTest","VLESS REALITY TUN start and stop OK");
                    a.prefs.edit().putInt("theme",2).apply();a.ui.reload();
                    importFixture(a);
                    Log.i("VelaTest","PASS");
                },cycles==2?32000:2500);
              }
            },2000);
        }catch(Exception e){throw new AssertionError(e);}
    }
}
