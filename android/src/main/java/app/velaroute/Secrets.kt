package app.velaroute

import android.content.Context
import android.security.keystore.KeyGenParameterSpec
import android.security.keystore.KeyProperties
import android.util.Base64
import java.security.KeyStore
import java.util.UUID
import javax.crypto.Cipher
import javax.crypto.KeyGenerator
import javax.crypto.SecretKey
import javax.crypto.spec.GCMParameterSpec

object Secrets {
    private const val alias = "velaroute.proxy.1"
    @Synchronized fun read(context: Context): Pair<String,String> {
        val prefs=context.getSharedPreferences("private",Context.MODE_PRIVATE)
        val store=KeyStore.getInstance("AndroidKeyStore").apply { load(null) }
        val key=store.getKey(alias,null) as? SecretKey ?: KeyGenerator.getInstance("AES","AndroidKeyStore").run {
            init(KeyGenParameterSpec.Builder(alias,KeyProperties.PURPOSE_ENCRYPT or KeyProperties.PURPOSE_DECRYPT)
                .setBlockModes(KeyProperties.BLOCK_MODE_GCM)
                .setEncryptionPaddings(KeyProperties.ENCRYPTION_PADDING_NONE).build())
            generateKey()
        }
        val cipher=Cipher.getInstance("AES/GCM/NoPadding")
        val stored=prefs.getString("credentials",null)
        val pair=if(stored==null){
            val plain="vela-"+UUID.randomUUID().toString().take(8)+":"+UUID.randomUUID()
            cipher.init(Cipher.ENCRYPT_MODE,key)
            check(cipher.iv.size==12)
            val bytes=cipher.iv+cipher.doFinal(plain.toByteArray())
            check(prefs.edit().putString("credentials",Base64.encodeToString(bytes,Base64.NO_WRAP)).commit())
            plain
        }else{
            val data=Base64.decode(stored,Base64.NO_WRAP)
            cipher.init(Cipher.DECRYPT_MODE,key,GCMParameterSpec(128,data,0,12))
            String(cipher.doFinal(data,12,data.size-12),Charsets.UTF_8)
        }
        return pair.substringBefore(':') to pair.substringAfter(':')
    }
}
