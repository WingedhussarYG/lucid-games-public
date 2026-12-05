#!/bin/sh
# 무설치 배포 묶음 만들기: Windows·macOS 유니버설·Linux zip
set -eu
cd "$(dirname "$0")/.."
OUT=dist
rm -rf "$OUT" && mkdir -p "$OUT"
VER=${VER:-6.0.2-public.11}
export CGO_ENABLED=0
# 소스 ZIP을 다른 저장소 안에 풀어도 상위 저장소의 VCS 정보에 의존하지 않는다.
export GOFLAGS="${GOFLAGS:-} -mod=vendor -buildvcs=false"
LIPO=$(command -v lipo || command -v llvm-lipo || command -v llvm-lipo-18 || true)

common() {
    cp packaging/README.txt assets/FONT-LICENSE-OFL.txt "$1/"
    if [ -f packaging/VALIDATION.txt ]; then cp packaging/VALIDATION.txt "$1/"; fi
    if [ -f docs/$VER-CHANGELOG.md ]; then cp docs/$VER-CHANGELOG.md "$1/CHANGELOG.md"; fi
    python3 packaging/collect_licenses.py "$1/licenses"
}
trap 'rm -f rsrc_windows_amd64.syso' EXIT HUP INT TERM

# 아이콘: 게임이 직접 그린 PNG로 .ico/.icns를 만든다
go build -o $OUT/hostrealms . && $OUT/hostrealms -icons $OUT/icons && rm -f $OUT/hostrealms
python3 packaging/make_icons.py $OUT/icons $OUT/icons
RSRC=$(command -v rsrc || echo "$(go env GOPATH)/bin/rsrc")

# Windows
d=$OUT/realms-windows-x64; mkdir -p $d
if [ -x "$RSRC" ]; then "$RSRC" -ico $OUT/icons/icon.ico -arch amd64 -o rsrc_windows_amd64.syso; else echo "rsrc 없음: exe 아이콘 생략"; fi
GOOS=windows GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags "-s -w -H=windowsgui" -o $d/realms.exe .
rm -f rsrc_windows_amd64.syso
common $d; (cd $OUT && zip -qr realms-windows-x64.zip realms-windows-x64)

# macOS: 애플 실리콘(arm64)과 인텔(amd64)을 합친 유니버설 앱 하나
d=$OUT/realms-macos-universal; app=$d/Realms.app/Contents
mkdir -p $app/MacOS $app/Resources
GOOS=darwin GOARCH=arm64 CGO_ENABLED=0 go build -trimpath -ldflags "-s -w" -o $OUT/realms-arm64 .
GOOS=darwin GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags "-s -w" -o $OUT/realms-amd64 .
if [ -n "$LIPO" ]; then
    "$LIPO" -create -output "$app/MacOS/realms" "$OUT/realms-arm64" "$OUT/realms-amd64"
else
    python3 packaging/make_universal.py "$app/MacOS/realms" "$OUT/realms-arm64" "$OUT/realms-amd64"
fi
rm -f $OUT/realms-arm64 $OUT/realms-amd64
cat > $app/Info.plist <<PL
<?xml version="1.0" encoding="UTF-8"?>
<!DOCTYPE plist PUBLIC "-//Apple//DTD PLIST 1.0//EN" "http://www.apple.com/DTDs/PropertyList-1.0.dtd">
<plist version="1.0"><dict>
<key>CFBundleName</key><string>World of Realms</string>
<key>CFBundleDisplayName</key><string>왕국의 세계</string>
<key>CFBundleExecutable</key><string>realms</string>
<key>CFBundleIdentifier</key><string>local.realms.game</string>
<key>CFBundlePackageType</key><string>APPL</string>
<key>CFBundleIconFile</key><string>icon</string>
<key>CFBundleShortVersionString</key><string>$VER</string>
<key>CFBundleVersion</key><string>$VER</string>
<key>LSApplicationCategoryType</key><string>public.app-category.strategy-games</string>
<key>NSHighResolutionCapable</key><true/>
<key>LSMinimumSystemVersion</key><string>12.0</string>
</dict></plist>
PL
cp $OUT/icons/icon.icns $app/Resources/icon.icns
common $d; (cd $OUT && zip -qry realms-macos-universal.zip realms-macos-universal)

# Linux
d=$OUT/realms-linux-x64; mkdir -p $d
GOOS=linux GOARCH=amd64 CGO_ENABLED=0 go build -trimpath -ldflags "-s -w" -o $d/realms .
cp $OUT/icons/icon-256.png $d/realms.png
cp packaging/Start-Realms.sh "$d/Start-Realms.sh"
chmod +x "$d/Start-Realms.sh" "$d/realms" "$OUT/realms-macos-universal/Realms.app/Contents/MacOS/realms"
common "$d"
(cd "$OUT" && zip -qry realms-linux-x64.zip realms-linux-x64)
tar -C "$OUT" -czf "$OUT/realms-linux-x64.tar.gz" realms-linux-x64
rm -rf $OUT/icons
python3 packaging/verify_archives.py "$OUT"
ls -la $OUT
