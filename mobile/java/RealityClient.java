package app.velaroute.mobile;

import android.content.*;
import android.os.*;
import java.util.concurrent.CountDownLatch;
import java.util.concurrent.TimeUnit;

// Tunnel serializes open/close on its VPN worker. Binding callbacks run on main.
final class RealityClient {
    private final Context context;
    private volatile Binding active;
    RealityClient(Context context){this.context=context;}
    static final class Binding implements ServiceConnection {
        final CountDownLatch ready=new CountDownLatch(1);
        volatile IReality remote;
        private boolean lost;
        public void onServiceConnected(ComponentName name,IBinder binder){
            // A replacement process has no TUN. Only a fresh open can restore it.
            if(!lost)remote=IReality.Stub.asInterface(binder);
            ready.countDown();
        }
        public void onServiceDisconnected(ComponentName name){lost=true;remote=null;ready.countDown();}
        public void onBindingDied(ComponentName name){onServiceDisconnected(name);}
        public void onNullBinding(ComponentName name){onServiceDisconnected(name);}
    }
    boolean open(byte[] data,ParcelFileDescriptor tun,String ip,String dns)throws InterruptedException{
        close();
        Binding b=new Binding();
        if(!context.bindService(new Intent(context,RealityService.class),b,Context.BIND_AUTO_CREATE))return false;
        active=b;
        boolean started=false;
        try{
            if(!b.ready.await(8,TimeUnit.SECONDS))return false;
            IReality remote=b.remote;
            started=remote!=null&&remote.open(data,tun,ip,dns)&&remote==b.remote;
            return started;
        }catch(RemoteException e){return false;}
        finally{if(!started)close();}
    }
    void close(){
        Binding b=active;active=null;
        if(b==null)return;
        try{IReality remote=b.remote;if(remote!=null)remote.shutdown();}
        catch(RemoteException ignored){}
        finally{context.unbindService(b);}
    }
    int health(){
        Binding b=active;IReality remote=b==null?null:b.remote;
        try{return remote==null?2:remote.health();}catch(RemoteException e){return 2;}
    }
    byte[] exitInfo(){
        Binding b=active;IReality remote=b==null?null:b.remote;
        try{return remote==null?null:remote.exitInfo();}catch(RemoteException e){return null;}
    }
}
