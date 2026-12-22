package app.velaroute.mobile;

import android.app.Service;
import android.content.Intent;
import android.os.IBinder;
import android.os.ParcelFileDescriptor;
import java.io.IOException;
import java.util.Arrays;

// Only the private Xray process loads libreality.so. Never load Bridge here.
public final class RealityService extends Service {
    private final IReality.Stub binder=new IReality.Stub(){
        public synchronized boolean open(byte[] profile,ParcelFileDescriptor tun,String ip,String dns){
            try(ParcelFileDescriptor owned=tun){
                if(profile==null||owned==null||ip==null||dns==null)return false;
                return Reality.start(profile,owned.getFd(),ip,dns);
            }catch(IOException|LinkageError e){return false;}
            finally{if(profile!=null)Arrays.fill(profile,(byte)0);}
        }
        public synchronized void shutdown(){Reality.stop();}
        public int health(){return Reality.health();}
        public byte[] exitInfo(){return Reality.exitInfo();}
    };
    public IBinder onBind(Intent intent){return binder;}
    public boolean onUnbind(Intent intent){
        try{binder.shutdown();}catch(android.os.RemoteException|LinkageError ignored){}
        return false;
    }
}
