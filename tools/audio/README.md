# 전략게임 5종 음악과 대사 제작 소스

게임에 들어 있는 MP3와 음성 묶음을 만든 악보, 대본, 스크립트입니다. 게임을 빌드하는 데는 필요하지 않습니다.

| 폴더 | 내용 |
| --- | --- |
| `work/band.py`, `work/songs.py`, `music/` | 관현악 엔진과 악보. `az` 청해의 항로, `bc` 신성 연대기와 대양 함대의 이전 곡, `rl` 왕국의 세계, `cw` 충돌하는 세계 |
| `full/` | 웹 게임 3종의 배역(`cast.py`), 7개 언어 대본, 녹음과 마무리 |
| `rts/`, `realm/lines.txt`, `galaxy/lines.py` | 실시간 전략 2종의 대본(61개 언어와 진영 계열 7종 × 게임 언어 7개), 녹음과 마무리 |
| `accents/` | 충돌하는 세계의 진영별 억양과 목소리. `factions.json` 진영의 계열과 억양, `plan.py` 녹음할 대사, `ref/` 언어와 지역별 기준 목소리, `record.py`·`record_scots.py` 녹음과 받아쓰기 검사, `pick_scots.py`·`accent_check.py` 억양 검사, `build.py` 목소리 가공과 음성 묶음 만들기. 녹음 폴더(`base`, `ear`, `acc16` 모델 포함)를 `ACCENT_WORK`에 지정 |
| `bluewater/` | 대양 함대가 지금 쓰는 음악 8곡(`deep.py` 엔진, `songs.py` 악보)과 급박한 전투 보고 대사(`cast.py` 배역, `lines.txt` 7개 언어 대본, `voice.py` 녹음, `finish.py` 마무리) |
| `speed/` | CPU에서 빠르게 녹음하고 받아쓰기로 검사하는 도구 |

`rl`과 `cw`에는 게임에 넣지 않은 지역·진영별 곡의 악보도 남아 있습니다. 게임이 쓰는 곡은 각 게임의 `soundtrack-scenes.mjs`에 적혀 있습니다.

이 폴더를 작업 폴더로 넘겨 실행합니다. 따로 준비할 것은 다음과 같습니다.

- `sf2/MuseScore_General.sf2` (MIT), FluidSynth, FFmpeg
- `model/base`, `model/vd`: Qwen3-TTS 12Hz 1.7B Base와 VoiceDesign (Apache-2.0)
- `model/vox`: VoxCPM2 (Apache-2.0), `model/ear`: faster-whisper small (MIT)
- 잿불수호자 저장소 경로를 `EMBERWARDENS`에, 공개판 충돌하는 세계 경로를 `COLLIDING_WORLDS`에 지정

```sh
python3 music/rl.py                              # 곡 이름을 덧붙이면 그 곡만
python3 full/record.py . clone 40 3 && python3 full/finish_full.py .
python3 bluewater/songs.py silence contact        # 곡 함수 이름을 적습니다
python3 bluewater/voice.py design ko && python3 bluewater/voice.py clone ko 9 && python3 bluewater/finish.py pack
python3 rts/record.py . galaxy 40 3 && python3 rts/record.py . realm 40 2 && python3 rts/vox.py . && python3 rts/finish.py .
```

비영리 전용 음성 모델은 쓰지 않았습니다. 라틴어, 고대 노르드어처럼 맞는 모델이 없는 언어는 가까운 언어로 읽은 근사 발음입니다(`realm/lines.txt` 셋째 칸이 3).
