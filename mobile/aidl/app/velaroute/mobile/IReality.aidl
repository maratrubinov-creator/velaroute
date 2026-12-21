package app.velaroute.mobile;
import android.os.ParcelFileDescriptor;

interface IReality {
    boolean open(in byte[] profile, in ParcelFileDescriptor tun, String endpoint, String dns);
    void shutdown();
    int health();
    byte[] exitInfo();
}
