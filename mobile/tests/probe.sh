#!/usr/bin/env bash
set -euo pipefail
export PATH="$ANDROID_HOME/build-tools/36.1.0:$PATH"
sdk="$ANDROID_HOME/platforms/android-36/android.jar"
mkdir -p probe/{classes,dex}
cat >probe/AndroidManifest.xml <<'XML'
<manifest xmlns:android="http://schemas.android.com/apk/res/android" package="app.velaroute.probe">
 <uses-sdk android:minSdkVersion="26" android:targetSdkVersion="35"/>
 <uses-permission android:name="android.permission.INTERNET"/>
 <application android:allowBackup="false">
  <activity android:name=".Probe" android:exported="true"/>
 </application>
</manifest>
XML
javac --release 8 -classpath "$sdk" -d probe/classes mobile/tests/Probe.java
cd probe
d8 --min-api 26 --lib "$sdk" --output dex classes/app/velaroute/probe/*.class
aapt2 link -I "$sdk" --manifest AndroidManifest.xml -o raw.apk
zip -qj raw.apk dex/classes.dex
zipalign -f 4 raw.apk aligned.apk
apksigner sign --ks ../previous/build/debug.jks --ks-pass pass:android --out probe.apk aligned.apk
