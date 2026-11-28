#!/bin/sh
set -eu

binary=$1
app=$(cd "$(dirname "$binary")/../.." && pwd)

mkdir -p "$app/Contents/Resources"
cp bin/Info.plist "$app/Contents/Info.plist"
cp build/darwin/icons.icns build/darwin/Assets.car "$app/Contents/Resources/"
codesign --force --sign - --identifier com.bionislabs.draft "$app"
codesign --verify --strict "$app"
