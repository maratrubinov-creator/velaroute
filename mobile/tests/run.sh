#!/usr/bin/env bash
set -euo pipefail
app=app.velaroute.mobile
adb install build/VelaRoute-Android-x86_64.apk
adb shell appops set "$app" ACTIVATE_VPN allow
adb logcat -c
adb shell am start -W -n "$app/.Main"
for i in {1..30}; do
  if adb logcat -d -s VelaTest:I | grep PASS; then exit 0; fi
  if adb logcat -d -s AndroidRuntime:E | grep -q "FATAL EXCEPTION"; then break; fi
  sleep 2
done
adb logcat -d -s VelaTest:I AndroidRuntime:E Go:E Vpn:E libc:F DEBUG:F | tail -65
exit 1
