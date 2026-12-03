#!/bin/sh
# 작업 검증 한 번에: 서식 → vet → 빌드 → 글꼴 검사 → (선택) 전체 테스트
#   sh tools/check.sh        빠른 검사(약 1분)
#   sh tools/check.sh full   전체 테스트까지(환경에 따라 10분 이상)
set -e
cd "$(dirname "$0")/.."
export GOFLAGS="${GOFLAGS:-} -mod=vendor -buildvcs=false"
bad=$(gofmt -l .  | grep -v '^vendor/' || true)
if [ -n "$bad" ]; then echo "gofmt 필요: $bad"; exit 1; fi
go vet .
go build -o /tmp/realms-check .
python3 tools/font_check.py
if [ "$1" = "full" ]; then
	go test -v -count=1 -timeout=30m ./...
fi
echo "검사 통과"
