use serde_json::json;
use std::{collections::HashMap,ffi::{CStr,CString,c_char}};
use url::Url;

uniffi::setup_scaffolding!();

#[uniffi::export]
pub fn config(link:String, port:u16, login:String, password:String)->Option<String>{
    if port==0 || port==65535 || login.is_empty()!=password.is_empty() || link.len()>8192 {return None}
    let u=Url::parse(link.trim()).ok()?;
    if u.scheme()!="vless" || u.password().is_some() || !matches!(u.path(),""|"/"){return None}
    let server=u.host_str()?.trim_matches(&['[',']'][..]);
    let id=uuid::Uuid::parse_str(u.username()).ok()?.to_string();
    let mut q=HashMap::new();
    for (k,v) in u.query_pairs(){
        if !matches!(&*k,"type"|"security"|"sni"|"fp"|"pbk"|"sid"|"flow"|"encryption"|"spx"|"headerType") || q.insert(k.into_owned(),v.into_owned()).is_some(){return None}
    }
    let get=|k:&str|q.get(k).map(String::as_str).unwrap_or("");
    let sid=get("sid");
    let pk=get("pbk");
    if get("security")!="reality" || !matches!(get("type"),""|"tcp"|"raw")
       || !matches!(get("flow"),""|"xtls-rprx-vision") || !matches!(get("encryption"),""|"none")
       || !matches!(get("headerType"),""|"none") || get("sni").is_empty()
       || pk.len()!=43 || !pk.bytes().all(|c|c.is_ascii_alphanumeric()||c==b'-'||c==b'_')
       || sid.len()>16 || sid.len()%2!=0 || !sid.bytes().all(|c|c.is_ascii_hexdigit()) || u.port()?==0 {return None}
    let auth=!login.is_empty();
    let accounts=json!([{"user":login,"pass":password}]);
    let inbound=|protocol:&str,p:u16,settings:serde_json::Value|json!({
        "listen":"127.0.0.1","port":p,"protocol":protocol,"settings":settings
    });
    let socks=if auth {json!({"auth":"password","accounts":accounts,"udp":true})}
              else {json!({"auth":"noauth","udp":true})};
    let http=if auth {json!({"accounts":accounts})}else{json!({})};
    Some(json!({
        "log":{"loglevel":"none"},
        "inbounds":[inbound("socks",port,socks),inbound("http",port+1,http)],
        "outbounds":[{"protocol":"vless","settings":{"vnext":[{"address":server,"port":u.port()?,
            "users":[{"id":id,"encryption":"none","flow":get("flow")}]}]},
            "streamSettings":{"network":"raw","security":"reality","realitySettings":{
                "serverName":get("sni"),"fingerprint":q.get("fp").map(String::as_str).unwrap_or("chrome"),
                "password":pk,"shortId":sid,"spiderX":get("spx")
            }}
        }]
    }).to_string())
}

// Caller owns a valid NUL-terminated UTF-8 link until return.
#[no_mangle]
pub unsafe extern "C" fn vr_config(link:*const c_char,port:u16)->*mut c_char{
    if link.is_null(){return std::ptr::null_mut()}
    CStr::from_ptr(link).to_str().ok()
        .and_then(|s|config(s.into(),port,String::new(),String::new()))
        .and_then(|s|CString::new(s).ok()).map(CString::into_raw).unwrap_or_default()
}
#[no_mangle]
pub unsafe extern "C" fn vr_free(ptr:*mut c_char){
    if !ptr.is_null(){drop(CString::from_raw(ptr))}
}

#[test]
fn profile(){
    let url=format!("vless://00000000-0000-4000-8000-000000000001@example.com:443?security=reality&type=tcp&flow=xtls-rprx-vision&pbk={}&sni=example.com&sid=ab","A".repeat(43));
    let build=|s|config(s,10808,"u".into(),"p".into());
    let v:serde_json::Value=serde_json::from_str(&build(url.clone()).unwrap()).unwrap();
    assert_eq!(v["inbounds"][1]["port"],10809);
    assert_eq!(v["inbounds"][0]["settings"]["auth"],"password");
    assert_eq!(v["outbounds"][0]["settings"]["vnext"][0]["address"],"example.com");
    for bad in ["&sid=12","&extra=bad","&listen=0.0.0.0","1"]{assert!(build(format!("{url}{bad}")).is_none())}
    assert!(build(url.replace("tcp","xhttp")).is_none());
}
