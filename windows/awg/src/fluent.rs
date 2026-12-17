use super::*;
use windows_sys::Win32::UI::Input::KeyboardAndMouse::IsWindowEnabled;

const fn rgb(n:u32)->u32{(n>>16)|((n&255)<<16)|(n&0xff00)}
pub const BG:u32=rgb(0xf1f5fa);
const INK:u32=rgb(0x172b42);
const MUTED:u32=rgb(0x51677e);
const LINE:u32=rgb(0xdbe4ef);
const BLUE:u32=rgb(0x0067c0);
const WHITE:u32=0xffffff;
thread_local!{
 pub static FONTS:Cell<[HFONT;4]>=const{Cell::new([null_mut();4])};
}

// Layout of Win32 DRAWITEMSTRUCT for x64.
#[repr(C)]
pub struct Item{kind:u32,id:u32,index:u32,action:u32,state:u32,hwnd:HWND,dc:HDC,r:RECT,data:usize}

unsafe fn rect(dc:HDC,r:RECT,fill:u32,edge:u32,radius:i32){
 let b=CreateSolidBrush(fill);let p=CreatePen(PS_SOLID,1,edge);
 let ob=SelectObject(dc,b);let op=SelectObject(dc,p);
 RoundRect(dc,r.left,r.top,r.right,r.bottom,radius,radius);
 SelectObject(dc,ob);SelectObject(dc,op);DeleteObject(b);DeleteObject(p);
}
unsafe fn txt(dc:HDC,mut r:RECT,s:&str,f:usize,color:u32,align:u32){
 let prev=SelectObject(dc,FONTS.get()[f]);
 SetBkMode(dc,TRANSPARENT as i32);SetTextColor(dc,color);
 DrawTextW(dc,wide(s).as_ptr(),-1,&mut r,DT_SINGLELINE|DT_VCENTER|DT_END_ELLIPSIS|DT_NOPREFIX|align);
 SelectObject(dc,prev);
}
fn area(x:i32,y:i32,w:i32,h:i32)->RECT{RECT{left:x,top:y,right:x+w,bottom:y+h}}
pub unsafe fn paint(h:HWND){
 let mut ps:PAINTSTRUCT=zeroed();let dc=BeginPaint(h,&mut ps);
 rect(dc,area(24,18,42,42),BLUE,BLUE,18);
 txt(dc,area(24,17,42,42),"V",1,WHITE,DT_CENTER);
 txt(dc,area(78,15,320,46),"VelaRoute",1,INK,0);
 txt(dc,area(264,18,302,42),"AmneziaWG   ·   0.4.0-awg.1",0,MUTED,DT_RIGHT);
 for r in [area(24,80,360,464),area(400,80,368,172),area(400,266,368,278)]{rect(dc,r,WHITE,LINE,22)}
 txt(dc,area(44,94,152,36),"Профили",2,INK,0);
 txt(dc,area(45,136,135,24),"Название",3,MUTED,0);
 txt(dc,area(228,136,116,24),"Пинг",3,MUTED,DT_RIGHT);
 txt(dc,area(420,94,330,24),"Состояние туннеля",3,MUTED,0);
 txt(dc,area(420,279,326,32),"Добавить профиль",2,INK,0);
 txt(dc,area(420,317,320,22),"Название  ·  необязательно",3,MUTED,0);
 txt(dc,area(420,388,320,24),"Ссылка HTTPS или ключ AmneziaWG",3,MUTED,0);
 for y in [343,415]{rect(dc,area(420,y,328,36),WHITE,LINE,10)}
 EndPaint(h,&ps);
}
pub unsafe fn color(dc:HDC,child:HWND)->isize{
 let id=GetDlgCtrlID(child);
 SetTextColor(dc,match id{11 if STATE.get()==4=>rgb(0x007758),11=>INK,12=>rgb(0x99401d),_=>MUTED});
 let bg=if id==12{BG}else{WHITE};
 SetBkColor(dc,bg);SetDCBrushColor(dc,bg);
 GetStockObject(DC_BRUSH) as isize
}
pub unsafe fn draw(i:&Item){
 let dc=i.dc;let r=i.r;
 if i.id==9{
  FillRect(dc,&r,GetStockObject(WHITE_BRUSH));
  ROWS.with(|rows|{
   let rows=rows.borrow();
   if let Some(row)=rows.get(i.index as usize){
    let active=i.index==0;
    let mut tile=r;tile.bottom-=4;
    if active{
     rect(dc,tile,rgb(0xe4f1ff),rgb(0xe4f1ff),12);
     rect(dc,area(r.left+2,r.top+9,4,26),BLUE,BLUE,4);
    }
    let mut a=r;a.left+=14;a.right-=108;a.bottom-=4;
    txt(dc,a,&row.title,if active{2}else{0},if active{BLUE}else{INK},0);
    let mut b=r;b.left=a.right;b.right-=10;b.bottom-=4;
    txt(dc,b,&row.ping,3,if row.ping.ends_with("мс"){rgb(0x007758)}else{MUTED},DT_RIGHT);
   }
  });
 }else{
  let enabled=IsWindowEnabled(i.hwnd)!=0;
  let primary=i.id==4&&enabled;
  let pressed=i.state&1!=0;
  let bg=if !enabled{rgb(0xf0f2f5)}else if primary{if pressed{rgb(0x005398)}else if STATE.get()>=2{rgb(0x99401d)}else{BLUE}}else if pressed{rgb(0xe3effc)}else{WHITE};
  let fg=if !enabled{rgb(0x7d8b99)}else if primary{WHITE}else if i.id==6{rgb(0xb12c33)}else{INK};
  let mut title=[0u16;96];let n=GetWindowTextW(i.hwnd,title.as_mut_ptr(),96);
  FillRect(dc,&r,GetStockObject(WHITE_BRUSH));
  rect(dc,r,bg,if primary{bg}else{LINE},12);
  txt(dc,r,&String::from_utf16_lossy(&title[..n as usize]),0,fg,DT_CENTER);
 }
 if i.state&16!=0{let mut b=r;InflateRect(&mut b,-4,-4);DrawFocusRect(dc,&b);}
}
pub unsafe fn controls(h:HWND,instance:HINSTANCE){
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
 (16,"BUTTON","Обновления",588,20,180,38,btn,0),
 (7,"BUTTON","Пинг всех",245,94,118,36,btn,0),
 (6,"BUTTON","Удалить выбранный",44,484,320,40,btn,0),
 (4,"BUTTON","Подключить",420,193,328,40,btn,0),
 (8,"EDIT","",429,350,310,24,WS_TABSTOP|0x80,0),
 (2,"EDIT","",429,422,310,24,WS_TABSTOP|0xa0,0),
 (3,"BUTTON","По ссылке",420,484,158,40,btn,0),
 (1,"BUTTON","Файл .conf",590,484,158,40,btn,0)]{
 let c=CreateWindowExW(0,wide(kind).as_ptr(),wide(title).as_ptr(),WS_CHILD|style|if id==9{0}else{WS_VISIBLE},x,y,width,height,h,id as usize as _,instance,null());
 SendMessageW(c,WM_SETFONT,fonts[f] as usize,1);
 if id<10||id==16{EnableWindow(c,0);}
 }
 SendMessageW(GetDlgItem(h,9),LB_SETITEMHEIGHT,0,48);
 SendMessageW(GetDlgItem(h,8),0x00C5,48,0);
 SendMessageW(GetDlgItem(h,2),0x00C5,1048576,0);
}
