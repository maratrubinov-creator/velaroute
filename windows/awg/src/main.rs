#![windows_subsystem="windows"]
use std::{cell::Cell,io::{Read,Write},mem::{size_of,zeroed},os::windows::{ffi::OsStringExt,process::CommandExt},process::{Command,Stdio},ptr::{null,null_mut}};
use windows_sys::Win32::{Foundation::*,Graphics::Gdi::*,System::LibraryLoader::GetModuleHandleW,UI::{WindowsAndMessaging::*,Controls::Dialogs::*,Input::KeyboardAndMouse::EnableWindow}};
thread_local!{
 static BUSY:Cell<bool>=const{Cell::new(false)};
 static STATE:Cell<i32>=const{Cell::new(-1)};
 static EXIT:Cell<bool>=const{Cell::new(false)};
}
const DONE:u32=WM_APP+1;
fn wide(s:&str)->Vec<u16>{s.encode_utf16().chain(Some(0)).collect()}
unsafe fn label(h:HWND,id:i32,s:&str){SetWindowTextW(GetDlgItem(h,id),wide(s).as_ptr());}
unsafe fn confirm(h:HWND,s:&str)->bool{MessageBoxW(h,wide(s).as_ptr(),wide("VelaRoute").as_ptr(),MB_YESNO|MB_ICONQUESTION|MB_DEFBUTTON2)==IDYES}
fn engine(cmd:&str,data:&[u8])->std::io::Result<i32>{
 let exe=std::env::current_exe()?.with_file_name("VelaEngine.exe");
 let mut child=Command::new(&exe).current_dir(exe.parent().unwrap()).arg(cmd).creation_flags(0x08000000).stdin(Stdio::piped()).stdout(Stdio::null()).stderr(Stdio::null()).spawn()?;
 if let Some(mut pipe)=child.stdin.take(){let _=pipe.write_all(data);}
 for _ in 0..400{
  if let Some(s)=child.try_wait()?{return Ok(s.code().unwrap_or(10))}
  std::thread::sleep(std::time::Duration::from_millis(100));
 }
 let _=child.kill();let _=child.wait();Ok(23)
}
unsafe fn request(h:HWND,cmd:&'static str,mut data:Vec<u8>){
 if BUSY.replace(true){return}
 if cmd!="status"{
  label(h,11,match cmd{"start"=>"Запуск туннеля…","stop"=>"Остановка службы…","import"=>"Проверка профиля…",_=>"Удаление…"});
  label(h,12,"");
 }
 let window=h as usize;
 std::thread::spawn(move||{
  let code=engine(cmd,&data).unwrap_or(10);data.fill(0);
  PostMessageW(window as HWND,DONE,code as usize,(cmd=="status") as isize);
 });
}
unsafe fn file(h:HWND)->Option<Vec<u8>>{
 let mut buf=[0u16;32768];
 let mut d:OPENFILENAMEW=zeroed();let filter=wide("AmneziaWG (*.conf)\0*.conf\0Все файлы\0*.*\0");
 d.lStructSize=size_of::<OPENFILENAMEW>() as u32;d.hwndOwner=h;d.lpstrFilter=filter.as_ptr();
 d.lpstrFile=buf.as_mut_ptr();d.nMaxFile=buf.len() as u32;d.Flags=OFN_FILEMUSTEXIST|OFN_NOCHANGEDIR|OFN_PATHMUSTEXIST;
 if GetOpenFileNameW(&mut d)==0{return None}
 let path=std::ffi::OsString::from_wide(&buf[..buf.iter().position(|&x|x==0)?]);
 let mut b=Vec::new();
 if std::fs::File::open(path).and_then(|f|f.take(1048577).read_to_end(&mut b)).is_err(){label(h,12,"Не удалось прочитать файл.");return None}
 Some(b)
}
unsafe fn result(h:HWND,code:i32,poll:bool){
 BUSY.set(false);
 if EXIT.replace(false)&&code==0{DestroyWindow(h);return}
 let msg=match code{
  0=>"Добавьте профиль",1=>"Отключено   ·   Профиль сохранён",2=>"TUN активен   ·   Ожидание обмена",4=>"Подключено   ·   AmneziaWG",3=>"Служба меняет состояние…",
  12=>"Нужны права администратора.",13=>"Клиент занят. Повторите действие.",
  14=>"Проверьте доступ к службам Windows.",15=>"Конфликт имени службы VelaRouteAWG.",
  16=>"Остановка не подтверждена. Проверьте службы Windows.",17=>"Сначала отключите туннель.",
  18=>"Ошибка доступа к защищённому хранилищу.",20=>"Некорректный профиль. Проверьте файл или ключ.",
  21=>"Нужен экспорт AmneziaWG для одного сервера без скриптов.",
  22=>"Ошибка запуска. Проверьте профиль и драйвер Wintun.",23=>"Служба не ответила за 40 секунд.",
  31=>"Не удалось открыть журнал службы.",
  32=>"Служба не смогла прочитать профиль.",
  33=>"Windows не создала адаптер Wintun.",
  35=>"Не удалось определить адрес сервера.",
  36=>"Не удалось настроить правила брандмауэра.",
  37=>"Параметры профиля отклонены AmneziaWG.",
  34..=999=>"Ошибка запуска службы AmneziaWG.",
  1000.. =>"Ошибка диспетчера служб Windows.",
  _=>"Проверьте наличие VelaEngine.exe рядом с клиентом."
 };
 if code>4||code<0{
  label(h,12,&format!("{}  ({})",msg,code));
  label(h,11,"Операция не выполнена");
  if code==13{return}
  STATE.set(-1);
 }else{
  let prev=STATE.replace(code);
  label(h,11,msg);
  if !poll||prev!=code&&prev!=-1{label(h,12,if poll&&prev==2&&code==1{"Служба остановилась. Проверьте доступность сервера."}else{""})}
 }
 for (id,on) in [(1,code<2),(2,code<2),(3,code<2),(4,code==1),(5,code>=2),(6,code==1)]{EnableWindow(GetDlgItem(h,id),on as i32);}
 label(h,13,if code==4{"Сервер подтвердил связь за последние 3 минуты."}else if code==2{"Запуск TUN не подтверждает связь с сервером."}else{"Маршруты и DNS определяются вашим профилем."});
}
unsafe extern "system" fn proc(h:HWND,m:u32,w:usize,l:isize)->isize{
 match m{
 DONE=>result(h,w as i32,l!=0),
 WM_TIMER=>{if !BUSY.get() && windows_sys::Win32::UI::Input::KeyboardAndMouse::IsWindowEnabled(h)!=0{request(h,"status",vec![])}},
 WM_COMMAND if w>>16==0=>{
  if BUSY.get(){return 0}
  let id=w&65535;
  match id{
   1|3=>{
    let data=if id==1{let Some(b)=file(h) else{return 0};b}else{
     let input=GetDlgItem(h,2);let n=GetWindowTextLengthW(input);
     if n==0{label(h,12,"Вставьте ключ vpn:// в поле.");return 0}
     let mut b=vec![0u16;n as usize+1];GetWindowTextW(input,b.as_mut_ptr(),n+1);
     let v=String::from_utf16_lossy(&b[..n as usize]).into_bytes();b.fill(0);v
    };
    if STATE.get()==1&&!confirm(h,"Заменить сохранённый профиль после успешной проверки?"){return 0}
    label(h,2,"");SendMessageW(GetDlgItem(h,2),0x00CD,0,0);
    request(h,"import",data)
   }
   4=>request(h,"start",vec![]),5=>request(h,"stop",vec![]),
   6=>if confirm(h,"Удалить сохранённый профиль с этого компьютера?"){request(h,"forget",vec![])},
   _=>{}
  }
 }
 WM_CLOSE=>{
  if BUSY.get(){label(h,12,"Дождитесь окончания операции.");return 0}
  if STATE.get()>=2{
   if confirm(h,"Остановить туннель и закрыть VelaRoute?"){EXIT.set(true);request(h,"stop",vec![])}
  }else{DestroyWindow(h);}
 }
 WM_DESTROY=>PostQuitMessage(0),
 _=>return DefWindowProcW(h,m,w,l)
 };0
}
fn main(){unsafe{
 let instance=GetModuleHandleW(null());
 let class=wide("VelaRouteAWGWindow");
 let mut wc:WNDCLASSW=zeroed();wc.lpfnWndProc=Some(proc);wc.hInstance=instance;wc.lpszClassName=class.as_ptr();
 wc.hCursor=LoadCursorW(null_mut(),IDC_ARROW);wc.hbrBackground=(COLOR_WINDOW+1) as _;
 RegisterClassW(&wc);
 let h=CreateWindowExW(0,class.as_ptr(),wide("VelaRoute  ·  AmneziaWG").as_ptr(),WS_CAPTION|WS_SYSMENU|WS_MINIMIZEBOX,CW_USEDEFAULT,CW_USEDEFAULT,592,427,null_mut(),null_mut(),instance,null());
 if h.is_null(){return}
 let font=|height,weight|CreateFontW(height,0,0,0,weight,0,0,0,1,0,0,5,0,wide("Segoe UI").as_ptr());
 let fonts=[font(-16,400),font(-26,600),font(-18,600)];
 for (id,kind,title,x,y,width,height,style,f) in [
 (10,"STATIC","VelaRoute    /    AmneziaWG",24,18,520,39,0,1),
 (11,"STATIC","Проверка службы…",24,67,520,28,0,2),
 (13,"STATIC","",24,96,526,25,0,0),
 (1,"BUTTON","Открыть файл .conf",24,137,198,38,WS_TABSTOP,0),
 (6,"BUTTON","Удалить профиль",356,137,193,38,WS_TABSTOP,0),
 (14,"STATIC","Или вставьте ключ vpn://",24,190,500,24,0,0),
 (2,"EDIT","",24,218,360,32,WS_TABSTOP|WS_BORDER|0xa0,0),
 (3,"BUTTON","Импортировать",395,216,154,36,WS_TABSTOP,0),
 (12,"STATIC","",24,263,525,48,0,0),
 (4,"BUTTON","Подключить",24,318,255,44,WS_TABSTOP|1,2),
 (5,"BUTTON","Отключить",294,318,255,44,WS_TABSTOP,2)]{
 let c=CreateWindowExW(0,wide(kind).as_ptr(),wide(title).as_ptr(),WS_VISIBLE|WS_CHILD|style,x,y,width,height,h,id as usize as _,instance,null());
 SendMessageW(c,WM_SETFONT,fonts[f] as usize,1);
 if id<10{EnableWindow(c,0);}
 }
 SendMessageW(GetDlgItem(h,2),0x00C5,1048576,0);
 ShowWindow(h,SW_SHOW);request(h,"status",vec![]);SetTimer(h,1,4000,None);
 let mut msg:MSG=zeroed();while GetMessageW(&mut msg,null_mut(),0,0)>0{if IsDialogMessageW(h,&msg)==0{TranslateMessage(&msg);DispatchMessageW(&msg);}}
 for f in fonts{DeleteObject(f);}
}}
