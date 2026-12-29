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
            }while(android.os.SystemClock.elapsedRealtime()-begin<180000);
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

    // Independent UID, with direct connectivity proved on both sides of the failure.
    private void checkGuard(boolean blocked)throws Exception{
        android.net.ConnectivityManager cm=getSystemService(android.net.ConnectivityManager.class);
        android.net.Network net=cm.getActiveNetwork();
        android.net.NetworkCapabilities caps=cm.getNetworkCapabilities(net);
        if(caps==null||caps.hasTransport(android.net.NetworkCapabilities.TRANSPORT_VPN)!=blocked)
            throw new AssertionError("unexpected network for guard test");
        if(blocked){
            boolean v4=false,v6=false;
            for(android.net.RouteInfo route:cm.getLinkProperties(net).getRoutes()){
                if(!route.isDefaultRoute())continue;
                if(route.getDestination().getAddress() instanceof Inet4Address)v4=true;
                else v6=true;
            }
            if(!v4||!v6)throw new AssertionError("missing default VPN route");
        }
        InetSocketAddress host=new InetSocketAddress("10.0.2.2",38083);
        try(Socket tcp=new Socket()){
            try{
                tcp.connect(host,1800);
                if(blocked)throw new AssertionError("direct TCP connected");
                tcp.setSoTimeout(2000);
                if(tcp.getInputStream().read()!=42)throw new AssertionError("wrong TCP server");
            }catch(SocketTimeoutException timeout){if(!blocked)throw timeout;}
        }
        try(DatagramSocket udp=new DatagramSocket()){
            udp.setSoTimeout(1800);
            udp.send(new DatagramPacket(new byte[]{42},1,host));
            DatagramPacket reply=new DatagramPacket(new byte[8],8);
            try{
                udp.receive(reply);
                if(blocked||reply.getLength()!=1||reply.getData()[0]!=42)throw new AssertionError("unexpected UDP reply");
            }catch(SocketTimeoutException timeout){if(!blocked)throw timeout;}
        }
        if(!net.equals(cm.getActiveNetwork()))throw new AssertionError("network changed during guard test");
    }

    private void checkTunnelDNS()throws Exception{
        android.net.ConnectivityManager cm=getSystemService(android.net.ConnectivityManager.class);
        android.net.Network net=cm.getActiveNetwork();
        if(net==null||!cm.getNetworkCapabilities(net).hasTransport(android.net.NetworkCapabilities.TRANSPORT_VPN))
            throw new AssertionError("probe outside VPN");
        java.util.List<InetAddress> actual=cm.getLinkProperties(net).getDnsServers();
        java.util.List<InetAddress> expected=Arrays.asList(InetAddress.getByName("9.9.9.9"),InetAddress.getByName("2620:fe::fe"));
        if(!actual.containsAll(expected)||!expected.containsAll(actual))throw new AssertionError("unexpected VPN DNS");
        Log.i("VelaTest","VPN DNS IPv4 and IPv6 OK");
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
                if(getIntent().hasExtra("guardProbe")){
                    boolean blocked=getIntent().getBooleanExtra("guardProbe",false);
                    checkGuard(blocked);
                    Log.i("VelaTest",blocked?"Guard blocked TCP and UDP":"Guard direct control OK");
                    runOnUiThread(()->{setResult(RESULT_OK);finish();});
                    return;
                }
                checkTunnelDNS();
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
