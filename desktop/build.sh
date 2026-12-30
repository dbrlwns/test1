#!/bin/sh
# exGo.app을 만든다. 실행: ./desktop/build.sh
set -e
cd "$(dirname "$0")/.."
app=desktop/build/exGo.app
rm -rf "$app"
mkdir -p "$app/Contents/MacOS"
export MACOSX_DEPLOYMENT_TARGET=13.0
export CGO_CFLAGS="-O2 -mmacosx-version-min=13.0" CGO_LDFLAGS="-mmacosx-version-min=13.0"
go build -tags production -trimpath -ldflags "-s -w" -o "$app/Contents/MacOS/exGo" ./desktop
cp desktop/Info.plist "$app/Contents/Info.plist"
codesign --force --sign - "$app" # 배포용 서명이 아니다. 이 맥에서 알림을 쓰는 데 필요하다
echo "만들었어요: $app"
