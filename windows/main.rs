#![windows_subsystem = "windows"]
#[cfg(windows)]
mod app {
use std::{io::Write, mem::{size_of,zeroed}, net::{TcpStream,SocketAddr}, os::windows::process::CommandExt,
    path::PathBuf, process::{Child,Command,Stdio}, ptr::{null,null_mut}, sync::mpsc, time::Duration};
use windows_sys::Win32::{Foundation::*,System::{JobObjects::*,LibraryLoader::GetModuleHandleW,Threading::GetCurrentProcess},
    UI::WindowsAndMessaging::*,Security::Cryptography::{BCryptGenRandom,BCRYPT_USE_SYSTEM_PREFERRED_RNG}};
const UPDATE:u32=WM_APP+10;
enum Request { Start(String,bool), Stop }
thread_local!{static TX:std::cell::OnceCell<mpsc::Sender<Request>>=const{std::cell::OnceCell::new()};}
fn wide(s:&str)->Vec<u16>{s.encode_utf16().chain([0]).collect()}
unsafe fn field(hwnd:HWND,id:i32,text:&str){SetWindowTextW(GetDlgItem(hwnd,id),wide(text).as_ptr());}
unsafe fn control(h:HWND,id:usize,class:&str,label:&str,style:u32,x:i32,y:i32,w:i32,height:i32){
    let c=CreateWindowExW(0,wide(class).as_ptr(),wide(label).as_ptr(),WS_CHILD|WS_VISIBLE|style,x,y,w,height,h,id as _,null_mut(),null());
    SendMessageW(c,WM_SETFONT,windows_sys::Win32::Graphics::Gdi::GetStockObject(17) as usize,1);
}
unsafe fn bind_job()->bool{
    let job=CreateJobObjectW(null(),null());
    if job.is_null(){return false}
    let mut info:JOBOBJECT_EXTENDED_LIMIT_INFORMATION=zeroed();
    info.BasicLimitInformation.LimitFlags=JOB_OBJECT_LIMIT_KILL_ON_JOB_CLOSE;
    if SetInformationJobObject(job,JobObjectExtendedLimitInformation,&info as *const _ as _,size_of::<JOBOBJECT_EXTENDED_LIMIT_INFORMATION>() as u32)==0 ||
        AssignProcessToJobObject(job,GetCurrentProcess())==0 {CloseHandle(job);return false}
    // Keep this non-inheritable handle open until process termination.
    true
}
fn password()->Option<String>{
    let mut buf=[0u8;20];
    if unsafe{BCryptGenRandom(null_mut(),buf.as_mut_ptr(),20,BCRYPT_USE_SYSTEM_PREFERRED_RNG)}!=0{return None}
    Some(buf.iter().map(|b|format!("{b:02x}")).collect())
}
fn launch(link:String,tun:bool,pass:&str)->Option<Child>{
    let cfg=if tun{
        let mut v:serde_json::Value=serde_json::from_str(&velaroute::tun_config(link)?).ok()?;
        v["inbounds"][0]["settings"]=serde_json::json!({
            "name":"VelaRoute","mtu":1400,"gateway":["10.88.0.1/30","fd88::1/126"],
            "dns":["1.1.1.1","2606:4700:4700::1111"],
            "autoSystemRoutingTable":["0.0.0.0/0","::/0"],"autoOutboundsInterface":"auto",
            "autoSystemWfpBlockLeak":["dns","misconfigtun"]
        });
        v.to_string()
    }else{velaroute::config(link,10808,"vela".into(),pass.to_owned())?};
    let root:PathBuf=std::env::current_exe().ok()?.parent()?.into();
    let mut child=Command::new(root.join("xray.exe")).current_dir(root).args(["run","-c","stdin:"])
        .creation_flags(0x08000000).stdin(Stdio::piped()).stdout(Stdio::null()).stderr(Stdio::null()).spawn().ok()?;
    if child.stdin.take().is_some_and(|mut pipe|pipe.write_all(cfg.as_bytes()).is_ok()){return Some(child)}
    stop(child);None
}
fn stop(mut child:Child){let _=child.kill();let _=child.wait();}
fn worker(window:usize,rx:mpsc::Receiver<Request>,pass:String){
    let send=|state|unsafe{PostMessageW(window as HWND,UPDATE,state,0);};
    let mut child:Option<Child>=None;
    loop{
        match rx.recv_timeout(Duration::from_millis(250)){
            Ok(Request::Start(link,tun))=>{
                if let Some(old)=child.take(){stop(old)}
                child=launch(link,tun,&pass);
                if child.is_none(){send(3);continue}
                let mut ready=false;
                for _ in 0..40{
                    std::thread::sleep(Duration::from_millis(100));
                    if !matches!(child.as_mut().unwrap().try_wait(),Ok(None)){break}
                    if tun || [10808,10809].iter().all(|p|TcpStream::connect_timeout(
                        &SocketAddr::from(([127,0,0,1],*p)),Duration::from_millis(150)).is_ok()){
                        ready=true;break
                    }
                }
                if ready{send(if tun{2}else{1})}else{stop(child.take().unwrap());send(3)}
            }
            Ok(Request::Stop)=>{if let Some(c)=child.take(){stop(c)}send(0)}
            Err(mpsc::RecvTimeoutError::Disconnected)=>break,
            Err(mpsc::RecvTimeoutError::Timeout)=>{
                if child.as_mut().is_some_and(|p|matches!(p.try_wait(),Ok(Some(_)))){child=None;send(3)}
            }
        }
    }
}
unsafe extern "system" fn proc(h:HWND,msg:u32,w:WPARAM,l:LPARAM)->LRESULT{
    match msg {
        WM_COMMAND if w==101 || w==102 || w==103=>{
            let r=if w==103{Request::Stop}else{
                if w==102 && MessageBoxW(h,wide("Экспериментальный TUN изменит системные маршруты и DNS. Требуются права администратора. Защита от утечек не проверена. Продолжить?").as_ptr(),wide("VelaRoute").as_ptr(),MB_YESNO|MB_ICONWARNING|MB_DEFBUTTON2)!=IDYES{return 0}
                let mut v=[0u16;8194];
                let n=GetWindowTextW(GetDlgItem(h,100),v.as_mut_ptr(),v.len() as i32);
                Request::Start(String::from_utf16_lossy(&v[..n as usize]),w==102)
            };
            field(h,105,"Выполняется…");
            TX.with(|tx|if let Some(t)=tx.get(){let _=t.send(r);});
            0
        }
        UPDATE=>{field(h,105,match w{
            0=>"Отключено",
            1=>"Прокси слушает локальные порты. Сервер не проверен.",
            2=>"Xray запущен. Маршруты и связь с сервером не проверены.",
            _=>"Ошибка запуска. Проверьте ссылку, Xray, права и порты."
        });0}
        WM_DESTROY=>{PostQuitMessage(0);0}
        _=>DefWindowProcW(h,msg,w,l)
    }
}
pub unsafe fn run(){
    if !bind_job(){MessageBoxW(null_mut(),wide("Job Object недоступен. Запуск отменён.").as_ptr(),wide("VelaRoute").as_ptr(),MB_ICONERROR);return}
    let Some(pass)=password() else{return};
    let instance=GetModuleHandleW(null());
    let name=wide("VelaRouteNative");
    let mut wc:WNDCLASSW=zeroed();
    wc.lpfnWndProc=Some(proc);wc.hInstance=instance;wc.lpszClassName=name.as_ptr();
    wc.hCursor=LoadCursorW(null_mut(),IDC_ARROW);wc.hbrBackground=6usize as _;
    if RegisterClassW(&wc)==0{return}
    let h=CreateWindowExW(0,name.as_ptr(),wide("VelaRoute").as_ptr(),WS_CAPTION|WS_SYSMENU|WS_MINIMIZEBOX,
        CW_USEDEFAULT,CW_USEDEFAULT,570,295,null_mut(),null_mut(),instance,null());
    if h.is_null(){return}
    control(h,110,"STATIC","VLESS / RAW + REALITY",0,20,18,500,20);
    control(h,100,"EDIT","",WS_TABSTOP|WS_BORDER|0xa0,20,42,510,25);
    control(h,101,"BUTTON","Запустить Proxy",WS_TABSTOP,20,80,155,32);
    control(h,102,"BUTTON","TUN (тест)",WS_TABSTOP,195,80,155,32);
    control(h,103,"BUTTON","Отключить",WS_TABSTOP,375,80,155,32);
    control(h,111,"STATIC","127.0.0.1    SOCKS5 10808    HTTP 10809     •     Логин: vela",0,20,130,515,20);
    control(h,112,"STATIC","Пароль на время работы приложения",0,20,153,500,18);
    control(h,104,"EDIT",&pass,WS_BORDER|0x800|WS_TABSTOP,20,173,510,24);
    control(h,105,"STATIC","Отключено",0,20,214,520,26);
    let (tx,rx)=mpsc::channel();
    TX.with(|t|{let _=t.set(tx);});
    let window=h as usize;
    std::thread::spawn(move||worker(window,rx,pass));
    ShowWindow(h,SW_SHOW);
    let mut m:MSG=zeroed();
    while GetMessageW(&mut m,null_mut(),0,0)>0{TranslateMessage(&m);DispatchMessageW(&m);}
}
}
fn main(){
    #[cfg(windows)] unsafe{app::run()}
}
