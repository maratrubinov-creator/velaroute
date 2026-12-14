using System.Diagnostics;
using System.Runtime.InteropServices;
using System.Net.Sockets;

class Client:Form {
    [DllImport("vr_core", CallingConvention=CallingConvention.Cdecl)]
    static extern IntPtr vr_config([MarshalAs(UnmanagedType.LPUTF8Str)] string link, ushort port);
    [DllImport("vr_core", CallingConvention=CallingConvention.Cdecl)]
    static extern void vr_free(IntPtr ptr);
    TextBox input=new(){PlaceholderText="vless://",UseSystemPasswordChar=true,Dock=DockStyle.Fill};
    Label status=new(){AutoSize=true,Text="Отключено"};
    Button toggle=new(){Text="Подключить",AutoSize=true};
    Process engine;
    void Stop(){
        var e=engine;
        engine=null;
        if(e!=null){
            try{if(!e.HasExited)e.Kill(true);}catch(InvalidOperationException){}
            e.Dispose();
        }
        toggle.Text="Подключить";
        status.Text="Отключено";
    }
    async Task StartProxy(){
        if(engine!=null){Stop();return;}
        toggle.Enabled=false;
        try{
            var ptr=vr_config(input.Text,10808);
            if(ptr==IntPtr.Zero){status.Text="Проверьте ссылку VLESS RAW + REALITY";return;}
            string config;
            try{config=Marshal.PtrToStringUTF8(ptr);}finally{vr_free(ptr);}
            var e=Process.Start(new ProcessStartInfo(Path.Combine(AppContext.BaseDirectory,"xray.exe"),"run -c stdin:"){
                CreateNoWindow=true,UseShellExecute=false,RedirectStandardInput=true,
                StandardInputEncoding=new System.Text.UTF8Encoding(false)
            });
            engine=e;
            status.Text="Запуск Xray…";
            await e.StandardInput.WriteAsync(config);
            e.StandardInput.Close();
            for(int i=0;i<50;i++){
                await Task.Delay(100);
                if(engine!=e)return;
                if(e.HasExited)break;
                try{
                    foreach(var p in new[]{10808,10809}){
                        using var socket=new TcpClient();
                        await socket.ConnectAsync("127.0.0.1",p).WaitAsync(TimeSpan.FromMilliseconds(300));
                    }
                    if(e.HasExited)break;
                    status.Text="Локальный прокси запущен. Связь с сервером не проверена.";
                    toggle.Text="Отключить";
                    toggle.Enabled=true;
                    await e.WaitForExitAsync();
                    if(engine!=e)return;
                    break;
                }catch(SocketException){}
            }
            throw new IOException();
        }catch(Exception){
            if(!IsDisposed){Stop();status.Text="Ошибка запуска. Проверьте Xray, библиотеку и порты.";}
        }finally{if(!IsDisposed)toggle.Enabled=true;}
    }
    Client(){
        Text="VelaRoute · Proxy";
        ClientSize=new(580,210);
        MinimumSize=new(520,260);
        Font=new Font("Segoe UI",10);
        var panel=new TableLayoutPanel{Dock=DockStyle.Fill,Padding=new Padding(18),ColumnCount=1,RowCount=5};
        panel.ColumnStyles.Add(new ColumnStyle(SizeType.Percent,100));
        panel.Controls.Add(new Label{AutoSize=true,Text="VLESS  /  RAW + REALITY"});
        panel.Controls.Add(input);
        panel.Controls.Add(new Label{AutoSize=true,Text="127.0.0.1     SOCKS5  10808     HTTP  10809     •     без пароля"});
        panel.Controls.Add(toggle);
        panel.Controls.Add(status);
        Controls.Add(panel);
        toggle.Click+=async (_,_)=>await StartProxy();
        FormClosing+=(_,_)=>Stop();
    }
    [STAThread] static void Main(){ApplicationConfiguration.Initialize();Application.Run(new Client());}
}
