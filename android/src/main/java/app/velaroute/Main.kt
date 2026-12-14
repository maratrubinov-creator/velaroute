package app.velaroute

import android.app.*
import android.content.*
import android.os.*
import android.widget.*
import android.view.WindowManager
import android.text.InputType
import java.util.concurrent.Executors
import android.net.VpnService
import uniffi.velaroute.tunConfig
import bridge.Bridge
import uniffi.velaroute.config

class Main: Activity() {
    private val label by lazy { TextView(this) }
    private val refresh = Runnable { label.text=Proxy.state }
    override fun onCreate(savedInstanceState:Bundle?) {
        super.onCreate(savedInstanceState)
        window.addFlags(WindowManager.LayoutParams.FLAG_SECURE)
        if(Build.VERSION.SDK_INT>=33 && checkSelfPermission(android.Manifest.permission.POST_NOTIFICATIONS)!=0)
            requestPermissions(arrayOf(android.Manifest.permission.POST_NOTIFICATIONS),10)
        val input=EditText(this).apply {
            hint="vless://"
            inputType=InputType.TYPE_CLASS_TEXT or InputType.TYPE_TEXT_VARIATION_PASSWORD
            isSaveEnabled=false
        }
        setContentView(LinearLayout(this).apply {
            orientation=LinearLayout.VERTICAL
            setPadding(48,96,48,48)
            addView(TextView(context).apply { text="VelaRoute    /    REALITY Proxy"; textSize=22f })
            addView(input)
            addView(Button(context).apply {
                text="Запустить прокси"
                setOnClickListener {
                    Proxy.pending.set(input.text.toString())
                    input.text.clear()
                    stopService(Intent(context,Tunnel::class.java))
                    startForegroundService(Intent(context,Proxy::class.java))
                }
            })
            addView(Button(context).apply {
                text="Отключить"
                setOnClickListener { stopService(Intent(context,Proxy::class.java));stopService(Intent(context,Tunnel::class.java)) }
            })
            addView(Button(context).apply {
                text="Копировать логин и пароль"
                setOnClickListener {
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
            })
            addView(Button(context).apply {
                text="TUN · экспериментальный"
                setOnClickListener {
                    Proxy.pending.set(input.text.toString())
                    input.text.clear()
                    val consent=VpnService.prepare(this@Main)
                    if(consent==null) launchTun() else startActivityForResult(consent,20)
                }
            })
            addView(label)
        })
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
    override fun onStart(){super.onStart(); Proxy.listener=refresh; refresh.run()}
    override fun onStop(){Proxy.listener=null;super.onStop()}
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
