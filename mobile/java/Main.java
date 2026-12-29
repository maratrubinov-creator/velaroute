package app.velaroute.mobile;
import android.content.*;
import android.net.VpnService;
import android.os.*;
import android.widget.Toast;
import androidx.activity.ComponentActivity;
import java.util.Arrays;
import java.io.*;
import java.nio.charset.StandardCharsets;

public final class Main extends ComponentActivity {
    final Subscriptions feeds=new Subscriptions(this);
    final Updates updates=new Updates(this);
    final VelaUi ui=new VelaUi(this);
    SharedPreferences prefs;
    long locked;
    boolean ending;
    long pressed,startedAt;
    String timings(){return prefs.getString("timings","Пока нет измерений");}
    void timing(String stage,long millis){
        rememberEvent(stage+" · "+millis+" мс");
    }
    private String network="",lastDiagnostic="";
    private void rememberEvent(String event){
        String prev=timings();
        String row=event+(network.isEmpty()?"":" · "+network);
        String[] lines=prev.split("\n");
        for(int i=0;i<Math.min(lines.length,7);i++)if(!lines[i].equals("Пока нет измерений"))row+="\n"+lines[i];
        prefs.edit().putString("timings",row).apply();
        ui.diagnostics(row);
    }
    int health;
    String stats="";
    private final java.util.concurrent.ExecutorService probes=java.util.concurrent.Executors.newFixedThreadPool(4);
    String profileHost(int id){
        String blob=prefs.getString("data"+id,null);
        if(blob==null)return "";
        try{
            byte[] raw=Vault.open(blob);
            try{
                String host=Bridge.prepare(raw,-6);
                return host==null?"":host;
            }finally{Arrays.fill(raw,(byte)0);}
        }catch(Exception|LinkageError ignored){return "";}
    }
    private boolean testingDNS;
    void testDNS(){
        if(testingDNS)return;
        if(active||locked!=0||QuickVpn.running(this)){toast("Сначала отключите VPN");return;}
        testingDNS=true;
        ui.dnsProgress(true);
        new Thread(()->{
            String message="Не удалось проверить DNS";
            try{
                byte[] result=Bridge.dnsReport();
                if(result!=null)message=new String(result,StandardCharsets.UTF_8);
            }catch(RuntimeException|LinkageError ignored){}
            String report=message;
            runOnUiThread(()->{
                testingDNS=false;
                if(isDestroyed())return;
                ui.dnsProgress(false);
                ui.dnsResult(active||QuickVpn.running(this)?"VPN уже включён. Повторите проверку после отключения.":report);
            });
        },"DNS check").start();
    }
    void ping(int id){
        final String blob=prefs.getString("data"+id,null);
        final int dns=prefs.getInt("dns",0);
        probes.execute(()->{
            String result="Нет ответа";
            try{
                byte[] raw=Vault.open(blob);
                String ip;
                try{ip=Bridge.prepare(raw,-2-dns);}finally{Arrays.fill(raw,(byte)0);}
                if(ip==null)result="Ошибка адреса";
                else{
                    java.net.InetAddress address=java.net.InetAddress.getByName(ip);
                    long t=SystemClock.elapsedRealtime();
                    if(address.isReachable(1500))result=Math.max(1,SystemClock.elapsedRealtime()-t)+" мс";
                }
            }catch(Exception|LinkageError ignored){}
            String label=result;
            runOnUiThread(()->{if(!isDestroyed()&&java.util.Objects.equals(blob,prefs.getString("data"+id,null)))ui.pingResult(id,label);});
        });
    }
    protected void onDestroy(){probes.shutdownNow();super.onDestroy();}
    String protocol(int id){
        String key="protocol"+id;
        String known=prefs.getString(key,null);if(known!=null)return known;
        try{
            byte[] raw=Vault.open(prefs.getString("data"+id,null));
            try{known=Bridge.prepare(raw,-1);}finally{Arrays.fill(raw,(byte)0);}
            if(known!=null){prefs.edit().putString(key,known).apply();return known;}
        }catch(Exception|LinkageError ignored){}
        return "Проверьте профиль";
    }
    boolean active;
    String last="";
    final Handler timer=new Handler(Looper.getMainLooper());
    final Runnable tick=new Runnable(){
        public void run(){refresh();feeds.tick();timer.postDelayed(this,ending||locked>0?100:1500);}
    };
    final BroadcastReceiver events=new BroadcastReceiver(){
        public void onReceive(Context c,Intent i){
            if(i.getBooleanExtra("closed",false)){
                if(ending&&pressed!=0)timing("Отключение",SystemClock.elapsedRealtime()-pressed);
                pressed=0;startedAt=0;locked=0;ending=false;active=false;stats="";health=0;
                if(!last.startsWith("Не удалось")&&!last.startsWith("Движок"))last="";
                ui.report(false,last,false,0,"");return;
            }
            if(ending)return;
            locked=0;
            health=i.getIntExtra("health",0);
            stats=i.getStringExtra("stats");if(stats==null)stats="";
            network=i.getStringExtra("networkType");
            if(network==null)network="";
            last=i.getStringExtra("message");
            if(last==null)last="";
            if(!last.equals(lastDiagnostic)){
                lastDiagnostic=last;
                if(last.startsWith("Не удалось")||last.startsWith("Движок")||last.startsWith("Нет сети")||last.startsWith("Смена сети")||health==2)
                    rememberEvent(last);
            }
            int handovers=i.getIntExtra("handovers",0);
            if(handovers>0)stats+=" · Смен сети: "+handovers;
            long ready=i.getLongExtra("tunReadyAt",0);
            long confirmed=i.getLongExtra("confirmedAt",0);
            if(pressed!=0&&ready>=pressed){
                timing("Запуск TUN",ready-pressed);pressed=0;
            }
            if(health==1&&startedAt!=0&&confirmed>=startedAt){
                timing("Подтверждение связи",confirmed-startedAt);startedAt=0;
            }
            active=true;
            ui.report(true,last,false,health,stats);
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
            ending=true;pressed=SystemClock.elapsedRealtime();locked=pressed+26000;
            timer.removeCallbacks(tick);timer.postDelayed(tick,100);
            last="Отключение…";refresh();
            try{startService(new Intent(this,Tunnel.class).setAction("stop"));}
            catch(IllegalStateException|SecurityException denied){
                locked=pressed=0;ending=false;
                last="Не удалось отправить команду остановки. Используйте уведомление VPN";
                rememberEvent(last);refresh();
            }
            return;
        }
        if(!prefs.contains("data"+selected())){ui.add();return;}
        Intent ask=VpnService.prepare(this);
        if(ask==null)connect();else startActivityForResult(ask,1);
    }
    void scan(){startActivityForResult(new Intent(this,QrScanner.class),3);}
    void pasteProfile(){
        String text=clipboard();
        if(!text.isEmpty())importProfile(text);
    }
    private void importProfile(String text){
        String raw=text.trim();
        if(raw.startsWith("\uFEFF"))raw=raw.substring(1).trim();
        if(raw.isEmpty()){toast("Нет данных для импорта");return;}
        if(raw.regionMatches(true,0,"https://",0,8)&&!raw.contains("\n")&&!raw.contains("\r")){
            feeds.update(raw,false);
            return;
        }
        String error=save("",raw);
        toast(error==null?"Профиль добавлен":error);
    }
    private String clipboard(){
        try{
            ClipData clip=getSystemService(ClipboardManager.class).getPrimaryClip();
            if(clip!=null&&clip.getItemCount()>0){
                ClipData.Item item=clip.getItemAt(0);
                CharSequence text=item.getText();
                if(text==null&&item.getUri()!=null&&!"content".equals(item.getUri().getScheme()))text=item.getUri().toString();
                if(text!=null&&!text.toString().trim().isEmpty()){
                    if(text.length()>262144||text.toString().getBytes(StandardCharsets.UTF_8).length>262144)
                        toast("Текст больше 256 КиБ");
                    else return text.toString().trim();
                    return "";
                }
            }
            toast("В буфере нет текста. Скопируйте ссылку или конфигурацию");
        }catch(RuntimeException denied){toast("Буфер недоступен. Скопируйте текст и повторите");}
        return "";
    }
    void file(){
        try{startActivityForResult(new Intent(Intent.ACTION_OPEN_DOCUMENT).setType("*/*").addCategory(Intent.CATEGORY_OPENABLE),2);}
        catch(ActivityNotFoundException e){toast("Нет приложения для выбора файлов");}
    }
    void remove(int id){
        if(active)return;
        int count=prefs.getInt("count",0);
        SharedPreferences.Editor edit=prefs.edit().remove("feedKey"+id).remove("data"+id).remove("name"+id).remove("protocol"+id);
        if(selected()==id){
            int next=0;
            for(int j=1;j<=count;j++)if(j!=id&&prefs.contains("data"+j)){next=j;break;}
            edit.putInt("selected",next).putBoolean("bootVpn",false);
        }
        edit.apply();ui.reload();
    }
    static boolean validTitle(String name){
        if(name.trim().length()>64||name.contains("://"))return false;
        return name.codePoints().noneMatch(c->Character.isISOControl(c)
            ||Character.getType(c)==Character.FORMAT
            ||Character.getType(c)==Character.LINE_SEPARATOR
            ||Character.getType(c)==Character.PARAGRAPH_SEPARATOR);
    }
    String save(String name,String raw){
        byte[] data=raw.trim().getBytes(StandardCharsets.UTF_8);
        try{
            if(data.length>262144)return "Файл больше 256 КиБ";
            String type=Bridge.prepare(data,-1);
            if(type==null)return "Проверьте формат профиля";
            int id=prefs.getInt("count",0)+1;
            String title=name.trim();
            if(!validTitle(name))return "Проверьте название";
            if(title.isEmpty())title=type+" №"+id;
            prefs.edit().putString("data"+id,Vault.seal(data)).putString("name"+id,title).putString("protocol"+id,type)
                .putInt("count",id).putInt("selected",active?selected():id).apply();
            ui.reload();return null;
        }catch(Exception|LinkageError e){return "Не удалось сохранить профиль";}
        finally{Arrays.fill(data,(byte)0);}
    }
    void toast(String msg){Toast.makeText(this,msg,Toast.LENGTH_LONG).show();}
    int selected(){return prefs.getInt("selected",0);}
    void connect(){
        String blob=prefs.getString("data"+selected(),null);if(blob==null)return;
        pressed=startedAt=SystemClock.elapsedRealtime();
        lastDiagnostic="";network="";last="Подключение…";
        try{QuickVpn.start(this,prefs);}
        catch(IllegalStateException|SecurityException denied){
            pressed=startedAt=0;
            last="Не удалось запустить службу VPN. Проверьте разрешение и ограничения Android";
            rememberEvent(last);refresh();return;
        }
        locked=pressed+3000;refresh();timer.removeCallbacks(tick);timer.postDelayed(tick,100);
    }
    protected void onActivityResult(int request,int result,Intent data){
        super.onActivityResult(request,result,data);
        if(request==37){updates.afterPermission();return;}
        if(result!=RESULT_OK){
            if(request==1){
                last="Не удалось подключиться без разрешения Android на VPN";
                network="";rememberEvent(last);refresh();
            }
            return;
        }
        if(request==1){connect();return;}
        if(request==3&&data!=null){
            String value=data.getStringExtra("profile");
            if(value!=null)importProfile(value);
            return;
        }
        if(request==2&&data!=null&&data.getData()!=null){
            new Thread(()->{
                try(InputStream in=getContentResolver().openInputStream(data.getData())){
                    ByteArrayOutputStream buf=new ByteArrayOutputStream();byte[] part=new byte[4096];int r;
                    while((r=in.read(part))!=-1){if(buf.size()+r>262144)throw new IOException();buf.write(part,0,r);}
                    String raw=buf.toString("UTF-8");runOnUiThread(()->{if(!isDestroyed())importProfile(raw);});
                }catch(Exception e){runOnUiThread(()->toast("Не удалось прочитать файл до 256 КиБ"));}
            }).start();
        }
    }
    void refresh(){
        active=QuickVpn.running(this);
        if(ending&&!active&&pressed!=0){
            timing("Отключение",SystemClock.elapsedRealtime()-pressed);
            pressed=0;startedAt=0;
        }
        if((ending&&!active)||SystemClock.elapsedRealtime()>=locked){locked=0;ending=false;}
        boolean busy=locked!=0;
        if(!active&&!busy&&!last.startsWith("Не удалось")&&!last.startsWith("Движок"))last="";
        if(!active){stats="";health=0;if(!busy){startedAt=0;pressed=0;}}
        ui.report(active,last,busy,health,stats);
    }
    protected void onResume(){
        super.onResume();
        androidx.core.content.ContextCompat.registerReceiver(this,events,new IntentFilter(Tunnel.EVENT),androidx.core.content.ContextCompat.RECEIVER_NOT_EXPORTED);
        refresh();
        if(active){
            last="";health=0;stats="";
            try{startService(new Intent(this,Tunnel.class).setAction("status"));}catch(IllegalStateException ignored){}
        }
        updates.attach();
        tick.run();
    }
    protected void onPause(){updates.detach();timer.removeCallbacks(tick);unregisterReceiver(events);super.onPause();}
}
