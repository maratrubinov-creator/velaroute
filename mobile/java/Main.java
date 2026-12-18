package app.velaroute.mobile;
import android.app.*;
import android.content.*;
import android.graphics.*;
import android.graphics.drawable.GradientDrawable;
import android.net.VpnService;
import android.os.*;
import android.view.*;
import android.widget.*;
import java.util.*;
import java.io.*;
import java.nio.charset.StandardCharsets;

public final class Main extends Activity {
    final Updates updates=new Updates(this);
    SharedPreferences prefs;
    LinearLayout page;
    TextView status;
    Button toggle;
    int ink, muted, card, blue, onBlue, bg;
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
    int dp(int n){return Math.round(n*getResources().getDisplayMetrics().density);}
    GradientDrawable rounded(int color){
        GradientDrawable shape=new GradientDrawable();shape.setCornerRadius(dp(28));shape.setColor(color);return shape;
    }
    void add(View v,int top){
        LinearLayout.LayoutParams lp=new LinearLayout.LayoutParams(-1,-2);lp.topMargin=dp(top);page.addView(v,lp);
    }
    TextView label(String s,int size,int color,int gap){
        TextView t=new TextView(this);t.setText(s);t.setTextSize(size);t.setTextColor(color);add(t,gap);return t;
    }
    Button button(String text,boolean primary,View.OnClickListener action){
        Button b=new Button(this);b.setText(text);b.setAllCaps(false);b.setTextSize(16);b.setMinHeight(dp(54));
        b.setBackground(rounded(primary?blue:card));b.setTextColor(primary?onBlue:ink);
        b.setOnClickListener(action);add(b,10);return b;
    }
    public void onCreate(Bundle b){
        super.onCreate(b);
        prefs=getSharedPreferences("profiles",MODE_PRIVATE);
        draw();
    }
    void draw(){
        int theme=prefs.getInt("theme",0);
        boolean dark=theme==1||theme==0&&(getResources().getConfiguration().uiMode&48)==32;
        ink=dark?0xffedf3ff:0xff152541;muted=dark?0xffa4b5cd:0xff50627b;
        card=dark?0xff1a2940:0xffffffff;blue=0xff255ce0;onBlue=Color.WHITE;
        bg=dark?0xff0d1729:0xffeff4fa;
        if(Build.VERSION.SDK_INT>=31){
            // Material You: tones of the wallpaper palette, with the fixed colours above as the fallback.
            ink=getColor(dark?android.R.color.system_neutral1_100:android.R.color.system_neutral1_900);
            muted=getColor(dark?android.R.color.system_neutral2_200:android.R.color.system_neutral2_700);
            card=getColor(dark?android.R.color.system_neutral1_800:android.R.color.system_neutral1_10);
            bg=getColor(dark?android.R.color.system_neutral1_900:android.R.color.system_neutral1_50);
            blue=getColor(dark?android.R.color.system_accent1_200:android.R.color.system_accent1_600);
            onBlue=getColor(dark?android.R.color.system_accent1_800:android.R.color.system_accent1_0);
        }
        ScrollView scroll=new ScrollView(this);
        scroll.setBackgroundColor(bg);
        scroll.setOnApplyWindowInsetsListener((v,in)->{
            v.setPadding(in.getSystemWindowInsetLeft(),in.getSystemWindowInsetTop(),in.getSystemWindowInsetRight(),in.getSystemWindowInsetBottom());return in;
        });
        page=new LinearLayout(this);page.setOrientation(LinearLayout.VERTICAL);page.setPadding(dp(22),dp(24),dp(22),dp(34));
        scroll.addView(page);setContentView(scroll);
        if(Build.VERSION.SDK_INT>=30&&getWindow().getInsetsController()!=null)getWindow().getInsetsController().setSystemBarsAppearance(dark?0:8,8);
        label("VelaRoute",32,ink,0).setTypeface(Typeface.DEFAULT_BOLD);
        label("ANDROID    /    0.8.0 (7)",11,muted,4);
        status=label("",19,ink,26);status.setBackground(rounded(card));status.setPadding(dp(18),dp(24),dp(18),dp(24));
        toggle=button("Подключить",true,v->{
            if(active){toggle.setEnabled(false);timer.postDelayed(()->toggle.setEnabled(true),900);startService(new Intent(this,Tunnel.class).setAction("stop"));last="";return;}
            if(!prefs.contains("data"+selected())){toast("Сначала добавьте профиль");return;}
            Intent ask=VpnService.prepare(this);
            if(ask==null)connect();else startActivityForResult(ask,1);
        });
        label("Профили",20,ink,26).setTypeface(Typeface.DEFAULT_BOLD);
        int count=prefs.getInt("count",0);
        for(int i=1;i<=count;i++){
            final int id=i;
            if(!prefs.contains("data"+i))continue;
            String name=prefs.getString("name"+i,"");
            Button row=button((selected()==i?"●   ":"○   ")+name,false,v->{
                if(active){toast("Сначала отключите VPN");return;}
                prefs.edit().putInt("selected",id).apply();draw();
            });
            row.setGravity(Gravity.START|Gravity.CENTER_VERTICAL);row.setPadding(dp(16),0,dp(16),0);
            row.setOnLongClickListener(v->{
                if(!active)new AlertDialog.Builder(this).setMessage("Удалить профиль «"+name+"»?").setPositiveButton("Удалить",(d,k)->{
                    SharedPreferences.Editor edit=prefs.edit().remove("data"+id).remove("name"+id);
                    if(selected()==id){
                        int next=0;
                        for(int j=1;j<=count;j++)if(j!=id&&prefs.contains("data"+j)){next=j;break;}
                        edit.putInt("selected",next);
                    }
                    edit.apply();draw();
                }).setNegativeButton("Отмена",null).show();
                return true;
            });
        }
        button("＋   Добавить профиль",false,v->new AlertDialog.Builder(this).setTitle("Импорт")
          .setItems(new String[]{"Вставить ссылку или конфигурацию","Открыть файл"},(d,k)->{
              if(k==0)editor("");
              else startActivityForResult(new Intent(Intent.ACTION_OPEN_DOCUMENT).setType("*/*").addCategory(Intent.CATEGORY_OPENABLE),2);
          }).show());
        label("Удерживайте профиль для удаления.",13,muted,8);
        label("Настройки",20,ink,24).setTypeface(Typeface.DEFAULT_BOLD);
        option("DNS","dns",new String[]{"Авто","Cloudflare","Quad9","Google Public DNS"});
        option("Тема","theme",new String[]{"Системная","Тёмная","Светлая"});
        button("Проверить обновления",false,v->updates.check());
        label("AmneziaWG 3.1  ·  Hysteria 2.14.1\nТрафик к IP сервера идёт напрямую. Изменения DNS применяются при следующем подключении.",13,muted,16);
        refresh();
    }
    void option(String title,String key,String[] labels){
        int value=prefs.getInt(key,0);
        button(title+"   ·   "+labels[value],false,v->new AlertDialog.Builder(this).setTitle(title)
         .setSingleChoiceItems(labels,value,(d,k)->{prefs.edit().putInt(key,k).apply();d.dismiss();draw();}).show());
    }
    AlertDialog editor(String raw){
        LinearLayout form=new LinearLayout(this);form.setOrientation(LinearLayout.VERTICAL);form.setPadding(dp(22),0,dp(22),0);
        EditText name=new EditText(this);name.setSingleLine();name.setHint("Название (необязательно)");form.addView(name);
        EditText field=new EditText(this);field.setHint("hy2://, vpn:// или [Interface]");field.setMaxLines(5);
        field.setInputType(0x20081);field.setSaveEnabled(false);field.setImportantForAutofill(View.IMPORTANT_FOR_AUTOFILL_NO);
        field.setText(raw);form.addView(field);
        AlertDialog dialog=new AlertDialog.Builder(this).setTitle("Новый профиль").setView(form)
         .setNegativeButton("Отмена",null).setPositiveButton("Сохранить",null).create();
        dialog.getWindow().addFlags(WindowManager.LayoutParams.FLAG_SECURE);
        dialog.show();
        dialog.getButton(-1).setOnClickListener(v->{
            byte[] data=field.getText().toString().trim().getBytes(StandardCharsets.UTF_8);
            try{
                if(data.length>262144){toast("Файл больше 256 КиБ");return;}
                String type=Bridge.prepare(data,-1);
                if(type==null){toast("Проверьте формат профиля");return;}
                int id=prefs.getInt("count",0)+1;
                String title=name.getText().toString().trim();
                if(title.contains("://")||title.length()>64){toast("Проверьте название");return;}
                if(title.isEmpty())title=type+" №"+id;
                prefs.edit().putString("data"+id,Vault.seal(data)).putString("name"+id,title)
                  .putInt("count",id).putInt("selected",active?selected():id).apply();
                dialog.dismiss();draw();
            }catch(Exception|LinkageError e){toast("Не удалось сохранить профиль");}
            finally{Arrays.fill(data,(byte)0);}
        });
        return dialog;
    }
    void toast(String msg){Toast.makeText(this,msg,Toast.LENGTH_LONG).show();}
    int selected(){return prefs.getInt("selected",0);}
    void connect(){
        String blob=prefs.getString("data"+selected(),null);if(blob==null)return;
        last="Подключение…";
        startForegroundService(new Intent(this,Tunnel.class).setAction("start").putExtra("blob",blob).putExtra("dns",prefs.getInt("dns",0)));
        toggle.setEnabled(false);timer.postDelayed(()->toggle.setEnabled(true),900);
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
                    String raw=buf.toString("UTF-8");runOnUiThread(()->{if(!isDestroyed())editor(raw);});
                }catch(Exception e){runOnUiThread(()->toast("Не удалось прочитать файл до 256 КиБ"));}
            }).start();
        }
    }
    void refresh(){
        active=false;
        for(ActivityManager.RunningServiceInfo item:getSystemService(ActivityManager.class).getRunningServices(50))
            if(item.service.getClassName().equals(Tunnel.class.getName())&&item.started)active=true;
        toggle.setText(active?"Отключить":"Подключить");
        if(!active&&last.contains("VPN активен"))last="";
        status.setText(active?(last.isEmpty()?"Служба VPN запущена":last):
            (last.startsWith("Не удалось")||last.startsWith("Движок")?last:"VPN отключён"));
    }
    protected void onResume(){
        super.onResume();
        if(Build.VERSION.SDK_INT>=33)registerReceiver(events,new IntentFilter(Tunnel.EVENT),RECEIVER_NOT_EXPORTED);
        else registerReceiver(events,new IntentFilter(Tunnel.EVENT));
        tick.run();
    }
    protected void onPause(){timer.removeCallbacks(tick);unregisterReceiver(events);super.onPause();}
}
