package main
import "github.com/amnezia-vpn/amneziawg-windows/v3/conf"

func validateNative(s string)(string,error){
 c,e:=conf.FromWgQuick(s,name)
 if e!=nil||len(c.Peers)!=1||len(c.Interface.Addresses)==0||c.Interface.PrivateKey==(conf.Key{}){return "",invalid}
 p:=c.Peers[0]
 if p.PublicKey==(conf.Key{})||p.Endpoint.Host==""||p.Endpoint.Port==0||len(p.AllowedIPs)==0{return "",invalid}
 return s,nil
}
