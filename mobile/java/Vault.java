package app.velaroute.mobile;
import android.security.keystore.*;
import android.util.Base64;
import java.security.KeyStore;
import javax.crypto.*;
import javax.crypto.spec.GCMParameterSpec;
import java.util.Arrays;

final class Vault {
    static final String alias="VelaRoute.profiles";
    static synchronized Cipher cipher(int mode,byte[] data) throws Exception {
        KeyStore store=KeyStore.getInstance("AndroidKeyStore");
        store.load(null);
        if(!store.containsAlias(alias) && mode==Cipher.ENCRYPT_MODE){
            KeyGenerator g=KeyGenerator.getInstance("AES","AndroidKeyStore");
            g.init(new KeyGenParameterSpec.Builder(alias,KeyProperties.PURPOSE_ENCRYPT|KeyProperties.PURPOSE_DECRYPT)
                .setBlockModes("GCM").setEncryptionPaddings("NoPadding").setKeySize(256).build());
            g.generateKey();
        }
        Cipher c=Cipher.getInstance("AES/GCM/NoPadding");
        if(mode==Cipher.ENCRYPT_MODE)c.init(mode,store.getKey(alias,null));
        else c.init(mode,store.getKey(alias,null),new GCMParameterSpec(128,data,0,12));
        return c;
    }
    static String seal(byte[] plain)throws Exception {
        Cipher c=cipher(Cipher.ENCRYPT_MODE,null);
        byte[] out=Arrays.copyOf(c.getIV(),12+c.getOutputSize(plain.length));
        c.doFinal(plain,0,plain.length,out,12);
        return Base64.encodeToString(out,Base64.NO_WRAP);
    }
    static byte[] open(String value)throws Exception {
        byte[] data=Base64.decode(value,Base64.NO_WRAP);
        if(data.length<12+16)throw new java.security.GeneralSecurityException("Invalid profile length");
        return cipher(Cipher.DECRYPT_MODE,data).doFinal(data,12,data.length-12);
    }
}
