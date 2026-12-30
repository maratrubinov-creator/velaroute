use super::*;
use crate::theme::tone;
use windows_sys::Win32::UI::Input::KeyboardAndMouse::IsWindowEnabled;

const fn rgb(n:u32)->u32{(n>>16)|((n&255)<<16)|(n&0xff00)}
fn bg_color()->u32{tone(rgb(0xf1f5fa),rgb(0x10151d))}
fn ink_color()->u32{tone(rgb(0x172b42),rgb(0xedf3fb))}
fn muted_color()->u32{tone(rgb(0x51677e),rgb(0xacbdd2))}
fn line_color()->u32{tone(rgb(0xdbe4ef),rgb(0x38485c))}
fn blue_color()->u32{tone(rgb(0x0067c0),rgb(0x80c5ff))}
fn white_color()->u32{tone(rgb(0xffffff),rgb(0x1b2431))}
thread_local!{
 pub static FONTS:Cell<[HFONT;4]>=const{Cell::new([null_mut();4])};
}

// Layout of Win32 DRAWITEMSTRUCT for x64.
#[repr(C)]
pub struct Item{kind:u32,id:u32,index:u32,action:u32,state:u32,hwnd:HWND,dc:HDC,r:RECT,data:usize}

unsafe fn rect(dc:HDC,r:RECT,fill:u32,edge:u32,radius:i32){unsafe {
 let b=CreateSolidBrush(fill);let p=CreatePen(PS_SOLID,1,edge);
 let ob=SelectObject(dc,b);let op=SelectObject(dc,p);
 RoundRect(dc,r.left,r.top,r.right,r.bottom,radius,radius);
 SelectObject(dc,ob);SelectObject(dc,op);DeleteObject(b);DeleteObject(p);
}}
unsafe fn txt(dc:HDC,mut r:RECT,s:&str,f:usize,color:u32,align:u32){unsafe {
 let prev=SelectObject(dc,FONTS.get()[f]);
 SetBkMode(dc,TRANSPARENT as i32);SetTextColor(dc,color);
 DrawTextW(dc,wide(s).as_ptr(),-1,&mut r,DT_SINGLELINE|DT_VCENTER|DT_END_ELLIPSIS|DT_NOPREFIX|align);
 SelectObject(dc,prev);
}}
fn area(x:i32,y:i32,w:i32,h:i32)->RECT{RECT{left:x,top:y,right:x+w,bottom:y+h}}
// Left edge and width of each cell, relative to the list client area.
fn profile_columns(width:i32)->[(i32,i32);4]{
 let compact=width<540;
 let (left,right,gap,ping,protocol)=if width<340{(12,6,4,54,36)}
  else if compact{(14,10,6,62,40)}else{(14,10,14,96,128)};
 let ping_x=width-right-ping;
 let protocol_x=ping_x-gap-protocol;
 let free=(protocol_x-left-2*gap).max(0);
 let name=free*45/100;
 [(left,name),(left+name+gap,free-name),(protocol_x,protocol),(ping_x,ping)]
}
// The list uses the remaining width and height. Keep the form readable on wide displays.
unsafe fn bounds(h:HWND)->(i32,i32,i32,i32){unsafe {
 let mut r:RECT=zeroed();GetClientRect(h,&mut r);
 let w=r.right.max(792);let height=r.bottom.max(600);
 let side=(w*40/100).clamp(368,540);
 (w,height,w-24-side,side)
}}
pub unsafe fn layout(h:HWND){unsafe {
 let (w,height,x,side)=bounds(h);
 let extra=(height-600).min(124);
 let half=(side-52)/2;
 for (id,left,top,width,ht) in [
  (19,w-452,20,164,38),(21,w-278,20,122,38),(16,w-146,20,122,38),(7,x-155,94,118,36),(23,x+side-148,85,128,32),
  (9,34,168,x-60,height-312),(15,56,222,x-104,40),
  (22,44,height-116,(x-116)/2,40),(6,56+(x-116)/2,height-116,(x-116)/2,40),(12,26,height-46,w-52,38),
  (11,x+20,119+extra,side-40,29),(13,x+20,151+extra,side-40,40),
  (4,x+20,193+extra,side-40,40),(17,w-144,351+extra,100,40),
  (2,x+29,359+extra,side-167,24),(18,x+20,435+extra,side-40,36),
  (3,x+20,484+extra,half,40),(1,x+32+half,484+extra,side-52-half,40)]{
  let child=GetDlgItem(h,id);
  if !child.is_null(){MoveWindow(child,left,top,width,ht,1);}
 }
 InvalidateRect(h,null(),1);
}}
pub unsafe fn paint(h:HWND){unsafe {
 let (w,height,x,side)=bounds(h);
 let extra=(height-600).min(124);
 let mut ps:PAINTSTRUCT=zeroed();let dc=BeginPaint(h,&mut ps);
 SetDCBrushColor(dc,bg_color());FillRect(dc,&ps.rcPaint,GetStockObject(DC_BRUSH));
 let icon=LoadImageW(GetModuleHandleW(null()),1usize as _,IMAGE_ICON,48,48,LR_SHARED);
 DrawIconEx(dc,24,18,icon,42,42,0,null_mut(),DI_NORMAL);
 txt(dc,area(78,15,320,46),"VelaRoute",1,ink_color(),0);
 let version=env!("CARGO_PKG_VERSION");
 let caption=if w>=1040{format!("AmneziaWG  ·  Hysteria 2  ·  VLESS  ·  {version}")}else{version.to_owned()};
 txt(dc,area(215,18,w-685,42),&caption,3,muted_color(),DT_RIGHT);
 for r in [area(24,80,x-40,height-136),area(x,80,side,172+extra),area(x,266+extra,side,278)]{rect(dc,r,white_color(),line_color(),22)}
 txt(dc,area(44,94,152,36),"Профили",2,ink_color(),0);
 let mut list:RECT=zeroed();
 GetClientRect(GetDlgItem(h,9),&mut list);
 for (index,(left,width)) in profile_columns(list.right).into_iter().enumerate(){
  let title=["Название","Домен",if list.right<540{"Тип"}else{"Протокол"},"Пинг"][index];
  txt(dc,area(34+left,136,width,24),title,3,muted_color(),if index==3{DT_RIGHT}else{0});
 }
 txt(dc,area(x+20,90,side-172,24),"Состояние туннеля",3,muted_color(),0);
 if extra>=78{
  ROWS.with(|rows|{
   let rows=rows.borrow();let current=rows.first().map(|r|r.title.as_str()).unwrap_or("Нет профиля");
   txt(dc,area(x+20,126,side-40,40),current,1,ink_color(),0);
   if extra>=100&&!rows.is_empty(){
    txt(dc,area(x+20,172,side-40,26),if rows[0].xhttp{"VLESS   /   XHTTP"}else if rows[0].xr{"VLESS   /   REALITY"}else if rows[0].hy{"Hysteria 2   /   QUIC"}else{"AmneziaWG   /   UDP"},0,blue_color(),0);
   }
  });
 }
 txt(dc,area(x+20,279+extra,side-40,32),"Добавить профиль",2,ink_color(),0);
 txt(dc,area(x+20,321+extra,side-40,24),"Вставка сразу добавит профиль",3,muted_color(),0);
 rect(dc,area(x+20,351+extra,side-149,40),white_color(),line_color(),10);
 txt(dc,area(x+20,405+extra,side-40,24),"vless://  ·  vpn://  ·  hy2://  ·  https://",3,muted_color(),0);
 EndPaint(h,&ps);
}}
pub unsafe fn color(dc:HDC,child:HWND)->isize{unsafe {
 let id=GetDlgCtrlID(child);
 SetTextColor(dc,match id{11 if matches!(STATE.get(),4|6)=>tone(rgb(0x007758),rgb(0x56dbb1)),11=>ink_color(),12=>tone(rgb(0x99401d),rgb(0xffbb95)),_=>muted_color()});
 let bg=if id==12{bg_color()}else{white_color()};
 SetBkColor(dc,bg);SetDCBrushColor(dc,bg);
 GetStockObject(DC_BRUSH) as isize
}}
pub unsafe fn draw(i:&Item){unsafe {
 let dc=i.dc;let r=i.r;
 if i.id==9{
  SetDCBrushColor(dc,white_color());FillRect(dc,&r,GetStockObject(DC_BRUSH));
  ROWS.with(|rows|{
   let rows=rows.borrow();
   if let Some(row)=rows.get(i.index as usize){
    let active=i.index==0;
    let mut tile=r;tile.bottom-=4;
    if active{
     rect(dc,tile,tone(rgb(0xe4f1ff),rgb(0x213f60)),tone(rgb(0xe4f1ff),rgb(0x213f60)),12);
     rect(dc,area(r.left+2,r.top+9,4,26),blue_color(),blue_color(),4);
    }
    let width=r.right-r.left;
    let cols=profile_columns(width);
    let cell=|i:usize|area(r.left+cols[i].0,r.top,cols[i].1,r.bottom-r.top-4);
    let protocol=if row.xhttp{"XHTTP"}else if row.xr{"VLESS"}else{match (width<540,row.hy){
     (true,true)=>"HY2",(true,false)=>"AWG",(false,true)=>"Hysteria 2",(false,false)=>"AmneziaWG"}
    };
    txt(dc,cell(0),&row.title,if active{2}else{0},if active{blue_color()}else{ink_color()},0);
    txt(dc,cell(1),if row.host.is_empty(){"—"}else{&row.host},if width<540{3}else{0},ink_color(),0);
    txt(dc,cell(2),protocol,3,muted_color(),0);
    txt(dc,cell(3),&row.ping,3,if row.ping.ends_with("мс"){tone(rgb(0x007758),rgb(0x56dbb1))}else{muted_color()},DT_RIGHT);
   }
  });
 }else{
  let enabled=IsWindowEnabled(i.hwnd)!=0;
  let selected=(50..=53).contains(&i.id)&&DETAILS.with(|v|v.borrow().0+50==i.id as usize);
  let primary=(matches!(i.id,4|41)||selected)&&enabled;
  let pressed=i.state&1!=0;
  let bg=if !enabled{tone(rgb(0xf0f2f5),rgb(0x222d3b))}else if i.id==41{if pressed{rgb(0x932126)}else{rgb(0xc42b32)}}else if primary{if pressed{rgb(0x005398)}else if STATE.get()>=2{rgb(0x99401d)}else{rgb(0x0067c0)}}else if pressed{tone(rgb(0xe3effc),rgb(0x304b68))}else{white_color()};
  let fg=if !enabled{tone(rgb(0x7d8b99),rgb(0x90a2b7))}else if primary{0xffffff}else if i.id==6{tone(rgb(0xb12c33),rgb(0xff9297))}else{ink_color()};
  let mut title=[0u16;96];let n=GetWindowTextW(i.hwnd,title.as_mut_ptr(),96);
  if matches!(i.id,16|19|21|40|41|59){SetDCBrushColor(dc,bg_color());FillRect(dc,&r,GetStockObject(DC_BRUSH));}else{SetDCBrushColor(dc,white_color());FillRect(dc,&r,GetStockObject(DC_BRUSH));}
  rect(dc,r,bg,if primary{bg}else{line_color()},12);
  txt(dc,r,&String::from_utf16_lossy(&title[..n as usize]),0,fg,DT_CENTER);
 }
 if i.state&16!=0{let mut b=r;InflateRect(&mut b,-4,-4);DrawFocusRect(dc,&b);}
}}
pub unsafe fn controls(h:HWND,instance:HINSTANCE){unsafe {
 let font=|height,weight|CreateFontW(height,0,0,0,weight,0,0,0,1,0,0,5,0,wide("Segoe UI").as_ptr());
 let fonts=[font(-16,400),font(-26,600),font(-18,600),font(-14,400)];
 FONTS.set(fonts);
 let btn=WS_TABSTOP|11;
 for (id,kind,title,x,y,width,height,style,f) in [
 (11,"STATIC","Проверка службы…",420,119,330,29,0,2),
 (13,"STATIC","",420,151,328,40,0,3),
 (12,"STATIC","",26,554,740,38,0,3),
 (15,"STATIC","Добавьте первый профиль",62,237,284,36,0,0),
 (9,"LISTBOX","",34,168,340,288,WS_TABSTOP|WS_VSCROLL|0x151,0),
 (21,"BUTTON","Настройки",460,20,122,38,btn,0),
 (19,"BUTTON","Тема",400,20,164,38,btn,0),
 (16,"BUTTON","Обновления",588,20,180,38,btn,0),
 (23,"BUTTON","Внешний IP",420,85,128,32,btn,3),
 (7,"BUTTON","Пинг всех",245,94,118,36,btn,0),
 (22,"BUTTON","Переименовать",44,484,150,40,btn,0),
 (6,"BUTTON","Удалить",44,484,320,40,btn,0),
 (4,"BUTTON","Подключить",420,193,328,40,btn,0),
 (17,"BUTTON","Вставить",648,351,100,40,btn,0),
 (2,"EDIT","",429,359,201,24,WS_TABSTOP|0xa0,0),
 (3,"BUTTON","Добавить",420,484,158,40,btn,0),
 (18,"BUTTON","Кабинет Amnezia Premium ↗",420,435,328,36,btn,0),
 (1,"BUTTON","Файл или QR",590,484,158,40,btn,0)]{
 let c=CreateWindowExW(0,wide(kind).as_ptr(),wide(title).as_ptr(),WS_CHILD|style|if id==9{0}else{WS_VISIBLE},x,y,width,height,h,id as usize as _,instance,null());
 SendMessageW(c,WM_SETFONT,fonts[f] as usize,1);
 if (id<10&&id!=2)||id==16||id==22||id==23{EnableWindow(c,0);}
 }
 SendMessageW(GetDlgItem(h,9),LB_SETITEMHEIGHT,0,48);
 SendMessageW(GetDlgItem(h,2),0x00C5,1048576,0);
}}

use windows_sys::Win32::UI::Input::KeyboardAndMouse::{SetFocus,GetFocus};
thread_local!{
 static DELETE_WINDOW:Cell<HWND>=const{Cell::new(null_mut())};
 static TARGET:std::cell::RefCell<Option<(String,String)>>=const{std::cell::RefCell::new(None)};
}
pub fn dialog()->HWND{DELETE_WINDOW.get()}

unsafe fn finish(h:HWND,remove:bool){unsafe {
 let owner=GetWindow(h,GW_OWNER);
 let edit=GetDlgItem(h,42);
 let mut cmd="forget-selected";
 let mut suffix=String::new();
 if remove&&!edit.is_null(){
  let mut buf=[0u16;257];let n=GetWindowTextW(edit,buf.as_mut_ptr(),257);
  let title=String::from_utf16_lossy(&buf[..n as usize]);
  if title.trim().is_empty(){SetFocus(edit);return}
  suffix=format!("\n{}",title.trim());cmd="rename";
 }
 let selected=TARGET.with(|t|t.take());
 DELETE_WINDOW.set(null_mut());
 EnableWindow(owner,1);
 DestroyWindow(h);
 SetForegroundWindow(owner);
 SetFocus(GetDlgItem(owner,6));
 if remove{
  if let Some((id,_))=selected{request(owner,cmd,(id+&suffix).into_bytes())}
 }
}}

unsafe extern "system" fn delete_proc(h:HWND,m:u32,w:usize,l:isize)->isize{unsafe {
 match m{
  WM_PAINT=>{
   let mut ps:PAINTSTRUCT=zeroed();let dc=BeginPaint(h,&mut ps);
   SetDCBrushColor(dc,bg_color());FillRect(dc,&area(0,136,456,80),GetStockObject(DC_BRUSH));
   SetDCBrushColor(dc,white_color());FillRect(dc,&area(0,0,456,136),GetStockObject(DC_BRUSH));
   rect(dc,area(0,135,456,1),line_color(),line_color(),0);
   if !GetDlgItem(h,42).is_null(){txt(dc,area(24,16,408,35),"Название профиля",1,ink_color(),0);}else{
   txt(dc,area(24,16,408,35),"Удалить профиль?",1,ink_color(),0);
   TARGET.with(|t|if let Some((_,title))=t.borrow().as_ref(){
    txt(dc,area(24,56,408,28),title,2,blue_color(),0);
   });
   txt(dc,area(24,90,408,28),"Исходный файл и другие профили сохранятся.",0,muted_color(),0);}
   EndPaint(h,&ps);
  },
  WM_DRAWITEM=>{draw(&*(l as *const Item));return 1},
  WM_CLOSE=>finish(h,false),
  WM_COMMAND if w>>16==0=>match w&65535{
   2|40=>finish(h,false),
   41 if l as HWND==GetDlgItem(h,41)=>finish(h,true),
   _=>{}
  },
  _=>return DefWindowProcW(h,m,w,l),
 };0
}}
pub unsafe fn dialog_key(h:HWND,msg:&MSG)->bool{unsafe {
 if msg.message==WM_KEYDOWN{
  match msg.wParam{
   27=>{finish(h,false);return true},
   13=>{finish(h,GetFocus()==GetDlgItem(h,41)||GetFocus()==GetDlgItem(h,42));return true},
   _=>{}
  }
 }
 IsDialogMessageW(h,msg)!=0
}}
pub unsafe fn profile_dialog(owner:HWND,rename:bool){unsafe {
 if !dialog().is_null()||STATE.get()!=1{return}
 let Some(row)=ROWS.with(|rs|rs.borrow().first().map(|r|(r.id.clone(),r.title.clone()))) else{return};
 let instance=GetModuleHandleW(null());
 let class=wide("VelaRouteDeleteProfile");
 let mut wc:WNDCLASSW=zeroed();
 wc.lpfnWndProc=Some(delete_proc);wc.lpszClassName=class.as_ptr();wc.hInstance=instance;
 wc.hIcon=LoadIconW(instance,1usize as _);
 wc.hCursor=LoadCursorW(null_mut(),IDC_ARROW);
 wc.hbrBackground=GetSysColorBrush(COLOR_BTNFACE);
 RegisterClassW(&wc);
 let style=WS_POPUP|WS_CAPTION|WS_SYSMENU|WS_CLIPCHILDREN;
 let mut r=area(0,0,456,216);AdjustWindowRectEx(&mut r,style,0,WS_EX_DLGMODALFRAME);
 let (width,height)=(r.right-r.left,r.bottom-r.top);
 let mut parent:RECT=zeroed();GetWindowRect(owner,&mut parent);
 let h=CreateWindowExW(WS_EX_DLGMODALFRAME,class.as_ptr(),wide(if rename{"VelaRoute · Название профиля"}else{"VelaRoute · Удаление профиля"}).as_ptr(),style,
  (parent.left+parent.right-width)/2,(parent.top+parent.bottom-height)/2,width,height,owner,null_mut(),instance,null());
 if h.is_null(){label(owner,12,"Не удалось открыть подтверждение удаления.");return}
 theme::title(h);
 for (id,x,title) in [(40,24,"Отмена"),(41,234,if rename{"Сохранить"}else{"Удалить"})]{
  let b=CreateWindowExW(0,wide("BUTTON").as_ptr(),wide(title).as_ptr(),WS_CHILD|WS_VISIBLE|WS_TABSTOP|11,x,156,198,40,h,id as usize as _,instance,null());
  if b.is_null(){DestroyWindow(h);return}
  SendMessageW(b,WM_SETFONT,FONTS.get()[0] as usize,1);
 }
 if rename{
  let edit=CreateWindowExW(WS_EX_CLIENTEDGE,wide("EDIT").as_ptr(),wide(&row.1).as_ptr(),WS_CHILD|WS_VISIBLE|WS_TABSTOP|0x80,24,66,408,36,h,42usize as _,instance,null());
  if edit.is_null(){DestroyWindow(h);return}
  SendMessageW(edit,WM_SETFONT,FONTS.get()[0] as usize,1);
  SendMessageW(edit,0xC5,64,0);
 }
 TARGET.with(|t|t.replace(Some(row)));DELETE_WINDOW.set(h);
 EnableWindow(owner,0);ShowWindow(h,SW_SHOW);SetFocus(GetDlgItem(h,if rename{42}else{40}));
}}

// Settings is an owned window, so the main timer cannot race a change.
thread_local! {
 static SETTINGS:Cell<HWND>=const{Cell::new(null_mut())};
 static DIRECT:std::cell::RefCell<Vec<String>>=std::cell::RefCell::new(Vec::new());
 static DETAILS:std::cell::RefCell<(usize,String,String,String)>=std::cell::RefCell::new((0,String::new(),String::new(),String::new()));
}
pub fn settings_window()->HWND{SETTINGS.get()}
unsafe fn close_settings(h:HWND){unsafe {
 let owner=GetWindow(h,GW_OWNER);
 SETTINGS.set(null_mut());
 EnableWindow(owner,1);
 DestroyWindow(h);
 SetForegroundWindow(owner);
 SetFocus(GetDlgItem(owner,21));
}}
unsafe extern "system" fn settings_proc(h:HWND,m:u32,w:usize,l:isize)->isize{unsafe {
 match m{
  WM_PAINT=>{
   let mut ps:PAINTSTRUCT=zeroed();let dc=BeginPaint(h,&mut ps);
   SetDCBrushColor(dc,bg_color());FillRect(dc,&ps.rcPaint,GetStockObject(DC_BRUSH));
   rect(dc,area(16,16,528,184),white_color(),line_color(),16);
   rect(dc,area(16,214,528,196),white_color(),line_color(),16);
   DETAILS.with(|v|txt(dc,area(34,26,306,32),&v.borrow().3,2,ink_color(),0));
   txt(dc,area(34,57,306,24),"Авто выбирает доступный DNS.",3,muted_color(),0);
   txt(dc,area(34,224,480,30),"Сетевые движки",2,ink_color(),0);
   txt(dc,area(34,254,490,24),"Из совместимого выпуска VelaRoute. Нужен доступ к GitHub.",3,muted_color(),0);
   DETAILS.with(|v|{
    let v=v.borrow();
    txt(dc,area(34,286,226,40),&format!("Hysteria 2  ·  {}",v.1),0,ink_color(),0);
    txt(dc,area(34,340,226,40),&format!("AmneziaWG  ·  {}",v.2),0,ink_color(),0);
   });
   rect(dc,area(16,418,528,108),white_color(),line_color(),16);
   txt(dc,area(34,422,494,24),"Вне VPN  ·  только HTTP CONNECT к IPv4 на порту 443",0,ink_color(),0);
   txt(dc,area(34,445,494,22),if STATE.get()>=2{"Для изменений отключите туннель."}else{"В программе укажите HTTP-прокси 127.0.0.1:18081 для HTTPS"},3,muted_color(),0);
   EndPaint(h,&ps);
  },
  WM_DRAWITEM=>{draw(&*(l as *const Item));return 1},
  WM_CLOSE=>close_settings(h),
  WM_COMMAND if w>>16==0=>{
   let id=w&65535;
   if id==2||id==59{close_settings(h);return 0}
   if id==64&&matches!(STATE.get(),0|1)&&!BUSY.get(){
    if confirm(h,"Проверить example.com через Cloudflare, Quad9 и Google без VPN? Сервисы увидят ваш IP."){
     let owner=GetWindow(h,GW_OWNER);close_settings(h);request(owner,"dns-check",vec![]);
    }
    return 0
   }
   if matches!(id,62|63)&&STATE.get()<2&&!BUSY.get(){
    if id==63&&!confirm(h,"Отключить подписку и оставить все профили на устройстве?"){return 0}
    let owner=GetWindow(h,GW_OWNER);close_settings(h);
    request(owner,if id==62{"feed-refresh"}else{"feed-off"},vec![]);return 0
   }
   if matches!(id,60|61)&&STATE.get()<2&&!BUSY.get(){
    let paths=DIRECT.with(|v|v.borrow().clone());
    let (cmd,data)=if id==60{
     let Some(path)=direct_file(h) else{return 0};
     let action=if paths.iter().any(|p|p.to_lowercase()==path.to_lowercase()){"Убрать из исключений"}else{"Разрешить прямой выход даже при Kill Switch"};
     if !confirm(h,&format!("{action}?\n{path}\n\nТолько через HTTP-прокси 127.0.0.1:18081 для HTTPS. После отключения VPN выключите прокси в программе.")){return 0}
     ("direct-toggle",path.into_bytes())
    }else{
     if !confirm(h,&format!("{}\n\nОчистить все исключения?",paths.join("\n"))){return 0}
     ("direct-clear",vec![])
    };
    let owner=GetWindow(h,GW_OWNER);close_settings(h);request(owner,cmd,data);return 0
   }
   if !(50..=58).contains(&id)||STATE.get()>=2||BUSY.get(){return 0}
   let cmd=["dns-0","dns-1","dns-2","dns-3","update-hy","update-awg","reset-hy","reset-awg","guard-toggle"][id-50];
   if id==58&&!confirm(h,"Изменить Kill Switch? Во время работы службы он блокирует выход вне полного туннеля, кроме разрешённых соединений через локальный прокси. При остановке службы защита снимается."){return 0}
   if (54..=57).contains(&id) {
    let name=if id%2==0{"Hysteria 2"}else{"AmneziaWG"};
    let question=if id<56{format!("Проверить обновления {name} и установить совместимую сборку из GitHub, если она доступна?")}else{format!("Вернуть встроенную версию {name}?")};
    if !confirm(h,&question){return 0}
   }
   let owner=GetWindow(h,GW_OWNER);close_settings(h);request(owner,cmd,vec![]);
  },
  _=>return DefWindowProcW(h,m,w,l)
 };0
}}
pub unsafe fn settings(owner:HWND){unsafe {
 if !dialog().is_null()||!settings_window().is_null(){return}
 let Ok(exe)=std::env::current_exe() else{return};
 let Ok(result)=Command::new(exe.with_file_name("VelaEngine.exe")).arg("settings").creation_flags(0x08000000).output() else{label(owner,12,"Не удалось открыть настройки.");return};
 let output=String::from_utf8_lossy(&result.stdout);
 let mut lines=output.lines();
 let values:Vec<_>=lines.next().unwrap_or("").split_whitespace().collect();
 let paths:Vec<String>=lines.map(String::from).collect();
 let list=if paths.first().is_some_and(|s|s=="!"){"Сброс повреждённого списка".to_owned()}else{format!("Список / очистить · {}",paths.len())};
 let empty=paths.is_empty();
 DIRECT.with(|v|*v.borrow_mut()=paths);
 if !result.status.success()||values.len()!=5{label(owner,12,"Не удалось прочитать настройки.");return}
 let mode=values[0].parse::<usize>().unwrap_or(0);
 let active=match values[3]{"1"=>"Cloudflare","2"=>"Quad9","3"=>"Google",_=>""};
 let title=if matches!(STATE.get(),2|4|5|6|7)&&!active.is_empty(){format!("DNS туннеля  ·  {active}")}else{"DNS туннеля".into()};
 DETAILS.with(|v|*v.borrow_mut()=(mode,values[1].into(),values[2].into(),title));
 let instance=GetModuleHandleW(null());
 let class=wide("VelaRouteSettings");
 let mut wc:WNDCLASSW=zeroed();
 wc.lpfnWndProc=Some(settings_proc);wc.lpszClassName=class.as_ptr();wc.hInstance=instance;
 wc.hCursor=LoadCursorW(null_mut(),IDC_ARROW);wc.hIcon=LoadIconW(instance,1usize as _);
 RegisterClassW(&wc);
 let style=WS_POPUP|WS_CAPTION|WS_SYSMENU|WS_CLIPCHILDREN;
 let mut r=area(0,0,560,640);AdjustWindowRectEx(&mut r,style,0,WS_EX_DLGMODALFRAME);
 let (width,height)=(r.right-r.left,r.bottom-r.top);
 let mut parent:RECT=zeroed();GetWindowRect(owner,&mut parent);
 let h=CreateWindowExW(WS_EX_DLGMODALFRAME,class.as_ptr(),wide("VelaRoute · Настройки").as_ptr(),style,
  (parent.left+parent.right-width)/2,(parent.top+parent.bottom-height)/2,width,height,owner,null_mut(),instance,null());
 if h.is_null(){return}
 theme::title(h);
 for (id,x,y,width,title) in [(64,350,34,176,"Проверить DNS"),(50,34,90,240,"Авто"),(51,286,90,240,"Cloudflare  ·  1.1.1.1"),(52,34,140,240,"Quad9  ·  9.9.9.9"),(53,286,140,240,"Google  ·  8.8.8.8"),
 (54,266,286,120,"Обновить"),(55,266,340,120,"Обновить"),(56,396,286,130,"Вернуть"),(57,396,340,130,"Вернуть"),(60,34,474,232,"Добавить / убрать EXE"),(61,276,474,250,list.as_str()),(58,34,538,348,if values[4]=="true"{"Kill Switch  ·  Включён"}else{"Kill Switch  ·  Выключен"}),(59,404,538,138,"Закрыть"),(62,34,586,232,"Обновить подписку"),(63,276,586,250,"Отключить подписку")]{
  let text=if id==50+mode{format!("✓  {title}")}else{title.to_owned()};
  let b=CreateWindowExW(0,wide("BUTTON").as_ptr(),wide(&text).as_ptr(),WS_CHILD|WS_VISIBLE|WS_TABSTOP|11,x,y,width,40,h,id as _,instance,null());
  if b.is_null(){DestroyWindow(h);return}
  SendMessageW(b,WM_SETFONT,FONTS.get()[0] as usize,1);
  if STATE.get()>=2&&id!=59||id==61&&empty{EnableWindow(b,0);}
 }
 SETTINGS.set(h);EnableWindow(owner,0);ShowWindow(h,SW_SHOW);SetFocus(GetDlgItem(h,59));
}}
