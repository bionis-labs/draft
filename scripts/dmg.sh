#!/bin/sh
set -eu

dist=${1:-dist}
out=${2:-$dist/Draft.dmg}

arm=$(ls -d "$dist"/draft_darwin_arm64*/Draft.app | head -1)
amd=$(ls -d "$dist"/draft_darwin_amd64*/Draft.app | head -1)
stage=$(mktemp -d)

cp -R "$arm" "$stage/Draft.app"
lipo -create "$arm/Contents/MacOS/draft" "$amd/Contents/MacOS/draft" -output "$stage/Draft.app/Contents/MacOS/draft"
codesign --force --sign - --identifier com.bionislabs.draft "$stage/Draft.app"
codesign --verify --strict "$stage/Draft.app"
ln -s /Applications "$stage/Applications"

rm -f "$out"
hdiutil create -quiet -volname Draft -srcfolder "$stage" -format UDZO "$out"
rm -rf "$stage"
