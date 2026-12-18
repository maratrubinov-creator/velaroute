#!/usr/bin/env bash
set -euo pipefail
bt="$ANDROID_HOME/build-tools/36.1.0"
sdk="$ANDROID_HOME/platforms/android-36/android.jar"
export PATH="$bt:$PATH"
mkdir -p build/{classes,dex,lib/$1}
cp libvela.so build/lib/$1/
nm -D libvela.so > build/symbols
grep Java_app_velaroute_mobile_Bridge_prepare build/symbols
grep Java_app_velaroute_mobile_Bridge_connect build/symbols
javac -encoding UTF-8 --release 8 -classpath "$sdk" -d build/classes mobile/java/*.java
d8 --min-api 26 --lib "$sdk" --output build/dex build/classes/app/velaroute/mobile/*.class
aapt2 compile --dir mobile/res -o build/res.zip
aapt2 link -I "$sdk" --manifest mobile/AndroidManifest.xml -o build/raw.apk build/res.zip
cd build
cp dex/classes.dex .
zip -q -r raw.apk classes.dex lib
zipalign -P 16 -f 4 raw.apk aligned.apk
# ARM64 is signed only in the isolated release job after tests.
if [[ "$1" == arm64-v8a ]]; then exit 0; fi
keytool -genkeypair -keystore debug.jks -alias androiddebugkey -keyalg RSA -keysize 3072 -validity 3650 -storepass android -keypass android -dname "CN=VelaRoute Emulator"
sign_test() {
  apksigner sign --ks debug.jks --ks-pass pass:android --out "$2" "$1"
  apksigner verify --verbose "$2"
}
sign_test aligned.apk VelaRoute-Android-x86_64.apk
sed -E 's/android:versionCode="[0-9]+"/android:versionCode="2000000000"/' ../mobile/AndroidManifest.xml > upgrade.xml
aapt2 link -I "$sdk" --manifest upgrade.xml -o next.apk res.zip
zip -q -r next.apk classes.dex lib
zipalign -P 16 -f 4 next.apk next-aligned.apk
sign_test next-aligned.apk upgrade.apk
