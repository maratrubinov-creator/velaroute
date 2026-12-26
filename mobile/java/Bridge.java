package app.velaroute.mobile;
final class Bridge {
    static { System.loadLibrary("vela"); }
    static native String prepare(byte[] data,int mode);
    static native void beginAttempt();
    static native void cancelAttempt();
    static native void disconnect();
    static native int health();
    static native byte[] subscription(byte[] url,int mode);
    static native byte[] dnsReport();
    static native byte[] exitInfo();
    static native boolean connect(int fd);
}
