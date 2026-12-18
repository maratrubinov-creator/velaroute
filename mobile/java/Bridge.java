package app.velaroute.mobile;
final class Bridge {
    static { System.loadLibrary("vela"); }
    static native String prepare(byte[] data,int mode);
    static native boolean connect(int fd);
}
