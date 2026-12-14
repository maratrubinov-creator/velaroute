package app.velaroute

import android.app.*
import android.content.*
import android.os.*
import android.widget.*
import android.view.WindowManager
import android.text.InputType
import java.util.concurrent.Executors
import java.util.UUID
import bridge.Bridge
import uniffi.velaroute.config

class Main: Activity() {
    private val label by lazy { TextView(this) }
    private val refresh = Runnable { label.text=Proxy.state }
    override fun onCreate(savedInstanceState:Bundle?) {
        super.onCreate(savedInstanceState)
        window.addFlags(WindowManager.LayoutParams.FLAG_SECURE)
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
                    startForegroundService(Intent(context,Proxy::class.java))
                }
            })
            addView(Button(context).apply {
                text="Отключить"
                setOnClickListener { stopService(Intent(context,Proxy::class.java)) }
            })
            addView(label)
        })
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
                val pass=UUID.randomUUID().toString()
                val json=config(link,10808u.toUShort(),"vela",pass) ?: error("invalid")
                Bridge.start(json)
                show("Локальный прокси запущен. Сервер не проверен.\n127.0.0.1 · SOCKS5 10808 · HTTP 10809\nvela\n"+pass)
            }catch(e:Exception){show("Ошибка профиля или запуска Xray");stopSelf(id)}
        }
        return START_NOT_STICKY
    }
    override fun onDestroy(){
        serial.execute {Bridge.stop();if(!state.startsWith("Ошибка"))show("Отключено")}
        super.onDestroy()
    }
}
