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