package app.velaroute.mobile;
import android.content.Intent;
import android.net.VpnService;
import java.nio.charset.StandardCharsets;
import java.util.Arrays;
import android.util.Log;

// Compiled only in the emulator fixture, never in the distributed APK.
final class Smoke {
    static boolean once;
    static void run(Main a) {
        if(once)return;
        once=true;
        try{
            byte[] hy="hy2://test@192.0.2.9:443?sni=example.org".getBytes(StandardCharsets.UTF_8);
            if(!"Hysteria 2".equals(Bridge.prepare(hy,-1)))throw new AssertionError();
            String profile="[Interface]\nPrivateKey=AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAE=\nAddress=10.4.0.2/32\nJc=3\nJmin=10\nJmax=40\nRandomTrailers=on\nDisableCookies=on\n[Peer]\nPublicKey=AAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAAI=\nEndpoint=192.0.2.9:443\nAllowedIPs=0.0.0.0/0";
            byte[] raw=profile.getBytes(StandardCharsets.UTF_8);
            if(!"AmneziaWG".equals(Bridge.prepare(raw,-1)))throw new AssertionError();
            String encrypted=Vault.seal(raw);
            if(!Arrays.equals(raw,Vault.open(encrypted)))throw new AssertionError();
            a.prefs.edit().putString("data1",encrypted).putString("name1","Test").putInt("count",1)
                .putInt("selected",1).putInt("theme",1).putInt("dns",2).commit();
            a.draw();
            int secure=android.view.WindowManager.LayoutParams.FLAG_SECURE;
            if((a.getWindow().getAttributes().flags&secure)!=0)throw new AssertionError("screenshots blocked");
            if(VpnService.prepare(a)!=null)throw new AssertionError("permission");
            a.toggle.performClick();
            a.timer.postDelayed(new Runnable(){
              int tries=0, cycles=0;
              public void run(){
                a.refresh();
                if(!a.last.contains("VPN активен") && ++tries<30){
                    a.timer.postDelayed(this,1000);
                    return;
                }
                Log.i("VelaTest",a.status.getText().toString());
                if(!a.active||!a.last.contains("VPN активен"))return;
                a.toggle.performClick();
                a.timer.postDelayed(()->{
                    a.refresh();
                    if(a.active)return;
                    android.net.ConnectivityManager cm=a.getSystemService(android.net.ConnectivityManager.class);
                    for(android.net.Network n:cm.getAllNetworks()){
                        android.net.NetworkCapabilities caps=cm.getNetworkCapabilities(n);
                        if(caps!=null&&caps.hasTransport(android.net.NetworkCapabilities.TRANSPORT_VPN))throw new AssertionError("VPN still registered");
                    }
                    if(++cycles<2){tries=0;a.toggle.performClick();a.timer.postDelayed(this,2000);return;}
                    Log.i("VelaTest","Two VPN start/stop cycles OK");
                    android.app.AlertDialog editor=a.editor("");
                    if((editor.getWindow().getAttributes().flags&secure)==0)throw new AssertionError("unprotected editor");
                    editor.dismiss();
                    Log.i("VelaTest","PASS");
                },2500);
              }
            },2000);
        }catch(Exception e){throw new AssertionError(e);}
    }
}
