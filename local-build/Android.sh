#!/usr/bin/env bash
set -euo pipefail
export LANG=C.UTF-8
base="$HOME/.local/share/velaroute"
mkdir -p "$base"
export ANDROID_HOME="$base/sdk"
export ANDROID_NDK_HOME="$ANDROID_HOME/ndk/28.2.13676358"
export JAVA_HOME=/usr/lib/jvm/java-17-openjdk-amd64
export PATH="$base/go/bin:$base/gradle-8.13/bin:$JAVA_HOME/bin:$ANDROID_HOME/cmdline-tools/latest/bin:$ANDROID_HOME/build-tools/36.1.0:$PATH"
fetch(){
 local url=$1 file=$2 hash=$3 algo=$4
 if [[ ! -f $file ]]; then curl -fL --retry 3 "$url" -o "$file.part"; mv "$file.part" "$file"; fi
 printf '%s  %s\n' "$hash" "$file" | "$algo" -c -
}
if [[ $1 == setup ]]; then
 cd "$base"
 sudo apt-get update
 sudo apt-get install -y openjdk-17-jdk-headless curl git python3 unzip zip build-essential
 fetch https://go.dev/dl/go1.27.5.linux-amd64.tar.gz go.tgz 174b28eaedab04ef98bf14ee72d24122d14f66fcde618c76028b61d9f88fff91 sha256sum
 tar xzf go.tgz
 fetch https://services.gradle.org/distributions/gradle-8.13-bin.zip gradle.zip 20f1b1176237254a6fc204d8434196fa11a4cfb387567519c61556e8710aed78 sha256sum
 unzip -oq gradle.zip
 fetch https://dl.google.com/android/repository/commandlinetools-linux-17093898_latest.zip cli.zip 004febf4fc1c08a429c3a8bb9811ce5b48c69652 sha1sum
 mkdir -p "$ANDROID_HOME/cmdline-tools/latest"
 unzip -oq cli.zip
 cp -a cmdline-tools/. "$ANDROID_HOME/cmdline-tools/latest/"
 sdkmanager --sdk_root="$ANDROID_HOME" 'platforms;android-36' 'build-tools;36.1.0' 'ndk;28.2.13676358'
 test -x "$ANDROID_NDK_HOME/toolchains/llvm/prebuilt/linux-x86_64/bin/aarch64-linux-android26-clang"
 go version
 gradle --version
 exit
fi
[[ $1 == build ]]
dest=$(realpath "$2")
work=$(mktemp -d "$base/work.XXXXXXXX")
echo "Build directory: $work"
tar -cf - mobile windows/awg | tar -xf - -C "$work"
cd "$work"
test "$(go env GOVERSION)" = "go$(tr -d '\r\n' <windows/awg/.go-version)"
git init -q hy
git -C hy fetch -q --depth=1 https://github.com/HyNetworks/hysteria.git 9e099131c474a699d2c310bab676d0d717c497f0
git -C hy checkout -q --detach FETCH_HEAD
python3 mobile/stage.py
(
 cd hy/app
 export GOWORK=off
 go mod edit -go=1.27.5 -require=github.com/amnezia-vpn/amneziawg-go/v3@v3.1.20261116
 go test -tags with_gvisor -mod=mod -v ./mobile
 export GOOS=android GOARCH=arm64 CGO_ENABLED=1
 export CC="$ANDROID_NDK_HOME/toolchains/llvm/prebuilt/linux-x86_64/bin/aarch64-linux-android26-clang"
 go build -tags with_gvisor -mod=mod -trimpath -buildmode=c-shared -ldflags="-s -w -extldflags=-Wl,-z,max-page-size=16384" -o ../../libvela.so ./mobile
)
bash mobile/build.sh arm64-v8a
cp build/aligned.apk "$dest/aligned.apk"
