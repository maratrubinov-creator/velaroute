#!/usr/bin/env bash
set -euo pipefail
export PATH="$ANDROID_HOME/build-tools/36.1.0:$PATH"
key=previous/build/debug.jks
if [[ "$1" == seed ]]; then key=build/debug.jks; set -- x86_64; fi
mkdir -p "mobile/nativeLibs/$1" build
cp libvela.so "mobile/nativeLibs/$1/"
nm -D libvela.so > build/symbols
grep Java_app_velaroute_mobile_Bridge_prepare build/symbols
grep Java_app_velaroute_mobile_Bridge_connect build/symbols
# Add per-process counters only to the existing emulator test fixture.
if [[ "$1" == x86_64 && -f mobile/java/Smoke.java ]]; then
  backup=$(mktemp -d)
  cp mobile/java/{Tunnel,RealityService}.java "$backup/"
  trap 'cp "$backup"/*.java mobile/java/; rm -rf "$backup"' EXIT
  sed -i '/protocol=label;replacing=false;/a\                    Smoke.sample("VPN-"+label);' mobile/java/Tunnel.java
  sed -i '/return Reality.start(/i\                Smoke.sample("Xray");' mobile/java/RealityService.java
fi
gradle -p mobile --no-daemon assembleRelease
cp mobile/build/outputs/apk/release/*-unsigned.apk build/aligned.apk
zipalign -c -P 16 4 build/aligned.apk
if [[ "$1" == x86_64 ]]; then
  apksigner sign --ks "$key" --ks-pass pass:android --out build/upgrade.apk build/aligned.apk
  apksigner verify --verbose build/upgrade.apk
fi
