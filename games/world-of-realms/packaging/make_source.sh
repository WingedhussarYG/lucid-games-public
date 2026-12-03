#!/bin/sh
# 인수인계용 소스 묶음: 소스·리소스·도구·번역 자료·문서 + vendor(인터넷 없이 빌드)
#   sh packaging/make_source.sh   → dist/realms-<VER>-source.zip  (VER는 packaging/build.sh 값)
# 빌드 결과물(dist·실행 파일)·스크린샷(out)·개인 설정(realms-config.json)·저장 게임(saves)은 넣지 않는다.
# 6.0.0부터 용량을 줄인다: 빌드·테스트·번역·글꼴 재생성에 쓰이지 않는 지난 회차 자료
# (docs/images, docs/validation의 검증 그림·로그, handoff의 옛 웹 포털 묶음. 최신 웹 포털 묶음은 남김)는 뺀다.
# 예전처럼 전부 넣으려면 SLIM=0 sh packaging/make_source.sh
set -e
cd "$(dirname "$0")/.."
ROOT=$(pwd)
VER=$(sed -n 's/^VER=${VER:-\(.*\)}$/\1/p' packaging/build.sh)
NAME=realms-$VER-source
TMP=$(mktemp -d)
mkdir "$TMP/$NAME"
tar --exclude=./.git --exclude=./dist --exclude=./out --exclude=./saves --exclude=./realms --exclude=./realms.exe \
	--exclude=./realms-config.json --exclude='./tools/src/.NotoSans*' --exclude='__pycache__' --exclude='*.pyc' -cf - . | tar -xf - -C "$TMP/$NAME"
if [ "${SLIM:-1}" != 0 ]; then
	rm -rf "$TMP/$NAME/docs/images"
	rm -rf "$TMP/$NAME/docs/validation" # 검증 그림은 대화로 전달한다(글 기록은 docs/<버전>-validation.md)
	# 웹 포털 소스는 가장 최근 것 하나만 남긴다
	LATEST=$(ls "$TMP/$NAME"/handoff/web-portal-*-source.zip 2>/dev/null | sort -V | tail -1)
	for z in "$TMP/$NAME"/handoff/web-portal-*-source.zip; do
		[ "$z" = "$LATEST" ] || rm -f "$z"
	done
fi
# vendor가 없으면(모듈 캐시에서) 만든다
if [ ! -d "$TMP/$NAME/vendor" ]; then
	(cd "$TMP/$NAME" && go mod vendor)
fi
mkdir -p dist
rm -f "dist/$NAME.zip"
(cd "$TMP" && zip -qrX "$ROOT/dist/$NAME.zip" "$NAME")
rm -rf "$TMP"
echo "dist/$NAME.zip"
