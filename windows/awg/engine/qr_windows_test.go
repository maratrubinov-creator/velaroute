package main

import (
 "bytes"
 "image"
 "image/jpeg"
 "image/png"
 "testing"
 "github.com/makiuchi-d/gozxing"
 "github.com/makiuchi-d/gozxing/qrcode"
)

func TestQRFile(t *testing.T){
 const link="vless://12345678-1234-1234-1234-123456789abc@example.com:443?security=tls&type=xhttp&sni=example.com&path=%2Ftest#Sample"
 matrix,e:=qrcode.NewQRCodeWriter().EncodeWithoutHint(link,gozxing.BarcodeFormat_QR_CODE,384,384)
 if e!=nil{t.Fatal(e)}
 img:=image.NewGray(image.Rect(0,0,384,384))
 for y:=0;y<384;y++{for x:=0;x<384;x++{if !matrix.Get(x,y){img.Pix[y*img.Stride+x]=255}}}
 for _,format:=range []string{"png","jpeg"}{
  var buf bytes.Buffer
  if format=="png"{e=png.Encode(&buf,img)}else{e=jpeg.Encode(&buf,img,nil)}
  if e!=nil{t.Fatal(e)}
  raw,err:=fileText(buf.String());if err!=nil||raw!=link{t.Fatal(format,err)}
  if _,err=parseRealityLink(raw);err!=nil{t.Fatal(err)}
 }
 if _,err:=fileText("\x89PNG\r\n\x1a\ninvalid");err==nil{t.Fatal("broken PNG")}
 if raw,err:=fileText("\ufeff"+link+"\r\n");err!=nil||raw!=link{t.Fatal("text")}
}
