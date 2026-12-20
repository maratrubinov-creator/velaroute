package main
import "testing"
func TestProfileDirectoryPolicy(t *testing.T){
 for s,want:=range map[string]bool{
  "D:P(A;OICI;FA;;;BA)(A;OICI;FA;;;SY)":true,
  "D:PAI(A;OICI;FA;;;SY)(A;OICI;FA;;;BA)":true,
  "D:P(A;OICI;FA;;;BA)(A;OICI;FA;;;SY)(A;OICI;FR;;;BU)":false,
  "D:(A;OICI;FA;;;BA)(A;OICI;FA;;;SY)":false,
  "":false,
 }{if restricted(s)!=want{t.Fatal(s)}}
}
