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
    static final String ROOT="https://github.com/maratrubinov-creator/velaroute-android/releases/";
    static final String APK="VelaRoute-Android-arm64-v8a.apk";
    static final AtomicBoolean busy=new AtomicBoolean();
    final Main a;
    Updates(Main activity){a=activity;}

    static void download(String url,OutputStream out,long limit)throws Exception{
        for(int hops=0;hops<5;hops++){
            URL dest=new URL(url);
            if(!"https".equals(dest.getProtocol())||dest.getUserInfo()!=null||
               !(dest.getHost().equals("github.com")||dest.getHost().equals("release-assets.githubusercontent.com")||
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
                    byte[] b=new byte[32768];int n;
                    while((n=in.read(b))!=-1){
                        if((limit-=n)<0)throw new IOException();
                        out.write(b,0,n);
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
    interface Task {Runnable work()throws Exception;}
    void run(String title,Task task){
        if(!busy.compareAndSet(false,true)){a.toast("Проверка уже выполняется");return;}
        AlertDialog dialog=new AlertDialog.Builder(a).setMessage(title).setCancelable(false).setNegativeButton("Свернуть",null).show();
        new Thread(()->{
            Runnable result;
            try{result=task.work();}
            catch(SecurityException e){result=()->a.toast("Проверка APK не пройдена. Установка отменена");}
            catch(Exception e){result=()->a.toast("Не удалось получить обновление. Проверьте сеть и повторите");}
            Runnable callback=result;
            a.runOnUiThread(()->{
                busy.set(false);
                if(alive()){dialog.dismiss();callback.run();}
            });
        }).start();
    }
    void check(){
        run("Проверяем обновления…",()->{
            ByteArrayOutputStream data=new ByteArrayOutputStream();
            download(ROOT+"latest/download/update.json",data,16384);
            JSONObject meta=new JSONObject(data.toString("UTF-8"));
            int code=meta.getInt("code");
            String version=meta.getString("version"),sum=meta.getString("sha256");
            if(!version.matches("[0-9]+[.][0-9]+[.][0-9]+-android[.][0-9]+")||!sum.matches("[a-f0-9]{64}"))throw new SecurityException();
            if(code<=installed().versionCode)return ()->a.toast("Установлена актуальная версия");
            return ()->new AlertDialog.Builder(a).setTitle("Доступна версия "+version)
                .setMessage("Скачать и проверить обновление? Профили и настройки сохранятся. Перед установкой отключите VPN.")
                .setNegativeButton("Позже",null).setPositiveButton("Скачать",(d,i)->fetch(code,version,sum)).show();
        });
    }
    void fetch(int code,String version,String sum){
        run("Загружаем и проверяем APK…",()->{
            File tmp=File.createTempFile("vela-",".apk",a.getCacheDir());
            try{
                try(OutputStream out=new FileOutputStream(tmp)){
                    download(ROOT+"download/v"+version+"/"+APK,out,128L*1024*1024);
                }
                if(!sum.equals(hash(tmp)))throw new SecurityException();
                PackageInfo next=verify(tmp);
                if(next.versionCode!=code||!version.equals(next.versionName))throw new SecurityException();
                if(!tmp.renameTo(ApkProvider.file(a)))throw new IOException();
            }finally{tmp.delete();}
            return ()->install(true);
        });
    }
    void install(boolean ask){
        a.refresh();
        if(a.active){a.toast("Отключите VPN и повторите проверку обновлений");return;}
        if(!a.getPackageManager().canRequestPackageInstalls()){
            if(!ask){a.toast("Установка не разрешена");return;}
            new AlertDialog.Builder(a).setMessage("Разрешите VelaRoute устанавливать обновления в настройках Android.")
                .setNegativeButton("Отмена",null).setPositiveButton("Настройки",(d,i)->{
                    try{a.startActivityForResult(new Intent(Settings.ACTION_MANAGE_UNKNOWN_APP_SOURCES,Uri.parse("package:"+a.getPackageName())),37);}
                    catch(ActivityNotFoundException e){a.toast("Разрешите установку вручную в настройках Android");}
                }).show();return;
        }
        run("Проверяем подпись…",()->{
            verify(ApkProvider.file(a));
            return ()->{
                try{a.startActivity(new Intent(Intent.ACTION_VIEW).setDataAndType(ApkProvider.URI,ApkProvider.TYPE)
                    .addFlags(Intent.FLAG_GRANT_READ_URI_PERMISSION));}
                catch(RuntimeException e){a.toast("Не удалось открыть установщик Android");}
            };
        });
    }
}
