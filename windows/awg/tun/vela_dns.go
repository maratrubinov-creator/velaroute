package tun

import (
 "context"
 "encoding/binary"
 "io"
 "net"
 "time"

 "github.com/sagernet/sing/common/buf"
 N "github.com/sagernet/sing/common/network"
)

func (t *tunHandler) dnsTCP(ctx context.Context,c net.Conn)error{
 defer c.Close()
 for{
  c.SetDeadline(time.Now().Add(20*time.Second))
  var size uint16
  if e:=binary.Read(c,binary.BigEndian,&size);e!=nil{return e}
  q:=make([]byte,size)
  if _,e:=io.ReadFull(c,q);e!=nil{return e}
  reply,e:=t.Query(ctx,q);if e!=nil{return e}
  if e=binary.Write(c,binary.BigEndian,uint16(len(reply)));e!=nil{return e}
  if _,e=c.Write(reply);e!=nil{return e}
 }
}
func (t *tunHandler) dnsUDP(ctx context.Context,c N.PacketConn)error{
 defer c.Close()
 buffer:=buf.NewPacket();defer buffer.Release()
 for{
  buffer.Reset()
  dst,e:=c.ReadPacket(buffer);if e!=nil{return e}
  if dst.Port!=53{return io.ErrUnexpectedEOF}
  reply,e:=t.Query(ctx,buffer.Bytes());if e!=nil{continue}
  if e=c.WritePacket(buf.As(reply),dst);e!=nil{return e}
 }
}
