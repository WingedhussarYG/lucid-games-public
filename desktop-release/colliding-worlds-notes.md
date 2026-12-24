**충돌하는 세계 2.5.2-public.41 · 유닛 방향 전환과 지도 표시 지연 수정 · Units turn at once and maps appear complete**

- 웹판에서 유닛이 방향을 바꾼 뒤에도 이전 방향의 그림으로 미끄러지던 문제를 고쳤습니다. 명령을 내리면 바로 새 방향으로 돌아서 움직입니다.
- 전장에 들어가면 나무, 자원, 건물이 첫 화면부터 모두 보입니다.
- 그림의 크기와 세밀도는 그대로이고, 메모리 사용량은 이전 버전보다 늘지 않습니다.
- 대사 묶음을 내려받는 중에 내린 명령에도 받은 뒤 대답합니다. 내려받기가 끊기면 다시 시도합니다.

진행 중인 세이브는 그대로 이어집니다.

In the browser edition units now face the way they walk as soon as they turn, instead of sliding with the previous picture, and trees, resources and buildings are there from the first view of a map. Picture size and detail are unchanged and memory use does not grow. An order given while the voices are still downloading is answered once they arrive, and an interrupted download is tried again. Existing saves continue unchanged.
