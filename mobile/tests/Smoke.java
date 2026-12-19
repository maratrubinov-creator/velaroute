package app.velaroute.mobile;
import android.content.Intent;
import android.net.VpnService;
import java.nio.charset.StandardCharsets;
import java.util.Arrays;
import android.util.Log;

// Compiled only in the emulator fixture, never in the distributed APK.
final class Smoke {
    static boolean once;
    static void probe(int id){
        try(java.net.Socket socket=new java.net.Socket()){
            String ip=id%2==0?"192.0.2.11":"2001:db8::11";
            socket.connect(new java.net.InetSocketAddress(ip,38081),5000);
            socket.setSoTimeout(7000);
            byte[] data=new byte[65536],reply=new byte[data.length];
            new java.util.Random(id).nextBytes(data);
            java.io.DataInputStream in=new java.io.DataInputStream(socket.getInputStream());
            for(int i=0;i<4;i++){
                data[0]=(byte)i;
                socket.getOutputStream().write(data);
                in.readFully(reply);
                if(!Arrays.equals(data,reply))throw new AssertionError("payload");
            }
        }catch(Exception e){throw new AssertionError(e);}
    }
    static void run(Main a) {
        if(once)return;
        once=true;
        try{
            byte[] hy="hy2://test@192.0.2.9:443?sni=example.org".getBytes(StandardCharsets.UTF_8);
            android.content.pm.PackageInfo current=new Updates(a).installed();
            if(current.versionCode!=10009||!Arrays.equals(hy,Vault.open(a.prefs.getString("data1","")))||a.prefs.getInt("dns",0)!=2)
                throw new AssertionError("upgrade lost state");
            Log.i("VelaTest","UPGRADED");
            android.content.pm.PackageInfo next=new android.content.pm.PackageInfo();
            next.packageName=current.packageName;
            next.versionCode=current.versionCode;
            next.signatures=current.signatures.clone();
            if(Updates.valid(current,next))throw new AssertionError("same version");
            next.versionCode++;
            if(!Updates.valid(current,next))throw new AssertionError("upgrade");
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
            a.prefs.edit().putString("data1",encrypted).putString("name1","AmneziaWG").putString("data2",hyBlob).putString("name2","Hysteria 2").putInt("count",2)
                .putInt("selected",1).putInt("theme",1).putInt("dns",2).commit();
            a.ui.reload();
            int secure=android.view.WindowManager.LayoutParams.FLAG_SECURE;
            if((a.getWindow().getAttributes().flags&secure)!=0)throw new AssertionError("screenshots blocked");
            if(VpnService.prepare(a)!=null)throw new AssertionError("permission");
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
                    new Thread(()->{
                        Thread[] jobs=new Thread[6];
                        for(int i=0;i<jobs.length;i++){
                            final int id=i;
                            jobs[i]=new Thread(()->probe(id));
                            jobs[i].start();
                        }
                        try{for(Thread job:jobs)job.join();}catch(Exception e){throw new AssertionError(e);}
                        Log.i("VelaTest","Hysteria 2 IPv4 + IPv6 parallel TCP OK");
                        a.timer.post(this::stop);
                    }).start();
                    return;
                }
                stop();
              }
              void stop(){
                a.toggle();
                a.timer.postDelayed(()->{
                    a.refresh();
                    if(a.active)return;
                    android.net.ConnectivityManager cm=a.getSystemService(android.net.ConnectivityManager.class);
                    for(android.net.Network n:cm.getAllNetworks()){
                        android.net.NetworkCapabilities caps=cm.getNetworkCapabilities(n);
                        if(caps!=null&&caps.hasTransport(android.net.NetworkCapabilities.TRANSPORT_VPN))throw new AssertionError("VPN still registered");
                    }
                    if(++cycles==2){a.prefs.edit().putInt("selected",2).commit();a.ui.reload();}
                    if(cycles<3){tries=0;a.toggle();a.timer.postDelayed(this,2000);return;}
                    Log.i("VelaTest","Three VPN start/stop cycles OK");
                    a.prefs.edit().putInt("theme",2).apply();a.ui.reload();
                    Log.i("VelaTest","PASS");
                },2500);
              }
            },2000);
        }catch(Exception e){throw new AssertionError(e);}
    }
}
