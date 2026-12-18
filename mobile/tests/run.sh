#!/usr/bin/env bash
set -euo pipefail
app=app.velaroute.android
wait_log(){
  for i in {1..70}; do
    if adb logcat -d -s VelaTest:I | grep "$1"; then return; fi
    if adb logcat -d -s AndroidRuntime:E | grep -q "FATAL EXCEPTION"; then break; fi
    sleep 1
  done
  adb logcat -d -s VelaTest:I AndroidRuntime:E Go:E Vpn:E libc:F DEBUG:F | tail -65
  exit 1
}
capture(){
  sleep 1
  adb exec-out screencap -p > "$1.png"
  python3 -c 'from PIL import Image; import sys,base64,io; im=Image.open(sys.argv[1]+".png").convert("RGB"); im.thumbnail((380,820)); b=io.BytesIO(); im.save(b,"JPEG",quality=78); print("SHOT"+sys.argv[1]+"="+base64.b64encode(b.getvalue()).decode())' "$1"
}
tap(){
  adb shell uiautomator dump /sdcard/ui.xml >/dev/null
  adb exec-out cat /sdcard/ui.xml > ui.xml
  read -r x y < <(python3 -c 'import re,sys,xml.etree.ElementTree as ET; el=next(n for n in ET.parse("ui.xml").iter("node") if sys.argv[1] in (n.get("content-desc"),n.get("text"))); x,y,r,b=map(int,re.findall("[0-9]+",el.get("bounds"))); print((x+r)//2,(y+b)//2)' "$1")
  adb shell input tap "$x" "$y"
  sleep 1
}
adb install previous/build/VelaRoute-Android-x86_64.apk
adb logcat -c
adb shell am start -W -n "$app/app.velaroute.mobile.Main"
wait_log SEEDED
adb install -r build/upgrade.apk
adb shell appops set "$app" ACTIVATE_VPN allow
adb shell am start -W -n "$app/app.velaroute.mobile.Main"
wait_log UPGRADED
wait_log PASS
capture home
tap Настройки
capture settings
tap Тема
tap Тёмная
adb shell input keyevent BACK
capture dark
tap 'Добавить профиль'
capture sheet
tap 'Вставить ссылку или конфигурацию'
adb shell dumpsys window windows > windows.txt
grep -i SECURE windows.txt >/dev/null
adb shell input keyevent BACK
