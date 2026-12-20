package main

import (
 "os"
 "strings"
 "golang.org/x/sys/windows"
)

// Don't change a pre-existing directory on behalf of an elevated caller.
func checkACL(dir string)error{
 info,e:=os.Lstat(dir)
 if e!=nil||!info.IsDir()||info.Mode()&os.ModeSymlink!=0{return invalid}
 p,e:=windows.UTF16PtrFromString(dir);if e!=nil{return e}
 attrs,e:=windows.GetFileAttributes(p);if e!=nil||attrs&windows.FILE_ATTRIBUTE_REPARSE_POINT!=0{return invalid}
 sd,e:=windows.GetNamedSecurityInfo(dir,windows.SE_FILE_OBJECT,windows.DACL_SECURITY_INFORMATION)
 if e!=nil{return e}
 if !restricted(sd.String()){return invalid}
 return nil
}
func restricted(s string)bool{
 prefix,aces,ok:=strings.Cut(s,"(")
 if !ok||prefix!="D:P"&&prefix!="D:PAI"{return false}
 const admin="A;OICI;FA;;;BA)"
 const system="A;OICI;FA;;;SY)"
 return aces==admin+"("+system||aces==system+"("+admin
}
