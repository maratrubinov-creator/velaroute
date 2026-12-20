package app.velaroute.mobile;
import java.nio.charset.StandardCharsets;

final class Seed {
    static void run(Main a){
        try {
            byte[] data="hy2://test@192.0.2.9:443?sni=example.org".getBytes(StandardCharsets.UTF_8);
            if(!a.prefs.edit().putString("data1",Vault.seal(data)).putString("name1","Hysteria 2")
                .putInt("selected",1).putInt("count",1).putInt("dns",2).commit())throw new AssertionError();
            android.util.Log.i("VelaTest","SEEDED");
        }catch(Exception e){throw new AssertionError(e);}
    }
}
