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
javac -encoding UTF-8 -source 8 -target 8 -bootclasspath "$sdk" -d build/classes mobile/java/*.java
d8 --min-api 26 --lib "$sdk" --output build/dex build/classes/app/velaroute/mobile/*.class
aapt2 compile --dir mobile/res -o build/res.zip
aapt2 link -I "$sdk" --manifest mobile/AndroidManifest.xml -o build/raw.apk build/res.zip
cd build
cp dex/classes.dex .
zip -q -r raw.apk classes.dex lib
zipalign -P 16 -f 4 raw.apk aligned.apk
keytool -genkeypair -keystore debug.jks -alias androiddebugkey -keyalg RSA -keysize 3072 -validity 3650 -storepass android -keypass android -dname "CN=VelaRoute Test"
apksigner sign --ks debug.jks --ks-pass pass:android --out VelaRoute-Android-$1.apk aligned.apk
apksigner verify --verbose VelaRoute-Android-$1.apk
sha256sum VelaRoute-Android-$1.apk > SHA256SUMS
