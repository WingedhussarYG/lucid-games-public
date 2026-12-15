# 스커미시 지도 2.5.2-public.27

기존 공개판의 간이 모형을 전용 모형으로 교체하고, 서울의 경복궁·광화문광장과 종로 일대를 다시 배치한다. 게임 규모와 기지 건설을 고려해 도로 폭, 거리, 건물 간격을 조정했다. 새 지형은 새 스커미시에 적용하며 기존 세이브에서는 점유 상태를 유지한다.

여기 있는 Go 파일은 지도 모형, 서울 지형 배치와 검사에만 사용한다. `landmarks.patch`는 기존 지도와 모형을 연결한다. `map-hooks.patch`는 공개판에서 지도 전용 확대·축소, 지면과 시가지 표시 순서, 식생·자원 선택을 연결한다. `bindings.json`에 각 변경 전후의 SHA-256을 기록했다. 기존 공개판 파일은 빌드할 때 임시 폴더로 복사하므로 작업 트리를 덮어쓰지 않는다.

루트에서 `python3 tools/pack-game.py colliding-worlds ../out`을 실행하면 지도를 자동으로 포함한다. Git, Python 3.11 이상, Go 1.25.5와 게임의 네이티브 빌드 의존성이 필요하다. 데스크톱에서 직접 컴파일하고 검사할 때는 다음과 같이 별도 빌드 폴더를 준비한다.

```sh
python3 games/colliding-worlds/packaging/skirmish.py ../worlds-maps
cd ../worlds-maps
go test -mod=vendor -buildvcs=false -count=1 -run 'TestSkirmish|TestMapCatalog|TestMapGeneration' .
go build -trimpath -mod=vendor -buildvcs=false .
```

지도의 동서 방향은 게임의 X축, 남북 방향은 Y축을 따른다. 궁궐 남쪽 중앙에서 남쪽으로 광장과 세종대로 사거리가 이어지고, 사거리 동쪽에는 종로와 청계천이 놓인다.
