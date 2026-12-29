#!/usr/bin/env bash
set -euo pipefail
app=app.velaroute.android
wait_log(){
  for ((i=0;i<${2:-70};i++)); do
    if adb logcat -d -s VelaTest:I | grep "$1"; then return; fi
    if adb logcat -d -s AndroidRuntime:E | grep -q "FATAL EXCEPTION"; then break; fi
    sleep 1
  done
  adb logcat -d -s VelaTest:I AndroidRuntime:E Go:E Vpn:E libc:F DEBUG:F | grep -E 'VelaTest|FATAL|Fatal|AndroidRuntime|panic:|fatal error:|SIG[A-Z]+|Caused by' | tail -100
  exit 1
}
capture(){
  sleep 1
  adb exec-out screencap -p > "$1.png"
  python3 -c 'from PIL import Image; import sys,base64,io; im=Image.open(sys.argv[1]+".png").convert("RGB"); im.thumbnail((380,820)); b=io.BytesIO(); im.save(b,"JPEG",quality=78); print("SHOT"+sys.argv[1]+"="+base64.b64encode(b.getvalue()).decode())' "$1"
}
tap(){
  echo "Looking for $1"
  for attempt in 1 2 3; do
    adb shell uiautomator dump /sdcard/ui.xml >/dev/null
    adb exec-out cat /sdcard/ui.xml > ui.xml
    if read -r x y < <(python3 - "$@" <<'PY'
import re,sys,xml.etree.ElementTree as ET
nodes=list(ET.parse("ui.xml").iter("node"))
for label in sys.argv[1:]:
    for n in nodes:
        if any(label in (n.get(k) or "") for k in ("resource-id","content-desc","text")):
            x,y,r,b=map(int,re.findall("[0-9]+",n.get("bounds")))
            if x<r and y<b:
                print((x+r)//2,(y+b)//2)
                sys.exit(0)
PY
    ); then
      adb shell input tap "$x" "$y"
      sleep 1
      return
    fi
    if [[ "$1" == Тема ]]; then
      read -r width height < <(adb shell wm size | tr -d '\r' | tail -1 | awk -F'[: x]+' '{print $(NF-1),$NF}')
      adb shell input swipe "$((width/2))" "$((height*3/4))" "$((width/2))" "$((height/3))" 400
    fi
    sleep 1
  done
  head -c 12000 ui.xml
  exit 1
}
adb install probe/probe.apk
adb install previous/build/VelaRoute-Android-x86_64.apk
adb logcat -c
adb shell am start -W -n "$app/app.velaroute.mobile.Main"
wait_log SEEDED
adb install -r build/upgrade.apk
adb shell appops set "$app" ACTIVATE_VPN allow
adb shell am start -W -n "$app/app.velaroute.mobile.Main"
wait_log UPGRADED
wait_log PASS 330
wait_log "QR padded frame OK"
wait_log "VPN DNS IPv4 and IPv6 OK"
wait_log "Resource role=HY2-long"
wait_log "Binding cancel ms="
wait_log "Resource role=VPN-"
wait_log "Resource role=Xray"
wait_log "Resource role=UI-"
adb logcat -d -s VelaTest:I | grep -E "DoH through|UDP echo|parallel TCP|Sustained stream=|Resource role=|Timing cycle="
capture home
tap Настройки
capture settings
tap Тема
tap Тёмная
adb shell input keyevent BACK
capture dark
tap add_profile 'Добавить профиль'
capture sheet
tap paste_profile 'Вставить из буфера обмена'
# Direct paste must succeed without tapping Save. Smoke then opens the protected file editor.
wait_log "Clipboard import OK" 15
sleep 1
adb shell dumpsys window windows > windows.txt
grep -i -w SECURE windows.txt || { grep -E "Window #|mAttrs|fl=" windows.txt | head -80; exit 1; }
tap Сохранить
wait_log "File import OK" 15
adb shell pm grant "$app" android.permission.CAMERA
tap add_profile 'Добавить профиль'
tap scan_profile 'Сканировать QR'
sleep 2
tap Отмена ОТМЕНА
adb shell dumpsys activity activities | grep -E 'mResumedActivity|topResumedActivity' | grep -F 'app.velaroute.mobile.Main'
echo 'Camera screen and cancellation OK'

# Force-stop only the disposable emulator fixture, with no reset of its data.
for id in 1 2 3; do
  adb shell am force-stop "$app"
  adb logcat -c
  adb shell am start -W -n "$app/app.velaroute.mobile.Main" --ei cold "$id"
  wait_log "Cold done $id"
  wait_log "Resource role=VPN-"
  adb logcat -d -s VelaTest:I | grep "Resource role="
done

# The emulator reaches the runner loopback through 10.0.2.2.
adb shell am force-stop "$app"
adb logcat -c
python3 -u - > guard-counts.txt <<'PY' &
import select, socket
with socket.socket() as tcp, socket.socket(type=socket.SOCK_DGRAM) as udp:
    tcp.bind(('127.0.0.1',38083))
    tcp.listen()
    udp.bind(('127.0.0.1',38083))
    while True:
        for sock in select.select([tcp,udp],[],[])[0]:
            if sock is tcp:
                conn,_=tcp.accept()
                with conn:
                    print('TCP')
                    conn.sendall(b'*')
            else:
                data,peer=udp.recvfrom(8)
                print('UDP')
                udp.sendto(data,peer)
PY
guard_pid=$!
trap 'kill "$guard_pid" 2>/dev/null || true' EXIT
adb shell am start -W -n "$app/app.velaroute.mobile.Main" --ez guardFailure true
wait_log "Guard recovery OK"
wait_log "Guard blocked TCP and UDP"
test "$(grep -c '^TCP$' guard-counts.txt)" -eq 2
test "$(grep -c '^UDP$' guard-counts.txt)" -eq 2
echo 'Guard host confirmed only the two control exchanges'

# Change only the disposable emulator's radios, with a second profile available.
adb shell am force-stop "$app"
adb logcat -c
adb shell settings put global mobile_data_always_on 1
adb emu gsm voice home
adb emu gsm data home
adb shell svc data enable
adb shell cmd wifi set-wifi-enabled enabled
adb shell am start -W -n "$app/app.velaroute.mobile.Main" --ez handover true
wait_log "Handover confirmed 1 Wi-Fi"
adb shell cmd wifi set-wifi-enabled disabled
sleep 4
adb shell cmd wifi status | head -1
adb shell dumpsys connectivity | grep -E 'Active default network|NetworkAgentInfo.*(CELLULAR|WIFI|VPN)' | cut -c1-120 || true
wait_log "Handover confirmed 2 Мобильная сеть"
adb shell cmd wifi set-wifi-enabled enabled
wait_log "Handover confirmed 3 Wi-Fi"
wait_log "Handover stopped"
adb shell cmd wifi set-wifi-enabled disabled
wait_log "Handover stop stable"
adb shell cmd wifi set-wifi-enabled enabled
