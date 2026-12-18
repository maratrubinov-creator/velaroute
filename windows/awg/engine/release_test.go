package main
import "testing"

func TestReleaseCompatibility(t *testing.T) {
 if installer!="VelaRoute-AWG-Setup-x64.exe" {t.Fatal("installer name incompatible with previous versions")}
 tag:=current
 if tag!="v0.7.0-awg.1" || newer(tag) {t.Fatal("unexpected release version")}
 defer func(){current=tag}()
 for _,current=range []string{"v0.6.1-awg.1","v0.6.2-awg.1","v0.6.3-awg.1"} {
  if !newer(tag){t.Fatal("update not detected")}
 }
}
