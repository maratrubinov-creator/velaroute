package app.velaroute.mobile;

import android.app.*;
import android.content.*;
import android.content.pm.*;
import android.net.Uri;
import android.provider.Settings;
import java.io.*;
import java.net.*;
import java.security.MessageDigest;
import java.util.concurrent.atomic.AtomicBoolean;
import javax.net.ssl.HttpsURLConnection;
import org.json.JSONObject;

final class Updates {
    static final String ROOT="https://github.com/maratrubinov-creator/velaroute/releases/";
    static final String APK="VelaRoute-Android-arm64-v8a.apk";
    static final AtomicBoolean busy=new AtomicBoolean();
    final Main a;
    Updates(Main activity){a=activity;}

    static void download(String url,OutputStream out,long limit)throws Exception{download(url,out,limit,null);}
    static void download(String url,OutputStream out,long limit,java.util.function.IntConsumer listener)throws Exception{
        for(int hops=0;hops<5;hops++){
            URL dest=new URL(url);
            if(!"https".equals(dest.getProtocol())||dest.getUserInfo()!=null||
               !(dest.getHost().equals("github.com")||dest.getHost().equals("api.github.com")||dest.getHost().equals("release-assets.githubusercontent.com")||
                 dest.getHost().equals("objects.githubusercontent.com")))throw new IOException();
            HttpsURLConnection c=(HttpsURLConnection)dest.openConnection();
            try{
                c.setInstanceFollowRedirects(false);c.setUseCaches(false);
                c.setConnectTimeout(12000);c.setReadTimeout(25000);
                int status=c.getResponseCode();
                if(status==301||status==302||status==303||status==307||status==308){
                    url=new URL(dest,c.getHeaderField("Location")).toString();continue;
                }
                if(status!=200||c.getContentLengthLong()>limit)throw new IOException();
                try(InputStream in=c.getInputStream()){
                    byte[] b=new byte[32768];int n,last=-1;long total=c.getContentLengthLong(),received=0;
                    while((n=in.read(b))!=-1){
                        if((limit-=n)<0)throw new IOException();
                        out.write(b,0,n);received+=n;
                        if(listener!=null&&total>0){
                            int percent=(int)(received*100/total);
                            if(last!=percent){listener.accept(percent);last=percent;}
                        }
                    }
                }
                return;
            }finally{c.disconnect();}
        }
        throw new IOException();
    }
    static String hash(File f)throws Exception{
        MessageDigest d=MessageDigest.getInstance("SHA-256");
        try(InputStream in=new FileInputStream(f)){
            byte[] b=new byte[32768];int n;
            while((n=in.read(b))!=-1)d.update(b,0,n);
        }
        StringBuilder s=new StringBuilder();
        for(byte b:d.digest())s.append(String.format(java.util.Locale.ROOT,"%02x",b&255));
        return s.toString();
    }
    static boolean valid(PackageInfo old,PackageInfo next){
        return next!=null&&old.packageName.equals(next.packageName)&&next.versionCode>old.versionCode
            &&old.signatures!=null&&old.signatures.length==1&&next.signatures!=null&&next.signatures.length==1
            &&old.signatures[0].equals(next.signatures[0]);
    }
    PackageInfo installed()throws Exception{
        return a.getPackageManager().getPackageInfo(a.getPackageName(),PackageManager.GET_SIGNATURES);
    }
    PackageInfo verify(File f)throws Exception{
        PackageInfo next=a.getPackageManager().getPackageArchiveInfo(f.getPath(),PackageManager.GET_SIGNATURES);
        if(!valid(installed(),next))throw new SecurityException();
        return next;
    }
    boolean alive(){return !a.isFinishing()&&!a.isDestroyed();}
    interface Result {void show(Updates current);}
    interface Task {Result work()throws Exception;}
    private static java.lang.ref.WeakReference<Updates> visible=new java.lang.ref.WeakReference<>(null);
    private static Result pending;
    private static String progress;
    void attach(){
        visible=new java.lang.ref.WeakReference<>(this);
        a.ui.progress(progress);
        if(pending!=null){Result next=pending;pending=null;next.show(this);}
    }
    void detach(){if(visible.get()==this)visible.clear();}
    static void showProgress(String text){
        progress=text;
        Updates current=visible.get();
        if(current!=null&&current.alive())current.a.ui.progress(text);
    }
    void run(String title,Task task){
        if(!busy.compareAndSet(false,true)){a.toast("Проверка уже выполняется");return;}
        showProgress(title);
        new Thread(()->{
            Result result;
            try{result=task.work();}
            catch(SecurityException e){result=u->u.a.toast("Проверка APK не пройдена. Установка отменена");}
            catch(Exception e){result=u->u.a.toast("Не удалось получить обновление. Проверьте сеть и повторите");}
            Result callback=result;
            a.runOnUiThread(()->{
                busy.set(false);
                showProgress(null);
                Updates current=visible.get();
                if(current!=null&&current.alive())callback.show(current);
                else pending=callback;
            });
        }).start();
    }
    // Windows owns GitHub Latest. Only consider complete, stable Android releases.
    static String androidTag(org.json.JSONArray releases)throws Exception{
        String selected=null;
        int[] best={-1,0,0,0};
        for(int i=0;i<releases.length();i++){
            JSONObject item=releases.getJSONObject(i);
            String tag=item.optString("tag_name");
            if(item.optBoolean("draft",true)||item.optBoolean("prerelease",true)||
               !tag.matches("v[0-9]{1,6}[.][0-9]{1,6}[.][0-9]{1,6}-android[.][0-9]{1,9}"))continue;
            org.json.JSONArray assets=item.getJSONArray("assets");
            boolean apk=false,meta=false;
            for(int j=0;j<assets.length();j++){
                JSONObject asset=assets.getJSONObject(j);
                if(!"uploaded".equals(asset.optString("state")))continue;
                long size=asset.optLong("size",-1);
                if(size<=0)continue;
                String name=asset.optString("name");
                apk|=APK.equals(name)&&size<=128L*1024*1024;
                meta|="update.json".equals(name)&&size<=16384;
            }
            if(!apk||!meta)continue;
            String[] parts=tag.substring(1).replace("-android.",".").split("[.]");
            int[] candidate=new int[4];
            for(int k=0;k<4;k++)candidate[k]=Integer.parseInt(parts[k]);
            for(int k=0;k<4;k++){
                if(candidate[k]==best[k])continue;
                if(candidate[k]>best[k]){selected=tag;best=candidate;}
                break;
            }
        }
        if(selected==null)throw new IOException();
        return selected;
    }

    void check(){
        run("Проверяем обновления…",()->{
            ByteArrayOutputStream data=new ByteArrayOutputStream();
            download("https://api.github.com/repos/maratrubinov-creator/velaroute/releases?per_page=30",data,2L*1024*1024);
            String tag=androidTag(new org.json.JSONArray(data.toString("UTF-8")));
            data.reset();
            download(ROOT+"download/"+tag+"/update.json",data,16384);
            JSONObject meta=new JSONObject(data.toString("UTF-8"));
            int code=meta.getInt("code");
            String version=meta.getString("version"),sum=meta.getString("sha256");
            if(!tag.equals("v"+version)||!version.matches("[0-9]+[.][0-9]+[.][0-9]+-android[.][0-9]+")||!sum.matches("[a-f0-9]{64}"))throw new SecurityException();
            if(code<=installed().versionCode)return u->u.a.toast("Установлена актуальная версия");
            return u->u.a.ui.confirm("Доступна версия "+version,"Профили и настройки сохранятся. Перед установкой отключите VPN.","Скачать",()->u.fetch(code,version,sum));
        });
    }
    static final class Expected {
        final int code;
        final String version,sum;
        Expected(int code,String version,String sum){this.code=code;this.version=version;this.sum=sum;}
        boolean matches(PackageInfo apk,String digest){
            return apk!=null&&code==apk.versionCode&&version.equals(apk.versionName)&&sum.equals(digest);
        }
    }
    // Never install a cached APK after losing the user's original selection.
    private static Expected awaitingPermission;
    void afterPermission(){
        Expected selected=awaitingPermission;
        awaitingPermission=null;
        if(selected==null){a.toast("Повторите проверку обновлений");return;}
        install(false,selected);
    }
    void fetch(int code,String version,String sum){
        a.refresh();
        if(a.active){a.toast("Перед загрузкой отключите VPN");return;}
        Expected expected=new Expected(code,version,sum);
        run("Загружаем и проверяем APK…",()->{
            File cached=ApkProvider.file(a);
            if(cached.isFile()&&sum.equals(hash(cached))){
                if(!expected.matches(verify(cached),sum))throw new SecurityException();
                return u->u.install(true,expected);
            }
            File tmp=File.createTempFile("vela-",".apk",a.getCacheDir());
            try{
                try(OutputStream out=new FileOutputStream(tmp)){
                    download(ROOT+"download/v"+version+"/"+APK,out,128L*1024*1024,p->a.runOnUiThread(()->showProgress("Загружено "+p+" %")));
                }
                if(!sum.equals(hash(tmp)))throw new SecurityException();
                PackageInfo next=verify(tmp);
                if(!expected.matches(next,sum))throw new SecurityException();
                if(!tmp.renameTo(ApkProvider.file(a)))throw new IOException();
            }finally{tmp.delete();}
            return u->u.install(true,expected);
        });
    }
    private void install(boolean ask,Expected expected){
        a.refresh();
        if(a.active){a.toast("Отключите VPN и повторите проверку обновлений");return;}
        if(!a.getPackageManager().canRequestPackageInstalls()){
            if(!ask){a.toast("Установка не разрешена");return;}
            a.ui.confirm("Разрешение на установку","Разрешите VelaRoute устанавливать обновления в настройках Android.","Настройки",()->{
                    awaitingPermission=expected;
                try{a.startActivityForResult(new Intent(Settings.ACTION_MANAGE_UNKNOWN_APP_SOURCES,Uri.parse("package:"+a.getPackageName())),37);}
                    catch(ActivityNotFoundException e){awaitingPermission=null;a.toast("Разрешите установку вручную в настройках Android");}
                });return;
        }
        run("Проверяем подпись…",()->{
            File file=ApkProvider.file(a);
            if(!expected.matches(verify(file),hash(file)))throw new SecurityException();
            return u->{
                u.a.refresh();if(u.a.active){u.a.toast("Отключите VPN перед установкой");return;}
                try{u.a.startActivity(new Intent(Intent.ACTION_VIEW).setDataAndType(ApkProvider.URI,ApkProvider.TYPE)
                    .addFlags(Intent.FLAG_GRANT_READ_URI_PERMISSION));}
                catch(RuntimeException e){u.a.toast("Не удалось открыть установщик Android");}
            };
        });
    }
}
