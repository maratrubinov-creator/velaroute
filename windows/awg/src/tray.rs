use super::*;
use windows_sys::Win32::UI::Shell::*;

pub const EVENT:u32=WM_APP+10;
thread_local! {
    static PRESENT:Cell<bool>=const{Cell::new(false)};
    static RESTART:Cell<u32>=const{Cell::new(0)};
    static LAST:Cell<i32>=const{Cell::new(-100)};
    static LOGIN:Cell<bool>=const{Cell::new(false)};
    static RESUME:Cell<bool>=const{Cell::new(false)};
}
pub unsafe fn show(h:HWND){unsafe{
    if IsIconic(h)!=0{ShowWindow(h,SW_RESTORE);}else{ShowWindow(h,SW_SHOW);}
    SetForegroundWindow(h);
}}
unsafe fn icon(h:HWND,op:u32)->bool{unsafe{
    let mut n:NOTIFYICONDATAW=zeroed();
    n.cbSize=size_of::<NOTIFYICONDATAW>() as u32;
    n.hWnd=h;n.uID=1;n.uFlags=NIF_ICON|NIF_MESSAGE|NIF_TIP;
    n.uCallbackMessage=EVENT;n.hIcon=LoadIconW(GetModuleHandleW(null()),1usize as _);
    let status=match STATE.get(){
        4|6=>"Подключено",2|5=>"Проверка связи",7=>"Нет подтверждения связи",
        3=>"Служба меняет состояние",0|1=>"Отключено",_=>"Проверка службы"
    };
    for (slot,ch) in n.szTip.iter_mut().zip(format!("VelaRoute · {status}").encode_utf16()){*slot=ch;}
    Shell_NotifyIconW(op,&n)!=0
}}
pub unsafe fn init(h:HWND){unsafe{
    RESTART.set(RegisterWindowMessageW(wide("TaskbarCreated").as_ptr()));
    LOGIN.set(std::env::args_os().nth(1).is_some_and(|s|s=="--login"));
    PRESENT.set(icon(h,NIM_ADD));
}}
pub fn login()->bool{LOGIN.get()&&PRESENT.get()}
pub fn restarted(m:u32)->bool{m!=0&&m==RESTART.get()}
pub unsafe fn restore_icon(h:HWND){unsafe{
    PRESENT.set(icon(h,NIM_ADD));
    if !PRESENT.get(){show(h)}
}}
pub unsafe fn remove(h:HWND){unsafe{icon(h,NIM_DELETE);}}
pub unsafe fn minimize(h:HWND){unsafe{
    if PRESENT.get()&&icon(h,NIM_MODIFY){ShowWindow(h,SW_HIDE);}
}}
pub fn starting()->bool{LOGIN.get()||RESUME.get()}
pub fn cancel(){RESUME.set(false);LOGIN.set(false);}
use crate::recovery::{should_resume,should_start};
pub fn suspend(){RESUME.set(should_resume(STATE.get(),EXIT.get(),BUSY.get()&&!POLL.get()));}
pub unsafe fn status(h:HWND,code:i32,poll:bool){unsafe{
    if LAST.replace(STATE.get())!=STATE.get()&&PRESENT.get()&&!icon(h,NIM_MODIFY){restore_icon(h)}
    if code>7||code<0{
        if LOGIN.replace(false)||IsWindowVisible(h)==0{show(h)}
        return
    }
    if !poll{return}
    let login=LOGIN.replace(false);
    let resume=RESUME.replace(false);
    if should_start(login,resume,code,EXIT.get()){request(h,"start",vec![]);}
    else if login&&code==0{show(h)}
}}
pub unsafe fn click(h:HWND,event:u32){unsafe{
    if !fluent::dialog().is_null()||!fluent::settings_window().is_null(){SetForegroundWindow(GetLastActivePopup(h));return}
    if event==WM_LBUTTONUP{show(h);return}
    if event!=WM_RBUTTONUP{return}
    let menu=CreatePopupMenu();if menu.is_null(){show(h);return}
    AppendMenuW(menu,MF_STRING,1,wide("Открыть VelaRoute").as_ptr());
    let enabled=matches!(STATE.get(),1|2|4..=7)&&(!BUSY.get()||POLL.get());
    AppendMenuW(menu,if enabled{MF_STRING}else{MF_GRAYED},2,wide(if STATE.get()==1{"Подключить"}else{"Отключить"}).as_ptr());
    AppendMenuW(menu,MF_SEPARATOR,0,null());
    AppendMenuW(menu,MF_STRING,3,wide("Выход").as_ptr());
    let mut pt:POINT=zeroed();GetCursorPos(&mut pt);SetForegroundWindow(h);
    let choice=TrackPopupMenu(menu,TPM_RETURNCMD|TPM_RIGHTBUTTON,pt.x,pt.y,0,h,null());
    DestroyMenu(menu);PostMessageW(h,WM_NULL,0,0);
    match choice{
        1=>show(h),
        2 if enabled=>{PostMessageW(h,WM_COMMAND,4,0);},
        3=>{show(h);PostMessageW(h,WM_CLOSE,0,0);},
        _=>{}
    }
}}
