package main
import("bytes";"compress/zlib";"encoding/base64";"encoding/binary";"encoding/json";"testing")
func TestImport(t *testing.T){
 key:=base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{7},32))
 s:="[Interface]\nPrivateKey = "+key+"\nAddress = 10.1.1.2/32\nJc = 4\nJmin = 15\nJmax = 80\nDNS = 1.1.1.1\n[Peer]\nPublicKey = "+key+"\nAllowedIPs = 0.0.0.0/0, ::/0\nEndpoint = example.com:443\n"
 if v,e:=parse(s);e!=nil||v!=s{t.Fatal("conf")}
 inner,_:=json.Marshal(map[string]string{"config":s})
 for _,last:=range []any{string(inner),json.RawMessage(inner)}{
 raw,_:=json.Marshal(map[string]any{"containers":[]any{map[string]any{"container":"amnezia-awg","awg":map[string]any{"last_config":last}}}})
 var b bytes.Buffer;binary.Write(&b,binary.BigEndian,uint32(len(raw)));w:=zlib.NewWriter(&b);w.Write(raw);w.Close()
 for _,blob:=range [][]byte{raw,b.Bytes(),b.Bytes()[4:]}{
 if v,e:=parse("vpn://"+base64.RawURLEncoding.EncodeToString(blob));e!=nil||v!=s{t.Fatal("vpn")}
 }
 }
 for _,bad:=range []string{"vpn://xxx","vpn://e30","[Interface]",s+"PreUp = cmd",s+"\x00",s+s}{if _,e:=parse(bad);e==nil{t.Fatal("accepted invalid input")}}
}
func TestNativeAndPremium(t *testing.T){
 key:=base64.StdEncoding.EncodeToString(bytes.Repeat([]byte{9},32))
 s:="[Interface]\nPrivateKey = "+key+"\nAddress = 192.0.2.3/32\n# Sample - PC\n[Peer]\nPublicKey = "+key+"\nAllowedIPs = 0.0.0.0/0, ::/0\nEndpoint = example.org:443\n"
 for _,input:=range []string{s,"vpn://"+base64.RawURLEncoding.EncodeToString([]byte(s)),"vpn://"+base64.StdEncoding.EncodeToString([]byte(s))}{
  title:=""
  if _,err:=parseNamed(input,&title);err!=nil||title!="Sample - PC"{t.Fatal("native import")}
 }
 if _,err:=parse("vpn://"+base64.RawURLEncoding.EncodeToString([]byte(s+"PostUp = bad")));err!=unsupported{t.Fatal("script")}
 if _,err:=parse(`{"api_endpoint":"https://example.invalid"}`);err!=subscription{t.Fatal("subscription")}
}

func TestProfileDisplayTitle(t *testing.T){
 for _,s:=range []string{"a\u202eb","a\u2028b","a\u2029b","a\tb","a\nb"}{
  if safeTitle(s)!=""{t.Fatal("unsafe profile title")}
 }
 if safeTitle("Север №1")!="Север №1"{t.Fatal("ordinary name rejected")}
}
