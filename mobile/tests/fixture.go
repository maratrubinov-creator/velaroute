// Emulator only. Loopback QUIC server and TCP echo target.
package main

import (
 "crypto/tls"
 "crypto/x509"
 "io"
 "net"
 "net/http/httptest"
 "github.com/apernet/hysteria/core/v2/client"
 "github.com/apernet/hysteria/core/v2/server"
)

type testAuth struct{}
func(testAuth) Authenticate(_ net.Addr,p string,_ uint64)(bool,string){return p=="test","ci"}

func localServer(cfg *client.Config){
 fixture:=httptest.NewTLSServer(nil)
 udp,e:=net.ListenPacket("udp4","127.0.0.1:0");if e!=nil{panic(e)}
 srv,e:=server.NewServer(&server.Config{Conn:udp,Authenticator:testAuth{},TLSConfig:server.TLSConfig{Certificates:[]tls.Certificate{fixture.TLS.Certificates[0]}}})
 if e!=nil{panic(e)}
 go srv.Serve()
 cfg.ServerAddr=udp.LocalAddr()
 cfg.TLSConfig.ServerName="example.com"
 cfg.TLSConfig.RootCAs=x509.NewCertPool()
 cfg.TLSConfig.RootCAs.AddCert(fixture.Certificate())
 ln,e:=net.Listen("tcp4","127.0.0.1:38081");if e!=nil{panic(e)}
 go func(){
  for {
   c,e:=ln.Accept();if e!=nil{return}
   go func(){defer c.Close();io.Copy(c,c)}()
  }
 }()
}
