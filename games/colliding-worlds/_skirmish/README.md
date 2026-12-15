# 스커미시 지도 2.5.2-public.28

서울을 제외한 맵의 지형과 배치는 2.5.2-public.26을 기준으로 유지한다. 안개둑 산성에는 일반 물 호수, 중앙 섬과 산성, 북쪽 바위 봉우리가 있다. 공개판의 기존 건물과 지형 모형에 창호, 석재, 기와, 목재와 설비를 더한다. 지도 이름, 위치, 지면 색, 발자국과 시작 지점의 회귀를 검사한다.

서울은 경복궁과 광장, 청계천과 주요 도로, 본진과 확장 부지를 먼저 확보한다. 나머지 땅에는 필지 크기와 위치에 따라 저층 상가, 한옥, 업무동, 주거 단지를 배치한다. 새 지형은 새 스커미시에 적용한다. 기존 세이브는 게임 중의 점유와 건설 정보를 유지한다.

가축과 야생동물은 종별 체형과 갈기, 비늘, 날개 등으로 구분한다. 세 가지 자세와 전체 행성에서 실제로 사용하는 모형을 검사한다.

여기 있는 Go 파일은 지도와 생물 모형, 서울 지형 배치와 검사에만 사용한다. `landmarks.patch`는 기존 지도와 모형을 연결한다. `map-hooks.patch`는 공개판에서 지도 전용 확대·축소, 지면과 시가지 표시 순서, 식생·자원 선택을 연결한다. `bindings.json`에 각 변경 전후의 SHA-256을 기록했다. 기존 공개판 파일은 빌드할 때 임시 폴더로 복사하므로 작업 트리를 덮어쓰지 않는다.

루트에서 `python3 tools/pack-game.py colliding-worlds ../out`을 실행하면 지도를 자동으로 포함한다. Git, Python 3.11 이상, Go 1.25.5와 게임의 네이티브 빌드 의존성이 필요하다. 데스크톱에서 직접 컴파일하고 검사할 때는 다음과 같이 별도 빌드 폴더를 준비한다.

```sh
python3 games/colliding-worlds/packaging/skirmish.py ../worlds-maps
cd ../worlds-maps
go test -mod=vendor -buildvcs=false -count=1 -run 'TestSkirmish|TestMapCatalog|TestMapGeneration' .
go build -trimpath -mod=vendor -buildvcs=false .
```

지도의 동서 방향은 게임의 X축, 남북 방향은 Y축을 따른다. 궁궐 남쪽 중앙에서 남쪽으로 광장과 세종대로 사거리가 이어지고, 사거리 동쪽에는 종로와 청계천이 놓인다.
