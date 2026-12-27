package app.velaroute.probe;
import android.app.Activity;
import android.os.Bundle;
import java.util.Arrays;
import java.net.*;
import android.util.Log;

// A separate UID exercises the real VPN exclusion policy.
public final class Probe extends Activity {
    static void probe(int id){
        try(java.net.Socket socket=new java.net.Socket()){
            String ip=id%2==0?"192.0.2.11":"2001:db8::11";
            socket.connect(new java.net.InetSocketAddress(ip,38081),5000);
            socket.setSoTimeout(7000);
            byte[] data=new byte[65536],reply=new byte[data.length];
            new java.util.Random(id).nextBytes(data);
            java.io.DataInputStream in=new java.io.DataInputStream(socket.getInputStream());
            long begin=android.os.SystemClock.elapsedRealtime();
            int i=0;
            do{
                data[0]=(byte)i;
                socket.getOutputStream().write(data);
                in.readFully(reply);
                if(!Arrays.equals(data,reply))throw new AssertionError("payload");
                i++;
                android.os.SystemClock.sleep(100);
            }while(android.os.SystemClock.elapsedRealtime()-begin<65000);
            Log.i("VelaTest","Sustained stream="+id+" replies="+i+" bytes="+((long)i*data.length));
        }catch(Exception e){throw new AssertionError(e);}
    }

    // Optional real-device test, deliberately outside the VPN service UID.
    private void liveCheck() throws Exception {
        android.net.ConnectivityManager cm=getSystemService(android.net.ConnectivityManager.class);
        android.net.Network vpn=cm.getActiveNetwork();
        android.net.NetworkCapabilities caps=vpn==null?null:cm.getNetworkCapabilities(vpn);
        if(caps==null||!caps.hasTransport(android.net.NetworkCapabilities.TRANSPORT_VPN))
            throw new java.io.IOException("No active VPN for probe");
        javax.net.ssl.HttpsURLConnection c=(javax.net.ssl.HttpsURLConnection)
            vpn.openConnection(new URL("https://example.com/"),Proxy.NO_PROXY);
        try{
            c.setConnectTimeout(6000);c.setReadTimeout(6000);
            c.setInstanceFollowRedirects(false);c.setUseCaches(false);
            if(c.getResponseCode()!=200)throw new java.io.IOException("HTTPS status");
            try(java.io.InputStream body=c.getInputStream()){
                if(body.read()<0)throw new java.io.IOException("Empty response");
            }
            if(!vpn.equals(cm.getActiveNetwork()))throw new java.io.IOException("Network changed");
        }finally{c.disconnect();}
    }

    public void onCreate(Bundle state){
        super.onCreate(state);
        new Thread(()->{
            try{
                if(getIntent().getBooleanExtra("live",false)){
                    try{liveCheck();Log.i("VelaTest","Live VPN HTTPS OK");}
                    catch(Exception failure){Log.e("VelaTest","Live VPN HTTPS failed");}
                    runOnUiThread(this::finish);
                    return;
                }
                Thread[] jobs=new Thread[6];
                for(int i=0;i<jobs.length;i++){
                    final int id=i;
                    jobs[i]=new Thread(()->probe(id));jobs[i].start();
                }
                for(Thread job:jobs)job.join();
                Log.i("VelaTest","Hysteria IPv4 and IPv6 parallel TCP OK");
                try(DatagramSocket udp=new DatagramSocket()){
                    udp.setSoTimeout(5000);
                    byte[] data=new byte[1100];
                    new java.util.Random(1).nextBytes(data);
                    udp.connect(InetAddress.getByName("192.0.2.11"),38082);
                    udp.send(new DatagramPacket(data,data.length));
                    DatagramPacket reply=new DatagramPacket(new byte[data.length],data.length);
                    udp.receive(reply);
                    if(reply.getLength()!=data.length||!Arrays.equals(data,reply.getData()))throw new AssertionError("UDP mismatch");
                }
                Log.i("VelaTest","Hysteria UDP echo OK");
                runOnUiThread(()->{setResult(RESULT_OK);finish();});
            }catch(Exception e){throw new AssertionError(e);}
        }).start();
    }
}
