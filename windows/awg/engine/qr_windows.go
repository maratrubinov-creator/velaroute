package main

import (
 "image"
 _ "image/jpeg"
 _ "image/png"
 "strings"
 "github.com/makiuchi-d/gozxing"
 "github.com/makiuchi-d/gozxing/qrcode"
)

// Bound decoded pixels before allocating the raster. Never fetch a URL here.
func fileText(raw string)(string,error){
 if len(raw)>limit{return "",invalid}
 if strings.HasPrefix(raw,"\x89PNG\r\n\x1a\n")||strings.HasPrefix(raw,"\xff\xd8"){
  cfg,_,e:=image.DecodeConfig(strings.NewReader(raw))
  if e!=nil||cfg.Width<1||cfg.Height<1||cfg.Width>4096||cfg.Height>4096||cfg.Width*cfg.Height>4194304{return "",invalid}
  img,_,e:=image.Decode(strings.NewReader(raw));if e!=nil{return "",invalid}
  bitmap,e:=gozxing.NewBinaryBitmapFromImage(img);if e!=nil{return "",invalid}
  result,e:=qrcode.NewQRCodeReader().DecodeWithoutHints(bitmap);if e!=nil{return "",invalid}
  raw=result.GetText()
 }
 return strings.TrimSpace(strings.TrimPrefix(strings.TrimSpace(raw),"\ufeff")),nil
}
