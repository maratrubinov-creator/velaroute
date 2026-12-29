package app.velaroute.mobile;

import android.content.SharedPreferences;
import java.nio.charset.StandardCharsets;
import java.util.*;
import org.json.*;

final class Subscriptions {
    private final Main a;
    private static boolean busy;
    private static long retry;
    Subscriptions(Main a){this.a=a;}
    private SharedPreferences prefs(){return a.prefs;}
    private boolean connected(){return a.active||a.locked!=0||QuickVpn.running(a);}
    void tick(){
        if(busy||!prefs().contains("feedUrl")||a.active||a.locked!=0)return;
        long now=System.currentTimeMillis();
        if(now<retry||now-prefs().getLong("feedTime",0)<86400000L)return;
        retry=now+900000L;
        update(null,true);
    }
    void detach(){
        if(busy||connected()){a.toast("Дождитесь обновления и отключите VPN");return;}
        SharedPreferences.Editor e=prefs().edit().remove("feedUrl").remove("feedTime");
        for(String k:prefs().getAll().keySet())if(k.startsWith("feedKey"))e.remove(k);
        e.apply();a.ui.reload();a.toast("Подписка отключена. Профили сохранены");
    }
    void update(String input,boolean auto){
        if(busy||connected()){if(!auto)a.toast("Дождитесь обновления и отключите VPN");return;}
        if(input!=null&&prefs().contains("feedUrl")){a.toast("Сначала отключите прежнюю подписку в настройках");return;}
        final String old=prefs().getString("feedUrl",null);
        if(input==null&&old==null){a.toast("Сначала добавьте подписку");return;}
        final int dns=prefs().getInt("dns",0);
        busy=true;
        if(!auto)a.toast("Загрузка подписки…");
        new Thread(()->{
            try{
                byte[] url=input==null?Vault.open(old):input.trim().getBytes(StandardCharsets.UTF_8);
                byte[] result=Bridge.subscription(url,dns);
                if(result==null)throw new Exception();
                JSONObject response;
                try{response=new JSONObject(new String(result,StandardCharsets.UTF_8));}
                finally{Arrays.fill(result,(byte)0);}
                JSONArray entries=response.getJSONArray("Items");
                int skipped=response.getInt("SkippedXHTTP");
                if(entries.length()<1||skipped<0||skipped>64||entries.length()+skipped>64)throw new Exception();
                String sealed=Vault.seal(url);Arrays.fill(url,(byte)0);
                List<String[]> rows=new ArrayList<>();
                Map<String,Integer> counts=new HashMap<>();
                for(int i=0;i<entries.length();i++){
                    JSONObject item=entries.getJSONObject(i);
                    byte[] data=item.getString("Raw").getBytes(StandardCharsets.UTF_8);
                    String type=Bridge.prepare(data,-1);
                    if(type==null)throw new Exception();
                    String title=item.getString("Title");
                    String key=type+"\n"+title;
                    int n=counts.merge(key,1,Integer::sum);
                    rows.add(new String[]{key+"\n"+n,title+(n>1?" #"+n:""),type,Vault.seal(data)});
                    Arrays.fill(data,(byte)0);
                }
                a.runOnUiThread(()->{
                    busy=false;
                    if(a.isDestroyed()||connected()||!Objects.equals(old,prefs().getString("feedUrl",null))){
                        if(!auto&&!a.isDestroyed())a.toast("Обновление отложено");return;
                    }
                    apply(sealed,rows);
                    if(!auto)a.toast("Профилей в подписке: "+rows.size()+(skipped>0?". Пропущено XHTTP: "+skipped:""));
                });
            }catch(Exception|LinkageError e){
                a.runOnUiThread(()->{busy=false;if(!a.isDestroyed())a.toast("Подписка не обновлена. Проверьте HTTPS и формат профилей");});
            }
        },"Subscription").start();
    }
    void apply(String url,List<String[]> rows){
        int count=prefs().getInt("count",0),selected=a.selected();
        Map<String,Integer> prior=new HashMap<>();
        for(int i=1;i<=count;i++)if(prefs().contains("feedKey"+i))prior.put(prefs().getString("feedKey"+i,""),i);
        SharedPreferences.Editor edit=prefs().edit();
        for(String[] row:rows){
            Integer match=prior.remove(row[0]);
            int id=match==null?++count:match;
            if(match==null)edit.putString("name"+id,row[1]);
            edit.putString("feedKey"+id,row[0]).putString("protocol"+id,row[2]).putString("data"+id,row[3]);
            if(selected==0)selected=id;
        }
        for(int id:prior.values()){
            edit.remove("feedKey"+id);
            if(id!=selected)edit.remove("data"+id).remove("protocol"+id).remove("name"+id);
        }
        edit.putInt("count",count).putInt("selected",selected).putString("feedUrl",url)
            .putLong("feedTime",System.currentTimeMillis()).apply();
        a.ui.refreshedProfiles();
    }
}
