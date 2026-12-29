// CI only. No private material on disk or in job logs.
package main
import (
 "bytes"
 "crypto/ecdh"
 "crypto/rand"
 "encoding/base64"
 "fmt"
 "os"
 "time"
 "strings"
 "github.com/amnezia-vpn/amneziawg-go/v3/conn"
 "github.com/amnezia-vpn/amneziawg-go/v3/device"
 "github.com/amnezia-vpn/amneziawg-go/v3/tun/tuntest"
)
// Do not log peer identities, packet bytes, or config values on the runner.
func milestone(format string,_ ...any){
 for _,word:=range []string{"Received handshake initiation","Sending handshake response","invalid mac1","Invalid handshake","Failed to send handshake","Failed to create response","Failed to receive"}{
  if strings.Contains(format,word){fmt.Fprintln(os.Stderr,"Test peer:",word);return}
 }
}
func main(){
 a,_:=ecdh.X25519().GenerateKey(rand.Reader)
 b,_:=ecdh.X25519().GenerateKey(rand.Reader)
 protection:=make([]byte,32);if _,err:=rand.Read(protection);err!=nil{panic(err)}
 adapter:=tuntest.NewChannelTUN()
 dev:=device.NewDevice(adapter.TUN(),conn.NewStdNetBind(),&device.Logger{Verbosef:milestone,Errorf:milestone})
 defer dev.Close()
 cfg:=fmt.Sprintf("private_key=%x\nlisten_port=0\njc=4\njmin=15\njmax=80\ns1=15\ns2=18\ns3=53\ns4=24\nheader_protection_key=%x\ncontent_padding_addition=24-37\nrekey_after_time=107-134\nrekey_timeout=5-6\nreject_after_time=173-211\nkeepalive_timeout=9-12\nmax_handshake_attempts=19-25\nrandom_trailers=true\ndisable_cookies=true\nh1=123456\nh2=67543\nh3=123123\nh4=32345\npublic_key=%x\nallowed_ip=192.0.2.3/32\n",b.Bytes(),protection,a.PublicKey().Bytes())
 if dev.IpcSet(cfg)!=nil{fmt.Fprintln(os.Stderr,"peer config rejected");os.Exit(1)};if dev.Up()!=nil{fmt.Fprintln(os.Stderr,"peer bind failed");os.Exit(1)}
 state,_:=dev.IpcGet();_,rest,_:=strings.Cut(state,"listen_port=");port,_,_:=strings.Cut(rest,"\n");if port==""||port=="0"{fmt.Fprintln(os.Stderr,"no peer port");os.Exit(1)}
 fmt.Println(port,base64.StdEncoding.EncodeToString(a.Bytes()),base64.StdEncoding.EncodeToString(b.PublicKey().Bytes()),base64.StdEncoding.EncodeToString(protection))
 deadline:=time.After(300*time.Second)
 for{
  select{
  case p:=<-adapter.Inbound:
   if len(p)<28||p[0]!=0x45||p[9]!=17||!bytes.Equal(p[28:],[]byte("VelaRoute-echo")){continue}
   // Swap both IPv4 addresses and UDP ports; both checksums remain valid.
   q:=bytes.Clone(p)
   copy(q[12:16],p[16:20]);copy(q[16:20],p[12:16]);copy(q[20:22],p[22:24]);copy(q[22:24],p[20:22])
   select{case adapter.Outbound<-q:case <-deadline:return}
  case <-deadline:return
  }
 }
}
