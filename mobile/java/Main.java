package app.velaroute.mobile;
import android.app.ActivityManager;
import android.content.*;
import android.net.VpnService;
import android.os.*;
import android.widget.Toast;
import androidx.activity.ComponentActivity;
import java.util.Arrays;
import java.io.*;
import java.nio.charset.StandardCharsets;

public final class Main extends ComponentActivity {
    final Updates updates=new Updates(this);
    final VelaUi ui=new VelaUi(this);
    SharedPreferences prefs;
    long locked;
    boolean active;
    String last="";
    final Handler timer=new Handler(Looper.getMainLooper());
    final Runnable tick=new Runnable(){
        public void run(){refresh();timer.postDelayed(this,900);}
    };
    final BroadcastReceiver events=new BroadcastReceiver(){
        public void onReceive(Context c,Intent i){
            last=i.getStringExtra("message");
            if(last==null)last="";
            refresh();
        }
    };

    public void onCreate(Bundle b){
        super.onCreate(b);
        prefs=getSharedPreferences("profiles",MODE_PRIVATE);
        ui.mount();
    }
    void toggle(){
        if(SystemClock.elapsedRealtime()<locked)return;
        if(active){
            locked=SystemClock.elapsedRealtime()+900;
            last="Отключение…";refresh();
            startService(new Intent(this,Tunnel.class).setAction("stop"));return;
        }
        if(!prefs.contains("data"+selected())){ui.add();return;}
        Intent ask=VpnService.prepare(this);
        if(ask==null)connect();else startActivityForResult(ask,1);
    }
    void file(){
        try{startActivityForResult(new Intent(Intent.ACTION_OPEN_DOCUMENT).setType("*/*").addCategory(Intent.CATEGORY_OPENABLE),2);}
        catch(ActivityNotFoundException e){toast("Нет приложения для выбора файлов");}
    }
    void remove(int id){
        if(active)return;
        int count=prefs.getInt("count",0);
        SharedPreferences.Editor edit=prefs.edit().remove("data"+id).remove("name"+id);
        if(selected()==id){
            int next=0;
            for(int j=1;j<=count;j++)if(j!=id&&prefs.contains("data"+j)){next=j;break;}
            edit.putInt("selected",next);
        }
        edit.apply();ui.reload();
    }
    String save(String name,String raw){
        byte[] data=raw.trim().getBytes(StandardCharsets.UTF_8);
        try{
            if(data.length>262144)return "Файл больше 256 КиБ";
            String type=Bridge.prepare(data,-1);
            if(type==null)return "Проверьте формат профиля";
            int id=prefs.getInt("count",0)+1;
            String title=name.trim();
            if(title.contains("://")||title.length()>64)return "Проверьте название";
            if(title.isEmpty())title=type+" №"+id;
            prefs.edit().putString("data"+id,Vault.seal(data)).putString("name"+id,title)
                .putInt("count",id).putInt("selected",active?selected():id).apply();
            ui.reload();return null;
        }catch(Exception|LinkageError e){return "Не удалось сохранить профиль";}
        finally{Arrays.fill(data,(byte)0);}
    }
    void toast(String msg){Toast.makeText(this,msg,Toast.LENGTH_LONG).show();}
    int selected(){return prefs.getInt("selected",0);}
    void connect(){
        String blob=prefs.getString("data"+selected(),null);if(blob==null)return;
        last="Подключение…";
        startForegroundService(new Intent(this,Tunnel.class).setAction("start").putExtra("blob",blob).putExtra("dns",prefs.getInt("dns",0)));
        locked=SystemClock.elapsedRealtime()+900;refresh();
    }
    protected void onActivityResult(int request,int result,Intent data){
        super.onActivityResult(request,result,data);
        if(request==37){updates.install(false);return;}
        if(result!=RESULT_OK)return;
        if(request==1){connect();return;}
        if(request==2&&data!=null&&data.getData()!=null){
            new Thread(()->{
                try(InputStream in=getContentResolver().openInputStream(data.getData())){
                    ByteArrayOutputStream buf=new ByteArrayOutputStream();byte[] part=new byte[4096];int r;
                    while((r=in.read(part))!=-1){if(buf.size()+r>262144)throw new IOException();buf.write(part,0,r);}
                    String raw=buf.toString("UTF-8");runOnUiThread(()->{if(!isDestroyed())ui.editor(raw);});
                }catch(Exception e){runOnUiThread(()->toast("Не удалось прочитать файл до 256 КиБ"));}
            }).start();
        }
    }
    void refresh(){
        active=false;
        for(ActivityManager.RunningServiceInfo item:getSystemService(ActivityManager.class).getRunningServices(50))
            if(item.service.getClassName().equals(Tunnel.class.getName())&&item.started)active=true;
        boolean busy=SystemClock.elapsedRealtime()<locked;
        if(!active&&!busy&&!last.startsWith("Не удалось")&&!last.startsWith("Движок"))last="";
        ui.report(active,last,busy);
    }
    protected void onResume(){
        super.onResume();
        if(Build.VERSION.SDK_INT>=33)registerReceiver(events,new IntentFilter(Tunnel.EVENT),RECEIVER_NOT_EXPORTED);
        else registerReceiver(events,new IntentFilter(Tunnel.EVENT));
        tick.run();
    }
    protected void onPause(){timer.removeCallbacks(tick);unregisterReceiver(events);super.onPause();}
}
