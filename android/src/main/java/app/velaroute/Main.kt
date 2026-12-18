package app.velaroute

import android.app.*
import android.content.*
import android.os.*
import android.widget.*
import android.view.View
import android.net.Uri
import android.provider.Settings
import androidx.core.view.ViewCompat
import androidx.core.view.WindowInsetsCompat
import com.google.android.material.progressindicator.LinearProgressIndicator
import android.view.WindowManager
import java.util.concurrent.Executors
import android.net.VpnService
import uniffi.velaroute.tunConfig
import bridge.Bridge
import uniffi.velaroute.config

class Main: Activity() {
    private val label by lazy { findViewById<TextView>(R.id.status) }
    private val refresh = Runnable {
        label.text=Proxy.state
        findViewById<TextView>(R.id.update_status).text=Updater.message.ifEmpty { getString(R.string.update_idle) }
    }
    @Volatile private var found:Found?=null
    override fun onCreate(savedInstanceState:Bundle?) {
        super.onCreate(savedInstanceState)
        window.addFlags(WindowManager.LayoutParams.FLAG_SECURE)
        setContentView(R.layout.main)
        ViewCompat.setOnApplyWindowInsetsListener(findViewById(R.id.root)) { v, insets ->
            val bars=insets.getInsets(WindowInsetsCompat.Type.systemBars() or WindowInsetsCompat.Type.displayCutout())
            v.setPadding(bars.left,bars.top,bars.right,bars.bottom)
            insets
        }
        if(Build.VERSION.SDK_INT>=33 && checkSelfPermission(android.Manifest.permission.POST_NOTIFICATIONS)!=0)
            requestPermissions(arrayOf(android.Manifest.permission.POST_NOTIFICATIONS),10)
        val input=findViewById<EditText>(R.id.link)
        findViewById<View>(R.id.start).setOnClickListener {
            Proxy.pending.set(input.text.toString())
            input.text.clear()
            stopService(Intent(this,Tunnel::class.java))
            startForegroundService(Intent(this,Proxy::class.java))
        }
        findViewById<View>(R.id.stop).setOnClickListener {
            stopService(Intent(this,Proxy::class.java));stopService(Intent(this,Tunnel::class.java))
        }
        findViewById<View>(R.id.copy).setOnClickListener {
            Proxy.serial.execute {
                try {
                    val (user,pass)=Secrets.read(applicationContext)
                    runOnUiThread {
                        if(isFinishing || isDestroyed || !hasWindowFocus()) return@runOnUiThread
                        val clip=ClipData.newPlainText("VelaRoute",user+":"+pass)
                        clip.description.extras=PersistableBundle().apply {
                            putBoolean("android.content.extra.IS_SENSITIVE",true)
                        }
                        getSystemService(ClipboardManager::class.java).setPrimaryClip(clip)
                    }
                } catch(e:Exception){Proxy.show("Ошибка хранилища")}
            }
        }
        findViewById<View>(R.id.tun).setOnClickListener {
            Proxy.pending.set(input.text.toString())
            input.text.clear()
            val consent=VpnService.prepare(this@Main)
            if(consent==null) launchTun() else startActivityForResult(consent,20)
        }
        findViewById<View>(R.id.update_check).setOnClickListener { checkUpdate() }
        findViewById<View>(R.id.update_install).setOnClickListener { installUpdate() }
    }
    private fun checkUpdate(){
        findViewById<View>(R.id.update_install).visibility=View.GONE
        found=null
        Updater.show("Проверка…")
        Updater.io.execute {
            try {
                val current=packageManager.getPackageInfo(packageName,0).versionName ?: ""
                val f=Updater.check(current)
                found=f
                if(f==null) Updater.show("Установлена последняя версия")
                else {
                    Updater.show("Доступна версия "+f.tag)
                    runOnUiThread { findViewById<View>(R.id.update_install).visibility=View.VISIBLE }
                }
            } catch(e:Exception){
                Updater.show(e.message ?: "Не удалось проверить обновления")
            }
        }
    }
    private fun installUpdate(){
        val f=found ?: return
        if(!packageManager.canRequestPackageInstalls()){
            Updater.show("Разрешите установку из VelaRoute в настройках и нажмите снова")
            startActivity(Intent(Settings.ACTION_MANAGE_UNKNOWN_APP_SOURCES,Uri.parse("package:"+packageName)))
            return
        }
        val bar=findViewById<LinearProgressIndicator>(R.id.update_progress)
        bar.progress=0
        bar.visibility=View.VISIBLE
        findViewById<View>(R.id.update_install).isEnabled=false
        Updater.io.execute {
            try {
                Updater.show("Загрузка "+f.tag)
                val file=Updater.download(applicationContext,f){ p -> runOnUiThread { bar.progress=p } }
                Updater.verify(applicationContext,file)
                Updater.show("Передано системному установщику")
                Updater.install(applicationContext,file)
            } catch(e:Exception){
                Updater.show(e.message ?: "Не удалось обновить")
            } finally {
                runOnUiThread {
                    bar.visibility=View.GONE
                    findViewById<View>(R.id.update_install).isEnabled=true
                }
            }
        }
    }
    private fun launchTun(){
        stopService(Intent(this,Proxy::class.java))
        startForegroundService(Intent(this,Tunnel::class.java))
    }
    override fun onActivityResult(requestCode:Int,resultCode:Int,data:Intent?){
        super.onActivityResult(requestCode,resultCode,data)
        if(requestCode==20){
            if(resultCode==RESULT_OK) launchTun() else Proxy.pending.set(null)
        }
    }
    override fun onStart(){
        super.onStart()
        Proxy.listener=refresh
        Updater.listener=refresh
        refresh.run()
    }
    override fun onStop(){Proxy.listener=null;Updater.listener=null;super.onStop()}
}

class Proxy:Service(){
    companion object {
        val pending=java.util.concurrent.atomic.AtomicReference<String>()
        val serial=Executors.newSingleThreadExecutor()
        @Volatile var state="Отключено"
        var listener:Runnable?=null
        fun show(msg:String){
            state=msg
            Handler(Looper.getMainLooper()).post {listener?.run()}
        }
    }
    override fun onBind(intent:Intent?)=null
    override fun onStartCommand(intent:Intent?,flags:Int,id:Int):Int{
        if(intent?.action=="stop"){stopSelf();return START_NOT_STICKY}
        val link=pending.getAndSet(null) ?: return START_NOT_STICKY
        val nm=getSystemService(NotificationManager::class.java)
        nm.createNotificationChannel(NotificationChannel("proxy","Proxy",NotificationManager.IMPORTANCE_LOW))
        val stop=PendingIntent.getService(this,1,Intent(this,Proxy::class.java).setAction("stop"),PendingIntent.FLAG_IMMUTABLE)
        startForeground(1,Notification.Builder(this,"proxy").setSmallIcon(android.R.drawable.ic_lock_lock)
            .setContentTitle("VelaRoute · Proxy").setOngoing(true)
            .addAction(android.R.drawable.ic_delete,"Отключить",stop).build())
        serial.execute {
            show("Запуск…")
            try {
                Bridge.stop()
                val (user,pass)=Secrets.read(this)
                val json=config(link,10808u.toUShort(),user,pass) ?: error("invalid")
                Bridge.start(json)
                show("Локальный прокси запущен. Сервер не проверен.\n127.0.0.1 · SOCKS5 10808 · HTTP 10809")
            }catch(e:Exception){show("Ошибка профиля или запуска Xray");stopSelf(id)}
        }
        return START_NOT_STICKY
    }
    override fun onDestroy(){
        serial.execute {Bridge.stop();if(!state.startsWith("Ошибка"))show("Отключено")}
        super.onDestroy()
    }
}

class Tunnel:VpnService(){
    private var device:ParcelFileDescriptor?=null
    override fun onStartCommand(intent:Intent?,flags:Int,id:Int):Int{
        if(intent?.action=="stop"){stopSelf();return START_NOT_STICKY}
        val link=Proxy.pending.getAndSet(null) ?: run {stopSelf();return START_NOT_STICKY}
        getSystemService(NotificationManager::class.java).createNotificationChannel(
            NotificationChannel("vpn","VPN",NotificationManager.IMPORTANCE_LOW))
        val stop=PendingIntent.getService(this,2,Intent(this,Tunnel::class.java).setAction("stop"),PendingIntent.FLAG_IMMUTABLE)
        startForeground(2,Notification.Builder(this,"vpn").setSmallIcon(android.R.drawable.ic_lock_lock)
            .setContentTitle("VelaRoute · TUN").setOngoing(true)
            .addAction(android.R.drawable.ic_delete,"Отключить",stop).build())
        Proxy.serial.execute {
            try {
                closeTunnel()
                val json=tunConfig(link) ?: error("profile")
                val fd=Builder().setSession("VelaRoute").setMtu(1400)
                    .addAddress("10.88.0.2",30).addAddress("fd88::2",126)
                    .addRoute("0.0.0.0",0).addRoute("::",0)
                    .addDnsServer("1.1.1.1").addDnsServer("2606:4700:4700::1111")
                    .addDisallowedApplication(packageName).establish() ?: error("vpn")
                device=fd
                Bridge.startTun(json,fd.fd.toLong())
                Proxy.show("TUN запущен. Связь с сервером не проверена.")
            } catch(e:Exception){
                closeTunnel()
                Proxy.show("Ошибка TUN")
                stopSelf(id)
            }
        }
        return START_NOT_STICKY
    }
    private fun closeTunnel(){Bridge.stop();device?.close();device=null}
    override fun onRevoke(){stopSelf()}
    override fun onDestroy(){
        Proxy.serial.execute {closeTunnel(); if(Proxy.state!="Ошибка TUN")Proxy.show("Отключено")}
        super.onDestroy()
    }
}
