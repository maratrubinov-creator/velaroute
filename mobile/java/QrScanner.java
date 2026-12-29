package app.velaroute.mobile;

import android.Manifest;
import android.content.Intent;
import android.content.pm.PackageManager;
import android.os.Bundle;
import android.view.Gravity;
import android.view.WindowManager;
import android.widget.*;
import androidx.activity.ComponentActivity;
import androidx.camera.core.*;
import androidx.camera.lifecycle.ProcessCameraProvider;
import androidx.camera.view.PreviewView;
import androidx.core.content.ContextCompat;
import com.google.zxing.*;
import com.google.zxing.common.HybridBinarizer;
import com.google.zxing.qrcode.QRCodeReader;
import java.util.concurrent.Executors;
import java.util.concurrent.ExecutorService;

// Private activity. Only the luminance plane is decoded, entirely on the device.
public final class QrScanner extends ComponentActivity {
    private final ExecutorService worker=Executors.newSingleThreadExecutor();
    private volatile boolean done;
    private PreviewView view;

    @Override protected void onCreate(Bundle state){
        super.onCreate(state);
        getWindow().addFlags(WindowManager.LayoutParams.FLAG_SECURE);
        FrameLayout root=new FrameLayout(this);
        view=new PreviewView(this);
        root.addView(view);
        LinearLayout bar=new LinearLayout(this);
        bar.setOrientation(LinearLayout.VERTICAL);
        bar.setGravity(Gravity.CENTER);
        bar.setBackgroundColor(0xc0000000);
        int pad=(int)(16*getResources().getDisplayMetrics().density);
        bar.setPadding(pad,pad,pad,pad);
        TextView hint=new TextView(this);
        hint.setText("Наведите камеру на QR-код профиля");
        hint.setTextSize(18);
        hint.setTextColor(0xffffffff);
        hint.setGravity(Gravity.CENTER);
        bar.addView(hint);
        Button cancel=new Button(this);
        cancel.setAllCaps(false);
        cancel.setText("Отмена");
        cancel.setOnClickListener(v->finish());
        bar.addView(cancel);
        root.addView(bar,new FrameLayout.LayoutParams(-1,-2,Gravity.BOTTOM));
        root.setOnApplyWindowInsetsListener((v,insets)->{
            v.setPadding(0,insets.getSystemWindowInsetTop(),0,insets.getSystemWindowInsetBottom());
            return insets;
        });
        setContentView(root);
        if(checkSelfPermission(Manifest.permission.CAMERA)==PackageManager.PERMISSION_GRANTED)startCamera();
        else requestPermissions(new String[]{Manifest.permission.CAMERA},1);
    }
    @Override public void onRequestPermissionsResult(int code,String[] permissions,int[] results){
        super.onRequestPermissionsResult(code,permissions,results);
        if(code!=1)return;
        if(results.length>0&&results[0]==PackageManager.PERMISSION_GRANTED)startCamera();
        else fail("Для сканирования разрешите доступ к камере в настройках приложения");
    }
    private void fail(String message){
        if(done||isFinishing()||isDestroyed())return;
        done=true;
        Toast.makeText(this,message,Toast.LENGTH_LONG).show();
        finish();
    }
    private void startCamera(){
        var future=ProcessCameraProvider.getInstance(this);
        future.addListener(()->{
            if(isDestroyed()||isFinishing())return;
            try{
                ProcessCameraProvider provider=future.get();
                CameraSelector lens=provider.hasCamera(CameraSelector.DEFAULT_BACK_CAMERA)?
                    CameraSelector.DEFAULT_BACK_CAMERA:CameraSelector.DEFAULT_FRONT_CAMERA;
                Preview preview=new Preview.Builder().build();
                preview.setSurfaceProvider(view.getSurfaceProvider());
                ImageAnalysis analysis=new ImageAnalysis.Builder()
                    .setBackpressureStrategy(ImageAnalysis.STRATEGY_KEEP_ONLY_LATEST).build();
                analysis.setAnalyzer(worker,this::scan);
                Camera camera=provider.bindToLifecycle(this,lens,preview,analysis);
                camera.getCameraInfo().getCameraState().observe(this,s->{
                    if(s.getError()!=null)fail("Камера недоступна. Закройте другие приложения и повторите");
                });
            }catch(Exception e){fail("Не удалось открыть камеру. Используйте буфер обмена или файл");}
        },ContextCompat.getMainExecutor(this));
    }
    static String decode(byte[] y,int stride,int width,int height){
        try{
            LuminanceSource source=new PlanarYUVLuminanceSource(y,stride,height,0,0,width,height,false);
            return new QRCodeReader().decode(new BinaryBitmap(new HybridBinarizer(source))).getText();
        }catch(ReaderException|IllegalArgumentException ignored){return null;}
    }
    private byte[] pixels;
    private void scan(ImageProxy frame){
        try{
            if(done)return;
            ImageProxy.PlaneProxy plane=frame.getPlanes()[0];
            var buffer=plane.getBuffer();
            int size=buffer.remaining();
            if(pixels==null||pixels.length!=size)pixels=new byte[size];
            buffer.get(pixels);
            String value=decode(pixels,plane.getRowStride(),frame.getWidth(),frame.getHeight());
            if(value==null||value.trim().isEmpty())return;
            done=true;
            runOnUiThread(()->{
                if(isDestroyed()||isFinishing())return;
                setResult(RESULT_OK,new Intent().putExtra("profile",value));
                finish();
            });
        }finally{frame.close();}
    }
    @Override protected void onDestroy(){
        done=true;
        super.onDestroy();
        worker.shutdown();
    }
}
