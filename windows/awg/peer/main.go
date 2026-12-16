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
func main(){
 a,_:=ecdh.X25519().GenerateKey(rand.Reader)
 b,_:=ecdh.X25519().GenerateKey(rand.Reader)
 adapter:=tuntest.NewChannelTUN()
 dev:=device.NewDevice(adapter.TUN(),conn.NewStdNetBind(),device.NewLogger(device.LogLevelSilent,""))
 defer dev.Close()
 cfg:=fmt.Sprintf("private_key=%x\nlisten_port=0\njc=4\njmin=15\njmax=80\ns1=15\ns2=18\nh1=123456\nh2=67543\nh3=123123\nh4=32345\npublic_key=%x\nallowed_ip=192.0.2.3/32\n",b.Bytes(),a.PublicKey().Bytes())
 if dev.IpcSet(cfg)!=nil{fmt.Fprintln(os.Stderr,"peer config rejected");os.Exit(1)};if dev.Up()!=nil{fmt.Fprintln(os.Stderr,"peer bind failed");os.Exit(1)}
 state,_:=dev.IpcGet();_,rest,_:=strings.Cut(state,"listen_port=");port,_,_:=strings.Cut(rest,"\n");if port==""||port=="0"{fmt.Fprintln(os.Stderr,"no peer port");os.Exit(1)}
 fmt.Println(port,base64.StdEncoding.EncodeToString(a.Bytes()),base64.StdEncoding.EncodeToString(b.PublicKey().Bytes()))
 deadline:=time.After(75*time.Second)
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