package app.velaroute.mobile;

final class Reality {
    static { System.loadLibrary("reality"); }
    static native boolean start(byte[] profile,int fd,String endpoint,String resolver);
    static native void stop();
    static native int health();
    static native byte[] exitInfo();
}
