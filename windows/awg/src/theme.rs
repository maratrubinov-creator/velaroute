use super::*;
use windows_sys::Win32::{System::Registry::*,Graphics::Dwm::DwmSetWindowAttribute};

thread_local! {
    static MODE:Cell<u32>=const{Cell::new(0)};
    static DARK:Cell<bool>=const{Cell::new(false)};
}
const KEY:&str=r"Software\VelaRoute";
const WINDOWS:&str=r"Software\Microsoft\Windows\CurrentVersion\Themes\Personalize";
pub fn tone(light:u32,dark:u32)->u32 {
    if DARK.get(){dark}else{light}
}
unsafe fn read(key:&str,name:&str,default:u32)->u32{unsafe {
    let mut value=0u32;
    let mut len=4u32;
    if RegGetValueW(HKEY_CURRENT_USER,wide(key).as_ptr(),wide(name).as_ptr(),RRF_RT_REG_DWORD,
        null_mut(),(&mut value as *mut u32).cast(),&mut len)==0 {value}else{default}
}}
pub unsafe fn title(h:HWND){unsafe {
    let on=DARK.get() as i32;
    if DwmSetWindowAttribute(h,20,(&on as *const i32).cast(),4)<0 {
        DwmSetWindowAttribute(h,19,(&on as *const i32).cast(),4);
    }
}}
pub unsafe fn sync(h:HWND){unsafe {
    let mode=MODE.get();
    DARK.set(mode==1 || (mode==0 && read(WINDOWS,"AppsUseLightTheme",1)==0));
    label(h,19,["Тема: системная","Тема: тёмная","Тема: светлая"][mode as usize]);
    for win in [h,fluent::dialog(),fluent::settings_window()] {
        if !win.is_null(){
            title(win);
            RedrawWindow(win,null(),null_mut(),RDW_INVALIDATE|RDW_ERASE|RDW_ALLCHILDREN);
        }
    }
}}
pub unsafe fn init(h:HWND){unsafe {
    let mode=read(KEY,"Theme",0);
    MODE.set(if mode<=2{mode}else{0});
    sync(h);
}}
pub unsafe fn cycle(h:HWND){unsafe {
    let mode=(MODE.get()+1)%3;
    MODE.set(mode);
    if RegSetKeyValueW(HKEY_CURRENT_USER,wide(KEY).as_ptr(),wide("Theme").as_ptr(),
        REG_DWORD,(&mode as *const u32).cast(),4)!=0 {
        label(h,12,"Не удалось сохранить тему. Она действует до закрытия окна.");
    }
    sync(h);
}}
