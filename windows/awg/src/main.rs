#![windows_subsystem="windows"]
#![deny(unsafe_op_in_unsafe_fn)]
mod fluent;
mod metrics;
mod theme;
mod tray;
mod recovery;
use std::{cell::Cell,io::{Read,Write},mem::{size_of,zeroed},os::windows::{ffi::OsStringExt,process::CommandExt},process::{Command,Stdio},ptr::{null,null_mut}};
use windows_sys::Win32::{Foundation::*,Graphics::Gdi::*,System::LibraryLoader::GetModuleHandleW,UI::{WindowsAndMessaging::*,Controls::Dialogs::*,Input::KeyboardAndMouse::EnableWindow}};
thread_local!{
 static ROWS:std::cell::RefCell<Vec<Row>>=const{std::cell::RefCell::new(Vec::new())};
 static PING:Cell<bool>=const{Cell::new(false)};
 static POLL:Cell<bool>=const{Cell::new(false)};
 static RECOVERIES:Cell<u8>=const{Cell::new(0)};
 static QUEUED:Cell<i32>=const{Cell::new(0)};
 static BUSY:Cell<bool>=const{Cell::new(false)};
 static STATE:Cell<i32>=const{Cell::new(-1)};
 static EXIT:Cell<bool>=const{Cell::new(false)};
}
// Window messages are notifications only. Keep owned results in this process.
static COMPLETION:std::sync::Mutex<Option<(i32,bool,String)>>=std::sync::Mutex::new(None);
static LISTS:std::sync::Mutex<std::collections::VecDeque<(bool,Option<Vec<Row>>) >>=std::sync::Mutex::new(std::collections::VecDeque::new());
const DONE:u32=WM_APP+1;
fn wide(s:&str)->Vec<u16>{s.encode_utf16().chain(Some(0)).collect()}
unsafe fn label(h:HWND,id:i32,s:&str){unsafe {SetWindowTextW(GetDlgItem(h,id),wide(s).as_ptr());}}
unsafe fn confirm(h:HWND,s:&str)->bool{unsafe {MessageBoxW(h,wide(s).as_ptr(),wide("VelaRoute").as_ptr(),MB_YESNO|MB_ICONQUESTION|MB_DEFBUTTON2)==IDYES}}
struct Row{id:String,title:String,ping:String,hy:bool,xr:bool,xhttp:bool,host:String}
const LIST:u32=WM_APP+2;
unsafe fn refresh(h:HWND,ping:bool){unsafe {
 if ping{
  if PING.replace(true){return}
  label(h,7,"Проверка…");EnableWindow(GetDlgItem(h,7),0);
  ROWS.with(|rows|for r in rows.borrow_mut().iter_mut(){r.ping="…".into()});
  InvalidateRect(GetDlgItem(h,9),null(),1);
 }
 let wnd=h as usize;
 std::thread::spawn(move||{
  let result=(||->Option<Vec<Row>>{
   let path=std::env::current_exe().ok()?.with_file_name("VelaEngine.exe");
   for _ in 0..15{
    let out=Command::new(&path).arg(if ping{"ping"}else{"list"}).creation_flags(0x08000000).output().ok()?;
    if out.status.code()==Some(13){std::thread::sleep(std::time::Duration::from_millis(100));continue}
    if !out.status.success(){return None}
    return String::from_utf8(out.stdout).ok()?.lines().map(|line|{
     let mut cols=line.split('\t');
     let id=cols.next()?.into();let title=cols.next()?.into();let ping=cols.next()?.into();let kind=cols.next()?;
     Some(Row{id,title,ping,hy:kind=="true",xr:matches!(kind,"xr"|"xhttp"),xhttp:kind=="xhttp",host:cols.next().unwrap_or("").into()})
    }).collect();
   }
   None
  })();
  LISTS.lock().unwrap().push_back((ping,result));
  PostMessageW(wnd as HWND,LIST,0,0);
 });
}}
unsafe fn update_list(h:HWND,ping:bool,data:Option<Vec<Row>>){unsafe {
 let list=GetDlgItem(h,9);
 if ping{PING.set(false);label(h,7,"Пинг всех");}
 let Some(mut rows)=data else{
  label(h,12,"Не удалось получить список профилей или пинг.");
  EnableWindow(GetDlgItem(h,7),1);return
 };
 if ping{
  ROWS.with(|old|for r in old.borrow_mut().iter_mut(){
   r.ping=rows.iter().find(|x|x.id==r.id).map(|x|x.ping.clone()).unwrap_or("—".into());
  });
 }else{
  ROWS.with(|old|{
   let mut old=old.borrow_mut();
   for r in &mut rows{r.ping=old.iter().find(|x|x.id==r.id).map(|x|x.ping.clone()).unwrap_or("—".into())}
   *old=rows;
  });
  SendMessageW(list,LB_RESETCONTENT,0,0);
  ROWS.with(|old|for r in old.borrow().iter(){SendMessageW(list,LB_ADDSTRING,0,wide(&r.title).as_ptr() as isize);});
  SendMessageW(list,LB_SETCURSEL,0,0);
 }
 let empty=ROWS.with(|r|r.borrow().is_empty());
 ShowWindow(list,if empty{SW_HIDE}else{SW_SHOW});
 ShowWindow(GetDlgItem(h,15),if empty{SW_SHOW}else{SW_HIDE});
 EnableWindow(GetDlgItem(h,7),(!empty&&!PING.get()) as i32);
 InvalidateRect(list,null(),1);
 InvalidateRect(h,null(),1);
}}
fn engine(cmd:&str,data:&[u8],stats:&mut String)->std::io::Result<i32>{
 let exe=std::env::current_exe()?.with_file_name("VelaEngine.exe");
 let mut child=Command::new(&exe).current_dir(exe.parent().unwrap()).arg(cmd).creation_flags(0x08000000).stdin(Stdio::piped()).stdout(if matches!(cmd,"status"|"exit-info"|"dns-check"|"feed-add"|"feed-refresh"|"file-feed"){Stdio::piped()}else{Stdio::null()}).stderr(Stdio::null()).spawn()?;
 if let Some(mut pipe)=child.stdin.take(){let _=pipe.write_all(data);}
 for _ in 0..400{
  if let Some(s)=child.try_wait()?{
   if let Some(out)=child.stdout.take(){let _=out.take(1024).read_to_string(stats);}
   return Ok(s.code().unwrap_or(10))
  }
  std::thread::sleep(std::time::Duration::from_millis(100));
 }
 let _=child.kill();let _=child.wait();Ok(23)
}
unsafe fn request(h:HWND,cmd:&'static str,mut data:Vec<u8>){unsafe {
 if cmd=="stop"{RECOVERIES.set(recovery::MAX_RECOVERIES);tray::cancel();metrics::refresh(h,"")}
 if BUSY.replace(true){return}
 if cmd=="start"{RECOVERIES.set(0);}
 POLL.set(cmd=="status");
 if cmd!="status"{
  for id in [1,3,4,6,9,16,17,22]{EnableWindow(GetDlgItem(h,id),0);}
  if matches!(cmd,"start"|"stop"|"recover"){label(h,4,if cmd!="stop"{"Подключение…"}else{"Отключение…"});}
  label(h,11,match cmd{"dns-check"=>"Проверка DNS…","feed-add"|"feed-refresh"|"feed-auto"=>"Проверка подписки…","feed-off"=>"Отключение подписки…","update-hy"|"update-awg"=>"Проверка движка…","reset-hy"|"reset-awg"=>"Восстановление…","direct-toggle"|"direct-clear"=>"Сохранение списка…","guard-toggle"=>"Сохранение Kill Switch…","dns-0"|"dns-1"|"dns-2"|"dns-3"=>"Сохранение DNS…","check-update"=>"Проверка обновлений…","apply-update"=>"Загрузка обновления…","recover"=>"Восстановление соединения…","start"=>"Запуск туннеля…","stop"=>"Остановка службы…","link"=>"Проверка ссылки…","add"=>"Проверка профиля…","rename"=>"Сохранение названия…","select"=>"Выбор профиля…",_=>"Удаление…"});
  label(h,12,"");
 }
 let window=h as usize;
 std::thread::spawn(move||{
  let mut stats=String::new();
  let mut code=engine(cmd,&data,&mut stats).unwrap_or(10);
  if cmd=="add"&&code==212{
   // Keep the original bytes until consent. Never reopen a changed file.
   let answer=https_choice(window as HWND);
   code=match answer{
    IDYES=>engine("file-feed",&data,&mut stats).unwrap_or(10),
    IDNO=>engine("file-once",&data,&mut stats).unwrap_or(10),
    _=>209
   };
  }
  data.fill(0);
  if cmd=="stop"&&code==0{code=1;}
  *COMPLETION.lock().unwrap()=Some((code,cmd=="status",stats));
  PostMessageW(window as HWND,DONE,0,0);
 });
}}
unsafe fn direct_file(h:HWND)->Option<String>{unsafe {
 let mut buf=[0u16;32768];
 let mut d:OPENFILENAMEW=zeroed();let filter=wide("Приложения Windows\0*.exe\0");
 d.lStructSize=size_of::<OPENFILENAMEW>() as u32;d.hwndOwner=h;d.lpstrFilter=filter.as_ptr();
 d.lpstrFile=buf.as_mut_ptr();d.nMaxFile=buf.len() as u32;d.Flags=OFN_FILEMUSTEXIST|OFN_NOCHANGEDIR|OFN_PATHMUSTEXIST;
 if GetOpenFileNameW(&mut d)==0{return None}
 let path=std::ffi::OsString::from_wide(&buf[..buf.iter().position(|&x|x==0)?]);
 path.into_string().ok()
}}
unsafe fn file(h:HWND)->Option<(String,Vec<u8>)>{unsafe {
 let mut buf=[0u16;32768];
 let mut d:OPENFILENAMEW=zeroed();let filter=wide("Профили и QR (*.conf, *.json, *.txt, *.png, *.jpg, *.jpeg)\0*.conf;*.json;*.txt;*.png;*.jpg;*.jpeg\0Все файлы\0*.*\0");
 d.lStructSize=size_of::<OPENFILENAMEW>() as u32;d.hwndOwner=h;d.lpstrFilter=filter.as_ptr();
 d.lpstrFile=buf.as_mut_ptr();d.nMaxFile=buf.len() as u32;d.Flags=OFN_FILEMUSTEXIST|OFN_NOCHANGEDIR|OFN_PATHMUSTEXIST;
 if GetOpenFileNameW(&mut d)==0{return None}
 let path=std::ffi::OsString::from_wide(&buf[..buf.iter().position(|&x|x==0)?]);
 let mut b=Vec::new();
 if std::fs::File::open(&path).and_then(|f|f.take(1048577).read_to_end(&mut b)).is_err(){label(h,12,"Не удалось прочитать файл.");return None}
 if b.len()>1048576{label(h,12,"Файл больше 1 МиБ.");return None}
 let stem=std::path::Path::new(&path).file_stem()?.to_string_lossy().into_owned();
 Some((stem,b))
}}
unsafe fn result(h:HWND,code:i32,poll:bool){unsafe {
 BUSY.set(false);
 POLL.set(false);
 let pending=QUEUED.replace(0);
 if !poll&&pending==121{PostMessageW(h,WM_COMMAND,21,0);}
 if poll && recovery::can_recover(STATE.get(),code,pending,EXIT.get(),RECOVERIES.get())
     && !tray::starting() {
  let id=ROWS.with(|rows|rows.borrow().first().map(|row|row.id.as_bytes().to_vec()));
  if let Some(id)=id{
   if pending==121{QUEUED.set(121);}
   RECOVERIES.set(RECOVERIES.get()+1);
   STATE.set(1);
   request(h,"recover",id);
   return
  }
 }
 if poll&&matches!(pending,101|103|106|107|109|120|122){
  let id=pending-100;
  let cmd=if id==9{65536+9}else{id};
  if id==20{PostMessageW(h,WM_CLOSE,0,0);}
  else if code<2||id==7{PostMessageW(h,WM_COMMAND,cmd as usize,GetDlgItem(h,id) as isize);}
 }
 if poll&&pending==121{PostMessageW(h,WM_COMMAND,21,0);}
 if !poll&&(203..=209).contains(&code){
  if code!=209{
   label(h,12,match code{
    203=>"Подписка обновлена.",204=>"Подписка не обновлена. Проверьте ссылку и формат списка.",
    205=>"Подписка отключена. Профили сохранены.",206=>"Сначала отключите прежнюю подписку в настройках.",
    _=>"Нет подписки. Добавьте HTTPS-ссылку."
   });
   STATE.set(-1);
  }
  request(h,"status",vec![]);return
 }
 if !poll&&matches!(code,90..=99|201|202){
  label(h,12,match code{
   90=>"В последнем выпуске нет более новой сборки движка.",
   91=>"Движок обновлён. Новая версия будет использована при подключении.",
   92=>"Для обновления движка проверьте сеть и вход в GitHub CLI.",
   93=>"Контрольная сумма движка не совпадает. В настройках можно вернуть встроенную версию.",
   94=>"В выпуске нет совместимого пакета движка. Проверьте обновления приложения.",
   99=>"Настройка Kill Switch сохранена.",
   97=>"Kill Switch требует полного туннеля. Проверьте AllowedIPs.",
   98=>"Не удалось включить Kill Switch. Туннель остановлен.",
   201=>"Список приложений сохранён. Изменения вступят в силу при подключении.",
   202=>"Проверьте путь к локальному EXE и лимит 32 приложений. Повреждённый список можно очистить.",
   95=>"DNS сохранён. Новая настройка применяется при подключении.",
   _=>"Восстановлена встроенная версия движка."
  });
  request(h,"status",vec![]);return
 }
 if poll&&pending==16&&code<2{request(h,"check-update",vec![]);return}
 if !poll&&(60..=65).contains(&code){
  match code{
   60=>{MessageBoxW(h,wide("Более новой версии AWG нет.").as_ptr(),wide("VelaRoute AWG").as_ptr(),MB_OK|MB_ICONINFORMATION);}
   61=>if confirm(h,"Доступна новая версия. Загрузить установщик, проверить SHA-256 и закрыть VelaRoute для обновления?"){request(h,"apply-update",vec![]);return},
   62=>if confirm(h,"Не удалось проверить обновления. Проверьте сеть. Открыть последний выпуск в браузере?"){
    let ret=windows_sys::Win32::UI::Shell::ShellExecuteW(h,wide("open").as_ptr(),wide("https://github.com/maratrubinov-creator/velaroute/releases/latest").as_ptr(),null(),null(),SW_SHOW);
    if ret as usize<=32{label(h,12,"Не удалось открыть браузер.")}
   },
   63=>label(h,12,"Контрольная сумма неверна. Установка отменена."),
   64=>label(h,12,"Установщик не запустился."),
   65=>{DestroyWindow(h);return},
   _=>{}
  }
  request(h,"status",vec![]);return
 }
 if poll&&pending==2&&code==1{tray::cancel();}
 if poll&&((pending==1&&code==1)||(pending==2&&(2..=7).contains(&code))){
  request(h,if pending==1{"start"}else{"stop"},vec![]);return
 }
 if EXIT.replace(false)&&code==1{DestroyWindow(h);return}
 let xr=ROWS.with(|r|r.borrow().first().is_some_and(|p|p.xr));
 let xhttp=ROWS.with(|r|r.borrow().first().is_some_and(|p|p.xhttp));
 let msg=match code{
  5 if xhttp=>"VLESS XHTTP · Проверка связи…",
  6 if xhttp=>"Подключено · VLESS XHTTP",
  7 if xhttp=>"VLESS XHTTP · Нет подтверждения",
  5 if xr=>"VLESS REALITY · Проверка связи…",
  6 if xr=>"Подключено · VLESS REALITY",
  7 if xr=>"VLESS REALITY · Нет подтверждения",
  211=>"Проверьте ссылку VLESS и параметры TCP или XHTTP.",
  213=>"Не удалось прочитать QR-код. Выберите PNG или JPEG до 4 Мп.",
  81|83|84 if xr=>"Не удалось запустить Xray. Проверьте профиль и Wintun.",
  5=>"Hysteria 2   ·   Проверка связи…",
  6=>"Подключено   ·   Hysteria 2",
  7=>"Hysteria 2   ·   Нет подтверждения",
  0=>"Добавьте профиль",1=>"Отключено   ·   Профиль сохранён",2=>"TUN активен   ·   Ожидание обмена",4=>"Подключено   ·   AmneziaWG",3=>"Служба меняет состояние…",
  12=>"Нужны права администратора.",13=>"Клиент занят. Повторите действие.",
  14=>"Проверьте доступ к службам Windows.",15=>"Конфликт имени службы VelaRouteAWG.",
  16=>"Остановка не подтверждена. Проверьте службы Windows.",17=>"Сначала отключите туннель.",
  18=>"Проверьте права хранилища VelaRouteAWG (SYSTEM и администраторы).",20=>"Некорректный профиль. Проверьте файл или ключ.",
  21=>"Нужен экспорт AmneziaWG для одного сервера без скриптов.",
  22=>"Ошибка запуска. Проверьте профиль и драйвер Wintun.",23=>"Служба не ответила за 40 секунд.",
  24=>"Профиль изменился. Проверьте выбор.",25=>"Проверьте имя файла.",
  26=>"Вставьте vless://, https://, vpn://, amneziawg://, hy2:// или hysteria2://.",
  27=>"Проверьте доступность ссылки и сертификат HTTPS.",
  28=>"Нужна прямая ссылка без перенаправления.",
  71=>"Проверьте ссылку Hysteria 2. Требуется TLS, один порт и поддерживаемые параметры.",
  72 if xr=>"Проверьте установку VelaXray.exe.",
  72=>"Проверьте установку VelaHy.exe.",
  81=>"Не удалось открыть профиль Hysteria 2 или каталог программы.",
  82=>"Не удалось определить адрес сервера. Проверьте сеть и настройки DNS.",
  83=>"Ошибка клиента Hysteria 2. Проверьте профиль и параметры подключения.",
  84=>"Сбой TUN Hysteria 2. Проверьте доступность адаптера Wintun.",
  86=>"Сбой исключений. Проверьте порт 18081, список EXE и доступность IPv4.",
  30=>"Ключ подписки. Откройте «Кабинет Amnezia Premium» и скачайте файл AmneziaWG.",
  29=>"Файл по ссылке больше 1 МБ.",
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
 if code>7||code<0{
  label(h,12,&format!("{}  ({})",msg,code));
  label(h,11,"Операция не выполнена");
  if code==13&&poll{return}
  if !poll{request(h,"status",vec![]);return}
  STATE.set(-1);
 }else{
  let prev=STATE.replace(code);
  if prev<0||code==0||(!poll&&code==1&&prev<2){refresh(h,false)}
  label(h,11,msg);

  if !poll||poll&&(2..=7).contains(&prev)&&code==1{label(h,12,if poll&&(2..=7).contains(&prev)&&code==1{"Служба остановилась. Проверьте доступность сервера."}else{""})}
 }
 label(h,4,if (2..=7).contains(&code){"Отключить"}else{"Подключить"});
 InvalidateRect(GetDlgItem(h,4),null(),1);
 for (id,on) in [(16,code<2),(9,code==1),(1,code<2),(17,code<2),(3,code<2),(4,(1..=7).contains(&code)),(6,code==1),(22,code==1)]{EnableWindow(GetDlgItem(h,id),on as i32);}
 label(h,13,if code==5{"TUN активен. Ожидается ответ DNS через сервер."}else if code==6{"Получен ответ DNS через туннель."}else if code==7{"Нет ответа DNS через VPN. Проверьте сервер, UDP и настройки DNS."}else if code==4{"Сервер подтвердил связь за последние 3 минуты."}else if code==2{"Запуск TUN не подтверждает связь с сервером."}else{"Пинг измеряется по текущему маршруту Windows."});
 tray::status(h,code,poll);
}}
// Preserve pasted line breaks in the single-line masked field.
unsafe fn https_choice(h:HWND)->i32{unsafe {
 MessageBoxW(h,wide("Добавить подписку с ежедневным обновлением вне VPN? Провайдер увидит ваш IP.\n\nДа — подписка. Нет — разовый импорт.").as_ptr(),wide("Импорт HTTPS").as_ptr(),MB_YESNOCANCEL|MB_ICONQUESTION|MB_DEFBUTTON3)
}}
unsafe fn paste_profile(h:HWND)->bool{unsafe {
 use windows_sys::Win32::System::{DataExchange::*,Memory::*};
 let input=GetDlgItem(h,2);
 windows_sys::Win32::UI::Input::KeyboardAndMouse::SetFocus(input);
 if OpenClipboard(h)==0{label(h,12,"Буфер обмена занят. Повторите вставку.");return false}
 let mem=GetClipboardData(13);
 let mut data=Vec::<u16>::new();
 if !mem.is_null(){
  let p=GlobalLock(mem) as *const u16;
  if !p.is_null(){
   let buf=std::slice::from_raw_parts(p,(GlobalSize(mem)/2).min(1048577));
   if let Some(end)=buf.iter().position(|&x|x==0){data.extend_from_slice(&buf[..end])}
   GlobalUnlock(mem);
  }
 }
 CloseClipboard();
 if data.is_empty(){label(h,12,"Скопируйте текст профиля или ключ до 1 МБ.");return false}
 let mut cr=false;
 data.retain(|&x|{let keep=!(cr&&x==10);cr=x==13;keep});
 for x in &mut data{if *x==10||*x==13{*x=0x2028}}
 data.push(0);
 SetWindowTextW(input,data.as_ptr());
 data.fill(0);
 SendMessageW(input,0xCD,0,0);
 label(h,12,if STATE.get()>=2{"Для добавления отключите туннель."}else{""});
 true
}}
unsafe extern "system" fn proc(h:HWND,m:u32,w:usize,l:isize)->isize{unsafe {
 match m{
 WM_GETMINMAXINFO=>{
  let info=&mut *(l as *mut MINMAXINFO);
  info.ptMinTrackSize=POINT{x:808,y:640};
 },
 tray::EVENT=>tray::click(h,l as u32),
 m if tray::restarted(m)=>tray::restore_icon(h),
 WM_POWERBROADCAST=>{
  if w==4{tray::suspend()}
  if w==18||w==7{SetTimer(h,2,2500,None);}
  return 1
 },
 WM_TIMER if w==3=>{
  if !BUSY.get()&&matches!(STATE.get(),0|1)&&windows_sys::Win32::UI::Input::KeyboardAndMouse::IsWindowEnabled(h)!=0{
   SetTimer(h,3,900000,None);request(h,"feed-auto",vec![])
  }
 },
 WM_TIMER if w==2=>{
  if !BUSY.get(){KillTimer(h,2);request(h,"status",vec![])}
 },
 WM_SIZE=>{if w!=1{fluent::layout(h)}else{tray::minimize(h)}},
 WM_PAINT=>fluent::paint(h),
 WM_SETTINGCHANGE|WM_THEMECHANGED=>{theme::sync(h);},
 WM_CTLCOLORSTATIC|WM_CTLCOLOREDIT|WM_CTLCOLORLISTBOX=>return fluent::color(w as HDC,l as HWND),
 WM_DRAWITEM=>{fluent::draw(&*(l as *const fluent::Item));return 1},
 LIST=>{
  let next=LISTS.lock().unwrap().pop_front();
  if let Some((ping,rows))=next{update_list(h,ping,rows);}
 },
 WM_COMMAND if w&65535==9 && w>>16==1=>{
  if BUSY.get()&&POLL.get(){QUEUED.set(109);return 0}
  let list=GetDlgItem(h,9);
  let i=SendMessageW(list,LB_GETCURSEL,0,0);
  SendMessageW(list,LB_SETCURSEL,0,0);
  if i>0&&!BUSY.get()&&STATE.get()==1{
   let id=ROWS.with(|r|r.borrow().get(i as usize).map(|x|x.id.as_bytes().to_vec()));
   if let Some(id)=id{request(h,"select",id)}
  }
 },
 metrics::READY=>metrics::show(h),
 DONE=>{
  let Some((code,poll,stats))=COMPLETION.lock().unwrap().take() else{return 0};
  if code==208&&!poll{
   let skipped=stats.trim().parse::<u32>().unwrap_or_default();
   label(h,12,&format!("Подписка обновлена. Пропущено XHTTP: {skipped}."));
   STATE.set(-1);BUSY.set(false);POLL.set(false);request(h,"status",vec![]);return 0
  }
  if code==210&&!poll&&!stats.is_empty(){
   let message=format!("{stats}\n\nЗапрос example.com без VPN. Меньшее время означает более быстрый ответ DNS. Настройки не изменены.");
   MessageBoxW(h,wide(&message).as_ptr(),wide("Проверка DNS · HTTPS").as_ptr(),MB_OK|MB_ICONINFORMATION);
   BUSY.set(false);request(h,"status",vec![]);return 0
  }
  result(h,code,poll);
  if poll{
   metrics::refresh(h,&stats);
  }
 },
 WM_TIMER=>{
  // The settings window disables the owner, but an active service still needs monitoring.
  let monitor=!fluent::settings_window().is_null()&&matches!(STATE.get(),2..=7);
  if !BUSY.get()&&(monitor||windows_sys::Win32::UI::Input::KeyboardAndMouse::IsWindowEnabled(h)!=0){
   request(h,"status",vec![])
  }
 },
 WM_COMMAND if w>>16==0=>{
  let id=w&65535;
  if id==23{metrics::lookup(h);return 0}
  if id==21{if BUSY.get(){if POLL.get(){QUEUED.set(121)}}else{fluent::settings(h)}return 0}
  if id==19{theme::cycle(h);return 0}
  if id==17{
   if STATE.get()<2&&(!BUSY.get()||POLL.get())&&paste_profile(h){SendMessageW(h,WM_COMMAND,3,0);}
   return 0
  }
  if id==18{
   let ret=windows_sys::Win32::UI::Shell::ShellExecuteW(h,wide("open").as_ptr(),wide("https://cp.amnezia.org/").as_ptr(),null(),null(),SW_SHOW);
   label(h,12,if ret as usize<=32{"Не удалось открыть кабинет Amnezia."}else{"В кабинете скачайте файл AmneziaWG для нужной страны и откройте его через «Файл»."});
   return 0
  }
  if BUSY.get(){
   if matches!(id,1|3|6|7|22)&&POLL.get(){QUEUED.set(100+id as i32)}
   if id==16&&POLL.get(){QUEUED.set(16)}
   if id==4&&POLL.get(){QUEUED.set(if STATE.get()==1{1}else{2})}
   return 0
  }
  match id{
   16=>request(h,"check-update",vec![]),
   7=>refresh(h,true),
   1|3=>{
    let (name,data)=if id==1{let Some(b)=file(h) else{return 0};b}else{
     let input=GetDlgItem(h,2);let n=GetWindowTextLengthW(input);
     if n==0{label(h,12,"Вставьте ссылку или ключ в поле.");return 0}
     let mut b=vec![0u16;n as usize+1];GetWindowTextW(input,b.as_mut_ptr(),n+1);
     for x in &mut b{if *x==0x2028{*x=10}}
     let v=String::from_utf16_lossy(&b[..n as usize]).into_bytes();b.fill(0);(String::new(),v)
    };
    let data=if id==3{
     String::from_utf8_lossy(&data).trim().trim_start_matches('\u{feff}').trim().as_bytes().to_vec()
    }else{data};
    if id==3&&data.get(..8).is_some_and(|s|s.eq_ignore_ascii_case(b"https://")){
     let answer=https_choice(h);
     if answer==IDYES{
      label(h,2,"");SendMessageW(GetDlgItem(h,2),0x00CD,0,0);
      request(h,"feed-add",data);return 0
     }
     if answer!=IDNO{return 0}
    }
    let mut payload=name.into_bytes();
    payload.push(10);payload.extend(data);
    label(h,2,"");SendMessageW(GetDlgItem(h,2),0x00CD,0,0);
    request(h,if id==1{"add"}else{"link"},payload)
   }
   4=>match STATE.get(){1=>request(h,"start",vec![]),2..=7=>request(h,"stop",vec![]),_=>{}},
   6=>fluent::profile_dialog(h,false),
   22=>fluent::profile_dialog(h,true),
   _=>{}
  }
 }
 WM_CLOSE=>{
  if !fluent::dialog().is_null(){return 0}
  if BUSY.get(){if POLL.get(){QUEUED.set(120)}else{label(h,12,"Дождитесь окончания операции.");}return 0}
  if STATE.get()>=2{
   if confirm(h,"Остановить туннель и закрыть VelaRoute?"){EXIT.set(true);request(h,"stop",vec![])}
  }else{DestroyWindow(h);}
 }
 WM_DESTROY=>{tray::remove(h);PostQuitMessage(0)},
 _=>return DefWindowProcW(h,m,w,l)
 };0
}}
fn main(){unsafe{
 let instance=GetModuleHandleW(null());
 let class=wide("VelaRouteAWGWindow");
 let other=FindWindowW(class.as_ptr(),null());
 if !other.is_null(){tray::show(other);return}
 let mut wc:WNDCLASSW=zeroed();wc.lpfnWndProc=Some(proc);wc.hInstance=instance;wc.lpszClassName=class.as_ptr();
 wc.hIcon=LoadIconW(instance,1usize as _);
 wc.hCursor=LoadCursorW(null_mut(),IDC_ARROW);wc.hbrBackground=null_mut();
 RegisterClassW(&wc);
 let h=CreateWindowExW(0,class.as_ptr(),wide("VelaRoute").as_ptr(),WS_OVERLAPPEDWINDOW|WS_CLIPCHILDREN,CW_USEDEFAULT,CW_USEDEFAULT,808,640,null_mut(),null_mut(),instance,null());
 if h.is_null(){return}
 fluent::controls(h,instance);theme::init(h);
 fluent::layout(h);tray::init(h);if !tray::login(){ShowWindow(h,SW_SHOWMAXIMIZED);}request(h,"status",vec![]);SetTimer(h,1,4000,None);SetTimer(h,3,15000,None);
 let mut msg:MSG=zeroed();while GetMessageW(&mut msg,null_mut(),0,0)>0{let modal=fluent::dialog();
  let prefs=fluent::settings_window();
  if !prefs.is_null(){
   if msg.message==WM_KEYDOWN&&msg.wParam==27{SendMessageW(prefs,WM_CLOSE,0,0);continue}
   if IsDialogMessageW(prefs,&msg)==0{TranslateMessage(&msg);DispatchMessageW(&msg);}
   continue
  }
  if modal.is_null()&&msg.hwnd==GetDlgItem(h,2)&&msg.message==WM_KEYDOWN{
   use windows_sys::Win32::UI::Input::KeyboardAndMouse::GetKeyState;
   if (msg.wParam==86&&GetKeyState(17)<0)||(msg.wParam==45&&GetKeyState(16)<0){paste_profile(h);continue}
  }
  if !(if modal.is_null(){IsDialogMessageW(h,&msg)!=0}else{fluent::dialog_key(modal,&msg)}){TranslateMessage(&msg);DispatchMessageW(&msg);}}
 for f in fluent::FONTS.get(){DeleteObject(f);}
}}
