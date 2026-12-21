# 자연물 모델과 빌드

왕국의 세계와 충돌하는 세계는 나무·바위·광맥·동물·물고기·지표 식물의 생성 코드를 공유한다. 지도 선택, 배치, 채집량, 충돌, 저장은 각 게임의 기존 규칙을 사용한다.

## 소스에서 빌드

두 게임에 쓰는 기준 모델은 `games/colliding-worlds/_skirmish`의 수목, 광물, 동물과 지면 장식 파일에 있다. 왕국의 세계는 역사 지형에 해당하는 부분만 추출한다. 지도·수변·고도·기후별 모델과 렌더러 연결을 `games/world-of-realms/realm_*.go`, `render.go`, `ui.go`, `hud.go`에 저장해 두었다. 두 게임 모두 기존 실행 파일이나 외부 미술 자료 없이 빌드할 수 있다.

Go 1.25.5와 Python 3.11 이상, Git, Ebitengine 개발 라이브러리를 설치한다. 저장소 루트에서 실행한다. 화면 없는 Linux에서는 테스트와 모듈 빌드 명령 앞에 `xvfb-run -a`를 붙인다.

```sh
python3 tools/nature/realms/apply.py games/world-of-realms --check
(cd games/world-of-realms && go test -vet=off -mod=vendor -buildvcs=false -run '^TestRealmNature' .)
python3 tools/pack-game.py world-of-realms ../out
python3 tools/pack-game.py colliding-worlds ../out
```

공통 모델 수정 후에는 첫 명령에서 `--check`를 빼고 다시 생성한다. 변경된 Go 파일과 생성기를 함께 커밋한다. 통합 소스에서 왕국의 세계 모듈을 만들 때 이 검사를 자동 실행한다. 생성기 입력과 모델, 지형별 그리기 경로와 자원 선택창 중 한 곳이라도 일치하지 않으면 패키징이 중단된다.

충돌하는 세계의 스커미시와 식민지 모델은 `packaging/skirmish.py`로 조립한다. 별도 폴더와 파일별 검증값으로 원본을 확인한다. 새 지형을 추가할 때는 기존 모형의 크기와 배치·점유를 유지하고, 같은 시드에서 지도와 채집량을 비교한 다음 실제 웹 모듈과 카탈로그의 해시를 갱신한다. 다른 판본에 반영할 때는 전장과 식민지의 선택 경로가 서로 다르므로 양쪽을 검증한다.
