use super::*;
use std::time::Instant;
thread_local!{
 static LAST:Cell<Option<(u32,u64,u64,Instant)>>=const{Cell::new(None)};
 static LOOKUP:Cell<bool>=const{Cell::new(false)};
}
pub const READY:u32=WM_APP+50;
static RESPONSE:std::sync::Mutex<Option<(u32,String)>>=std::sync::Mutex::new(None);

pub fn rate(old:u64,new:u64,seconds:f64)->Option<f64>{
 if !(0.1..=15.0).contains(&seconds){return None}
 Some(new.checked_sub(old)? as f64*8e-6/seconds)
}
fn sample(s:&str)->Option<(u32,u64,u64,&str)>{
 let mut fields=s.splitn(4,' ');
 Some((fields.next()?.parse().ok()?,fields.next()?.parse().ok()?,fields.next()?.parse().ok()?,fields.next()?))
}
pub unsafe fn refresh(h:HWND,s:&str){unsafe{
 let connected=matches!(STATE.get(),4|6);
 let parsed=sample(s);
 EnableWindow(GetDlgItem(h,23),(connected&&parsed.is_some()&&!LOOKUP.get()) as i32);
 let Some((pid,rx,tx,summary))=parsed else{LAST.set(None);SetWindowTextW(h,wide("VelaRoute").as_ptr());return};
 let now=Instant::now();
 let mut text=summary.to_string();
 if let Some((id,a,b,t))=LAST.replace(Some((pid,rx,tx,now))){
  let dt=now.duration_since(t).as_secs_f64();
  if id==pid{
   if let (Some(d),Some(u))=(rate(a,rx,dt),rate(b,tx,dt)){
    text.push_str(&format!("\r\n↓ {d:.2}   ↑ {u:.2} Мбит/с"));
   }
  }
 }
 if connected{label(h,13,&text)}
 SetWindowTextW(h,wide(&format!("VelaRoute  ·  {summary}")).as_ptr());
}}
pub unsafe fn lookup(h:HWND){unsafe{
 if !matches!(STATE.get(),4|6)||LOOKUP.get(){return}
 let Some((pid,..))=LAST.get() else{return};
 if !confirm(h,"Проверить внешний IP через VPN? Сервис ipwho.is увидит адрес выхода."){return}
 LOOKUP.set(true);EnableWindow(GetDlgItem(h,23),0);label(h,23,"Проверка…");
 let window=h as usize;
 std::thread::spawn(move||{
  let mut out=String::new();
  let prefix=format!("{pid} ");
  let value=if engine("exit-info",&[],&mut out).ok()==Some(0){out.strip_prefix(&prefix).unwrap_or("")}else{""};
  *RESPONSE.lock().unwrap()=Some((pid,value.to_owned()));
  PostMessageW(window as HWND,READY,0,0);
 });
}}
pub unsafe fn show(h:HWND){unsafe{
 LOOKUP.set(false);label(h,23,"Внешний IP");
 let Some((pid,s))=RESPONSE.lock().unwrap().take() else{return};
 if !matches!(STATE.get(),4|6)||LAST.get().map(|x|x.0)!=Some(pid){return}
 EnableWindow(GetDlgItem(h,23),1);
 let text=if s.is_empty(){"Не удалось проверить IP через VPN.".to_owned()}else{s.replace("  ·  ","\n")};
 MessageBoxW(h,wide(&text).as_ptr(),wide("Выход VPN  ·  ipwho.is").as_ptr(),MB_OK|MB_ICONINFORMATION);
}}
#[cfg(test)]
mod tests{
 use super::*;
 #[test]fn sampling(){assert_eq!(rate(0,500000,4.),Some(1.));assert_eq!(rate(2,1,1.),None);assert_eq!(rate(0,1,30.),None);assert_eq!(sample("42 1 2 00:01"),Some((42,1,2,"00:01")));assert!(sample("old").is_none());}
}
