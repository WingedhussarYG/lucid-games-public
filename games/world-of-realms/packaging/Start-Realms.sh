#!/bin/sh
# 압축을 푼 폴더에서 게임을 실행한다. 인수는 개발용 진단에도 그대로 전달한다.
set -eu
cd "$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)"
if [ -z "${DISPLAY:-}" ]; then
    echo "그래픽 데스크톱에서 실행하세요. X11 또는 XWayland가 필요합니다." >&2
    exit 1
fi
exec ./realms "$@"
