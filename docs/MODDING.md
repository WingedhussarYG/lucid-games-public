# 모드 만들기 (Lucid Games Public)

English follows the Korean text.

데스크톱 런처(1.5.0 이상), 모바일 앱(1.4.0 이상), 웹사이트(홈의 "모드" 칸)는 사용자가 만든 **모드**를 불러올 수 있습니다. 모드는 게임 속 구단·인물·스태프·리그 이름과 엠블럼(크레스트), 화면 문구를 바꾸는 **데이터와 이미지 묶음**입니다. 프로그램 코드는 넣을 수 없습니다.

- 공개판 자체에는 실제 이름·실제 구단·실제 엠블럼이 들어 있지 않습니다. 모드는 사용자가 직접 만들거나 구해서 넣는 것이고, Lucid Games는 모드를 검토하거나 보증하지 않습니다. 다른 사람에게 권리가 있는 이름이나 이미지를 쓸지는 사용자 책임입니다.
- 웹사이트에서는 모드가 그 브라우저 안에만 설치됩니다(아래 "웹사이트에서 쓰기"). 서버로 올라가지 않고 다른 사람·다른 기기에는 보이지 않습니다. 모드를 쓰던 세이브를 모드가 없는 브라우저에서 열면 게임 기본 데이터로 보입니다.
- 사용자가 직접 창단한 팀(창단 표시가 있는 팀, `founded-…` 팀, 연동 커리어 중 창단 팀)은 모드가 절대 바꾸지 않습니다.

## 1. 파일 구성

```
sample-mod-fc.zip
├─ mod.json                       필수. 아래 형식
├─ README.txt                     선택 (README.txt/.md, LICENSE.txt/.md, CREDITS.txt 만 허용)
└─ assets/
   └─ crests/sample-mod-fc.png    이미지: PNG, WebP, JPEG 만 허용
```

zip 안에 `mod.json` 이 바로 있어도 되고, 폴더 하나(`sample-mod-fc/mod.json`)로 감싸도 됩니다.

## 2. mod.json

```json
{
  "format": "lucid-mod",
  "schema": 1,
  "id": "sample-mod-fc",
  "name": "Sample Mod Pack",
  "version": "1.0.0",
  "author": "Sample Author",
  "description": "Fictional example.",
  "license": "CC0-1.0",
  "priority": 0,
  "permissions": ["names", "images", "text"],
  "games": {
    "touchline-manager": {
      "minVersion": "v55-public.19",
      "clubs": {
        "359": { "name": "Sample Mod FC", "short": "Sample Mod", "abbr": "SMF",
                 "crest": "assets/crests/sample-mod-fc.png", "color": "#2ea05a",
                 "names": { "ko-KR": "샘플 모드 FC" } }
      },
      "people": { "pmz04m": { "name": "Alex Placeholder", "short": "A. Placeholder" } },
      "text":   { "en-GB": { "저장": "Store" } }
    }
  }
}
```

| 키 | 설명 |
| --- | --- |
| `format`, `schema` | 항상 `"lucid-mod"`, `1` |
| `id` | 소문자·숫자·`-`, 3~48자. 같은 id를 다시 가져오면 덮어씁니다 |
| `name`, `author` | 80자 이하. `description` 500자, `license` 80자(선택) |
| `version` | `1.2.3` 형식(semver). 세이브에 id와 함께 기록됩니다 |
| `priority` | -100~100. 처음 가져올 때의 기본 순서. 이후 순서는 런처에서 바꿉니다 |
| `permissions` | 모드가 쓰는 내용 종류. 선언하지 않은 종류가 들어 있으면 거부합니다: `names`(이름·약칭·색), `images`(엠블럼), `text`(문구), `add`(새 항목), `rts-factions`, `rts-units`, `rts-buildings`, `rts-abilities` |
| `games` | 게임 id → 내용. `minVersion`/`maxVersion` 으로 맞는 게임 판을 정할 수 있습니다(숫자는 숫자로 비교) |

### 게임별 내용

| 섹션 | 필드 |
| --- | --- |
| `clubs` | `name`, `short`, `abbr`(8자), `crest`(이미지 경로), `stadium`, `color`(`#rrggbb`), `names`(언어별 이름) |
| `people` | `name`, `short`, `names` |
| `staff` | `name`, `names` |
| `leagues` | `name`, `short`, `logo`, `names` |
| `stadiums` | `name` (형식에 예약됨, 현재 스포츠 게임은 `clubs.stadium` 을 씁니다) |
| `text` | 언어 → { 원래 문구: 바꿀 문구 } |
| `add` | `clubs`/`people` 새 항목(형식 검사만 함. 현재 스포츠 게임은 적용하지 않음) |
| `factions`, `units`, `buildings`, `abilities` | 전략 게임용(아래 6절) |

키는 게임 데이터의 id입니다. 언어 태그: `ko-KR en-GB en-US es-ES ja-JP zh-CN de-DE fr-FR` 또는 `ko en es ja zh de fr`.

게임마다 실제로 바뀌는 필드:

| 게임 | 구단 | 인물 | 스태프 | 리그 | 적용 방식 |
| --- | --- | --- | --- | --- | --- |
| 터치라인 매니저 | name short abbr crest stadium color | name short | name | name | 세이브에 기록 |
| 더그아웃 매니저 | name short stadium color, crest | name | name | name (GLB…) | 세이브에 기록 |
| 그리드아이언 매니저 | name short stadium color, crest | name | name | – | 세이브에 기록 |
| e-챔피언 매니저 | name short crest color | name, short(=핸들) | name | – | 세이브에 기록 |
| 피트 매니저 | name short color, crest | 드라이버 name short | name | – | 화면 표시만 |
| 스포츠 엠파이어 | name crest stadium | – | – | – | 화면 표시만 |

스포츠 엠파이어의 구단 id는 `touchline-manager:349` 처럼 게임 이름이 붙은 형태입니다. 피트 매니저와 스포츠 엠파이어는 서버가 진행을 보관하므로 모드는 화면에만 적용되고 세이브에는 남지 않습니다.

### 웹사이트에서 쓰기

홈의 **모드** 칸에서 zip을 고르면 브라우저 안에서 3절의 검사를 그대로 하고(서버로 보내지 않음), 결과를 보여 준 뒤 **이 브라우저에 설치**를 누르면 그 브라우저의 저장소(IndexedDB `lgp-mods`)에 꺼진 상태로 넣습니다. 그다음 모드마다 게임별로 켜고 끕니다. 켠 내용은 그 게임을 다음에 시작할 때 반영되고, 게임 화면 위 막대에 "모드 N개 적용"이 표시됩니다.

- 모드 파일은 서버, 구글 드라이브, 세이브 파일 어디에도 들어가지 않습니다. 세이브에는 다른 판과 같이 모드의 id·버전만 남습니다.
- 브라우저의 사이트 데이터를 지우면 모드도 사라지고, 다른 기기·브라우저로 옮겨지지 않습니다. zip 파일을 따로 보관하세요. 설치된 모드는 **zip으로 내보내기**로 다시 받을 수 있습니다.
- 적용 방식: 모드가 하나라도 설치된 브라우저에서만 사이트의 서비스 워커(`/sw.js`)가 켜지고, 게임 화면이 요청할 때 `/api/mods` 와 `/__lucid_mods/<id>/assets/…`(그 게임의 내용이 실제로 쓰는 그림만, `Content-Security-Policy: sandbox`·`nosniff`)를 그 브라우저의 저장소에서 응답합니다. 다른 요청은 건드리지 않고, 마지막 모드를 지우면 서비스 워커도 해제됩니다. 스포츠 게임은 시작 전에 같은 내용을 `window.__PORTABLE__.mods` 로 받습니다.
- 웹에서 모드를 받는 게임: 스포츠 6종과 전략 게임 2종(런처와 같은 `modApi` 표시가 있는 판). 청해의 항로·대양 함대·신성 연대기는 모드를 받지 않습니다. 순서는 `priority`, 그다음 설치한 순서입니다(웹에는 순서 바꾸기가 없습니다). 모드는 64개까지 설치할 수 있습니다.
- 서비스 워커나 IndexedDB를 쓸 수 없는 브라우저(일부 사생활 보호 창)에서는 설치할 수 없고, 게임은 기본 데이터로 실행됩니다.

### 템플릿 내보내기

데스크톱 런처의 **모드 → 모드 템플릿 내보내기**는 고른 폴더에 `<게임>-mod-template/mod.json`(빈 뼈대)과 `<게임>-ids.json`(이 판의 구단·인물·스태프 id와 공개판 이름·엠블럼 경로)을 씁니다. id를 찾을 때 이 파일을 보세요.

## 3. 검사(보안)

가져올 때, 목록을 볼 때, 게임을 시작할 때마다 다시 검사합니다(모드 폴더는 손으로 고칠 수 있으므로). 웹사이트는 같은 검사기(`web/runtime/mods.js`)로 zip을 고를 때와 설치할 때 전체를, 게임을 시작할 때 mod.json을, 그림을 내줄 때 그 그림을 다시 검사합니다.

- zip: 50MB, 파일 2000개, 파일당 8MB, 합계 128MB, 압축률 200배 제한. zip64·분할·암호화·심볼릭 링크·`..`·절대 경로·역슬래시·드라이브 문자·중복(대소문자 무시)·겹치는 항목·뒤에 붙은 데이터는 거부. CRC 확인.
- 파일: `mod.json`, 문서 파일, `assets/` 아래 PNG/WebP/JPEG 만. 이미지는 실제 파일 머리로 형식과 크기(최대 4096×4096, 4MB)를 확인. `.js .wasm .html .svg .css .exe .sh .py .zip` 등 코드·실행·압축 파일은 이름만으로도 거부.
- mod.json: 모르는 키 거부, 길이·문자(제어문자·`<` `>` 금지)·범위 검사, 선언한 권한 확인, 참조한 이미지가 모드 안에 있는지 확인. 게임에는 검사를 통과한 내용만 전달됩니다.
- 게임은 이미지를 `/__lucid_mods/<id>/assets/...` 로만 받고, 그 목록에 있는 파일만 `Content-Security-Policy: sandbox`, `nosniff` 로 제공됩니다. `mod.json` 이나 다른 파일은 열리지 않습니다. 여러 게임용 모드라도 게임마다 그 게임의 내용이 참조하는 그림만 목록에 들어갑니다.

## 4. 순서·세이브

- 모드는 꺼진 상태로 설치됩니다. 켜고 끄기·순서 바꾸기·삭제는 그 게임이 실행 중이 아닐 때 할 수 있고, 다음 시작부터 반영됩니다. 아래쪽 모드가 같은 항목을 이깁니다.
- 게임 창 제목과 화면 왼쪽 아래에 "모드 적용" 표시가 붙습니다.
- 세이브(커리어)에는 쓰인 모드의 id·버전이 기록되고, 통합 세이브(`.lpsave.json`)에는 켜 둔 모드 목록(`mods`)이 들어갑니다. 모드 파일 자체는 들어가지 않습니다.
- 그 모드 없이 세이브를 열면 원래 데이터로 돌아가고 "이 세이브를 만들 때 쓰던 모드가 지금은 꺼져 있습니다" 안내가 나옵니다. 모드가 바꾼 값 중 게임이 나중에 다시 바꾼 값은 그대로 둡니다. 공개판 이름 정리표(마이그레이션)는 모드 이름을 되돌리지 않습니다.

## 5. 문제 해결

목록의 "거부됨" 뒤에 이유 코드가 나옵니다: `NOT_ZIP`, `UNSUPPORTED_ZIP`, `BAD_PATH`, `LINK_NOT_ALLOWED`, `DUPLICATE_FILE`, `TOO_LARGE`, `TOO_MANY_FILES`, `CODE_NOT_ALLOWED`, `FILE_NOT_ALLOWED`, `BAD_IMAGE`, `NO_MANIFEST`, `BAD_MANIFEST`, `UNSUPPORTED_SCHEMA`, `UNKNOWN_FIELD`, `BAD_FIELD`, `PERMISSION_MISSING`, `BAD_ASSET`, `MISSING_ASSET`, `UNKNOWN_GAME`, `NOT_FOR_GAME`, `ID_MISMATCH`, `TOO_MANY_MODS`(게임당 64개). "설치된 게임 판과 맞지 않음"은 `minVersion`/`maxVersion` 이나 게임 판이 아직 모드를 지원하지 않을 때입니다.

## 6. 전략 게임(RTS) 형식

왕국의 세계(6.0.2-public.10부터)가 이 형식을 적용합니다. 충돌하는 세계도 2.5.2-public.12부터 적용합니다(아래 "충돌하는 세계" 항목). 두 게임 모두 데스크톱 런처와 웹사이트(키보드·마우스가 있는 컴퓨터)에서 적용됩니다. 두 게임의 내용에는 `factions` `units` `buildings` `abilities` `text` 만 쓸 수 있고, 구단·인물 같은 스포츠 섹션은 거부됩니다.

```json
"world-of-realms": {
  "minVersion": "6.0.2-public.10",
  "factions":  [{ "id": "sample-order", "name": "Sample Order", "basedOn": "francia", "color": "#3366cc",
                  "emblem": "assets/factions/order.png", "units": ["sample-guard"], "buildings": ["sample-keep"],
                  "description": "A fictional order." }],
  "units":     [{ "id": "levy_footman", "name": "Sample Levy", "names": { "ko": "샘플 향토병" },
                  "stats": { "hp": 80, "attack": 12, "armor": 2, "pierceArmor": 3 } },
                { "id": "sample-guard", "name": "Sample Guard", "faction": "sample-order", "basedOn": "levy_footman",
                  "stats": { "hp": 120, "speed": 1.1, "range": 0, "sight": 6, "buildTime": 10, "population": 1,
                             "attackSpeed": 1.5, "cost": { "food": 50, "gold": 20 } },
                  "abilities": ["sample-shield"],
                  "sprite": { "image": "assets/units/guard.png", "frameWidth": 64, "frameHeight": 64,
                              "frames": 8, "fps": 10, "anchorX": 0.5, "anchorY": 1 },
                  "portrait": "assets/units/guard-face.png" }],
  "buildings": [{ "id": "town-center", "name": "Sample Hall", "produces": ["sample-guard"] },
                { "id": "sample-keep", "name": "Sample Keep", "basedOn": "castle",
                  "stats": { "hp": 3000, "armor": 5, "pierceArmor": 6, "buildTime": 90, "population": 10 } }],
  "abilities": [{ "id": "sample-shield", "name": "Sample Shield", "basedOn": "shield-mode",
                  "params": { "damage": 6, "cooldown": 2 }, "icon": "assets/icons/shield.png" }]
}
```

- **id.** 원래 항목의 id를 쓰면 그 항목을 바꾸고, 새 id는 `basedOn`(원래 또는 앞에서 정의한 항목)을 복사한 새 항목입니다. 숫자 범위와 허용 키는 `launcher-desktop/app/mods.cjs` 의 `rtsRecord`(모바일 `launcher-mobile/lib/mods.dart`)와 같고, 게임도 같은 범위로 다시 자릅니다. 찾을 수 없는 id는 무시합니다.
- **원래 id.** 세력은 문명 키(`england`, `francia` …), 유닛은 소문자 내부 이름(`levy_footman`, `bowman` …; 이름이 겹치는 유닛은 `int-<번호>`, 번호만 써도 됨), 건물은 `town-center house lumber-camp mining-camp mill farm dock barracks archery-range stable blacksmith market monastery university siege-workshop castle tower wonder palisade palisade-gate wall gate bombard-tower fish-trap pasture trading-post caravanserai frontier-fort barn`, 능력은 `charge shield-mode rally-cry terror armor-break battle-rhythm`. 전체 목록은 템플릿 내보내기의 `world-of-realms-ids.json` 에 있습니다.
- **세력.** 원래 세력: 이름·설명·엠블럼만 바꿉니다. 새 세력: `basedOn` 문명의 규칙(고유 기술·보너스)과 유닛·건물을 그대로 가진 새 선택지입니다. `units`/`buildings` 는 그 세력에 그 모드의 새 유닛·건물을 줍니다. `color` 는 검사만 하고 적용하지 않습니다(플레이어 색을 씁니다).
- **유닛 stats.** `hp`, `attack`(주 공격: 근접이면 근접, 아니면 원거리 피해), `armor`(근접 방어), `pierceArmor`(원거리 방어), `speed`, `range`, `sight`, `buildTime`(초, 최소 1), `population`, `attackSpeed`(공격 사이 초), `cost`(`food` `wood` `gold` `stone`; 적으면 비용 전체를 바꿈). 새 유닛은 `faction` 이 있거나 같은 모드의 세력이 나열하면 그 세력만, 아니면 바탕 유닛을 가진 모든 세력이 생산합니다. 생산 건물은 `produces` 로 정한 건물, 없으면 바탕 유닛의 건물, 시대는 바탕 유닛과 같습니다.
- **능력.** 게임 규칙에 있는 능력 6개만 있습니다(새 규칙은 만들 수 없음). 새 능력 id는 `basedOn` 능력 규칙을 다른 수치로 씁니다. `params`: `charge` damage(첫 공격 피해 +%)·range, `shield-mode` damage(근접·원거리 방어 +)·cooldown(방패 태세 뒤 공격 대기 초), `rally-cry` radius·duration, `terror` radius·duration·cooldown, `armor-break` damage(한 번 칠 때 방어 감소)·duration, `battle-rhythm` damage(한 번 칠 때 공격 속도 +%, 최대 30%)·duration. 새 유닛의 `abilities` 는 물려받은 능력을 대신하고, 원래 유닛에는 더해집니다.
- **건물.** 원래 건물 id: 모든 세력의 그 건물 이름·수치를 바꿉니다. 새 id: `basedOn` 건물 종류를 그 세력(`faction` 또는 나열한 세력)에서 대신합니다. `produces` 는 더해집니다. 건물 `sprite` 는 검사만 하고 적용하지 않습니다(3D 모형 유지).
- **그림.** `sprite` 는 오른쪽을 보는 프레임을 왼쪽→오른쪽, 다음 줄 순서로 둔 시트입니다. 멈춰 있으면 0번, 움직이거나 일하면 `fps` 로 재생하고 왼쪽으로 가면 뒤집습니다. 시트 1픽셀이 확대 1에서 0.625 화면 픽셀입니다. 시트가 없는 새 유닛은 바탕 유닛의 모형을 씁니다. `portrait` 는 명령 칸·선택 그림, `emblem` 은 세력 선택 화면, `icon` 은 능력 표시에 쓰입니다.
- **글.** `name`/`names` 와 `text`(언어 → {원래 문구: 바꿀 문구}; 원래 문구는 한국어 원문이나 그 언어로 보이는 문구)는 게임의 번역을 거칩니다.
- **세이브.** 세이브에 켜 둔 모드(id·버전·이름)와 새 유닛·세력의 바탕이 기록됩니다. 그 모드 없이 불러오면 원래 데이터로 돌아가(새 유닛은 바탕 유닛, 새 세력은 바탕 문명, 대기열의 새 유닛은 바탕 유닛) 모드 이름을 적은 안내가 7개 언어로 나옵니다. 모드 이전의 세이브는 그대로 열립니다.
- 웹사이트판은 방문자가 그 브라우저에 설치해 켠 모드만 받습니다(2절 "웹사이트에서 쓰기"). 모드가 없는 브라우저에는 `/api/mods` 와 `/__lucid_mods/` 가 없습니다.

### 충돌하는 세계

`"colliding-worlds"` 에 같은 섹션을 쓰고 `minVersion` 은 `2.5.2-public.12` 입니다. 위 규칙이 같고 다른 점만 적습니다.

- **원래 id.** 세력은 `sf_<키>`(예: `sf_empire`, `sf_obsidianguild`) 또는 짧은 키(`empire`), 유닛은 소문자 로스터 키(`etr_trooper_recruit` …), 건물은 위 30개에 `airbase animal-farm anti-infantry-turret anti-vehicle-turret anti-air-turret special-factory ancient-works tech-lab shield-generator power-plant reactor vacuum-device` 를 더한 40개, 능력은 게임의 능력 키(키가 id 형식이 아니면 `ability-<16진수 8자리>`)입니다. 전체 목록(71개 세력, 3376개 유닛, 1555개 능력과 각 세력의 생산 건물)은 템플릿 내보내기의 `colliding-worlds-ids.json` 에 있습니다.
- **능력.** 게임에 있는 능력 규칙만 쓸 수 있습니다. 원래 능력 id는 그 능력을 가진 모든 유닛에서 수치를 바꾸고, 새 id는 `basedOn` 능력의 규칙을 다른 수치로 씁니다. `params`: `cooldown`(재사용 대기 초), `range`, `damage`, `radius`, `duration`(초), `cost`(에너지). 템플릿에는 능력마다 0이 아닌 값만 나옵니다.
- **비용.** `cost` 의 `food` `wood` `gold` `stone` 은 게임의 네 자원 칸에 순서대로 들어갑니다.
- **세이브.** 저장 시 모드와 새 유닛·세력의 바탕이 기록되고, 모드 없이 불러오면 원래 데이터로 돌아가며 안내가 게임의 6개 언어로 나옵니다. 공개판 이름 정리는 모드가 붙인 이름과 키를 바꾸지 않습니다. 모드 이전 세이브는 그대로 열립니다.

---

# Making mods (English)

The desktop launcher (1.5.0+), the mobile app (1.4.0+) and the website (the Mods panel of the home page) load user-made **mods**: bundles of **data and images** that rename clubs, people, staff and leagues, replace crests and change interface text. Mods can never contain program code.

- The public edition itself ships no real names, clubs or crests. Mods are supplied by the user; Lucid Games does not check or endorse them, and the user is responsible for names or images whose rights belong to others.
- On the website a mod is installed in that browser only (see *On the website* below): it is never uploaded and no other person or device sees it. A save made with mods shows the stock data in a browser without them.
- Teams the player created (the foundation marker, `founded-…` ids, founded linked-career snapshots) are never changed by a mod.

**Files.** A zip with `mod.json`, optional `README.txt/.md`, `LICENSE.txt/.md`, `CREDITS.txt`, and images under `assets/` (PNG, WebP, JPEG). The zip may also hold one folder that contains these.

**mod.json.** See the example above. `format` `"lucid-mod"`, `schema` 1, `id` (lowercase letters, digits, `-`, 3–48), `name`, semver `version`, `author`, optional `description`, `license`, `priority` (-100…100), `permissions` (`names`, `images`, `text`, `add`, `rts-factions`, `rts-units`, `rts-buildings`, `rts-abilities`; content of an undeclared kind is refused) and `games` (game id → content, with optional `minVersion`/`maxVersion`, compared with numbers as numbers). Sections: `clubs` (name, short, abbr, crest, stadium, color, names), `people` (name, short, names), `staff` (name, names), `leagues` (name, short, logo, names), `stadiums` (reserved), `text` (locale → {original: replacement}), `add` (validated only; the sports games do not apply it yet) and the RTS sections. Keys are the game's own ids; the table above shows which fields each game applies. Pit Manager and Sports Empire keep the career on their server, so mods only change what the page shows and are not recorded in their saves. Sports Empire club ids look like `touchline-manager:349`.

**On the website.** Pick a zip in the Mods panel of the home page: the checks below run inside the browser (nothing is sent anywhere), the panel says what the mod is and changes, and *Install in this browser* stores it, switched off, in that browser's IndexedDB (`lgp-mods`). It is then switched on per game, applies at the game's next start, and the bar above the game says "Modded (N)". Mod files never go to a server, to Google Drive or into a save file (saves record id and version only, as elsewhere). Clearing the browser's site data removes the mods, and they do not move to another device or browser, so keep the zip; *Export as zip* gives an installed mod back. Only in a browser with at least one mod installed, the site's service worker (`/sw.js`) answers `/api/mods` and `/__lucid_mods/<id>/assets/…` for game pages from that database (only the images that game's content refers to, with `Content-Security-Policy: sandbox` and `nosniff`); it touches no other request and is unregistered when the last mod is removed. The sports games get the same manifest as `window.__PORTABLE__.mods` before they start. The six sports games and the two strategy games take mods on the website (the versions marked `modApi`, as in the launcher); Azure Voyage, Bluewater Command and Chronica Divina do not. Load order is `priority`, then the order of installing (the website has no reordering); at most 64 mods. A browser without service workers or IndexedDB (some private windows) cannot install mods and runs the stock data.

**Template.** Desktop: Mods → Export mod template writes `<game>-mod-template/mod.json` (a skeleton) and `<game>-ids.json` (ids, public names and crest paths of the installed version).

**Checks.** Re-run at import, when listing and before every launch (the website uses the same validator, `web/runtime/mods.js`: the whole mod when a zip is picked and installed, mod.json at every game start, each image when it is served): zip limits (50 MB, 2000 files, 8 MB per file, 128 MB total, ratio 200), no zip64, split, encrypted or linked members, no traversal, absolute, backslash or drive paths, no duplicates (case-insensitive), no overlapping members or trailing data, CRC checked; only mod.json, the doc files and real PNG/WebP/JPEG images up to 4096×4096 and 4 MB; code and archive extensions refused by name; strict manifest (unknown keys, lengths, characters, ranges, permissions, referenced images must exist). Games load images only from `/__lucid_mods/<id>/assets/…`, and only listed files are served, with `Content-Security-Policy: sandbox` and `nosniff`; each game's list holds only the images its own content refers to.

**Order and saves.** Mods install switched off; switching, reordering and removing work while that game is closed and apply at its next start; a mod lower in the list wins. The game window title and a badge say "Modded". Careers record the mods' id and version, and the unified `.lpsave.json` lists the enabled mods (`mods`), never the mod files. Loading a career without its mods restores the stock data and shows a notice; values the game changed afterwards are kept; the public rename tables never undo a mod name.

**RTS (section 6).** World of Realms applies the format from 6.0.2-public.10 and Colliding Worlds from 2.5.2-public.12 (see *Colliding Worlds* below), in the desktop launcher and on the website (on a computer with a keyboard and a mouse). Both games take only `factions`, `units`, `buildings`, `abilities` and `text`; sports sections are refused.
- *Ids.* A stock id changes that entry; a new id copies its `basedOn` (stock or defined earlier). Ranges and keys are those of `rtsRecord` in `launcher-desktop/app/mods.cjs` (and `launcher-mobile/lib/mods.dart`); the game clamps to the same ranges again and ignores ids it cannot resolve. Stock ids: factions are civilisation keys (`england`, `francia`, …); units are lowercase internal names (`levy_footman`, `bowman`, …; `int-<number>` where a name is shared, or the bare number); buildings are `town-center house lumber-camp mining-camp mill farm dock barracks archery-range stable blacksmith market monastery university siege-workshop castle tower wonder palisade palisade-gate wall gate bombard-tower fish-trap pasture trading-post caravanserai frontier-fort barn`; abilities are `charge shield-mode rally-cry terror armor-break battle-rhythm`. The template export's `world-of-realms-ids.json` lists them all.
- *Factions.* A stock faction gets a new name, description and emblem. A new one is an extra choice with its base civilisation's rules, units and buildings; its `units`/`buildings` give it that mod's new entries. `color` is validated but not applied (player colours are used).
- *Unit stats.* `hp`, `attack` (main attack: melee for melee units, else ranged), `armor` (melee), `pierceArmor` (ranged; new in this release, also for buildings), `speed`, `range`, `sight`, `buildTime` (seconds, at least 1), `population`, `attackSpeed` (seconds between attacks), `cost` (`food wood gold stone`; replaces the whole cost). A new unit is trained by its `faction` or the factions of the same mod that list it, otherwise by every faction with its base unit, at the building in `produces` (else its base's building) and its base's age.
- *Abilities.* Only the six rules in the game exist; a new ability id uses its `basedOn` rule with other numbers. `params`: charge damage (% first hit) and range; shield-mode damage (melee and ranged armour added) and cooldown (seconds before attacking again); rally-cry radius and duration; terror radius, duration and cooldown; armor-break damage (armour removed per hit) and duration; battle-rhythm damage (% attack speed per hit, at most 30%) and duration. A new unit's `abilities` replace the inherited ones; a stock unit's are added.
- *Buildings.* A stock id renames and retunes that building for every faction; a new id replaces its `basedOn` kind for its faction(s). `produces` adds. Building `sprite` is validated but not applied (the 3D model stays).
- *Graphics.* A `sprite` sheet holds right-facing frames left to right, then the next row; frame 0 when idle, played at `fps` while moving or working, mirrored when walking left; one sheet pixel is 0.625 screen pixels at zoom 1. A new unit without a sheet uses its base unit's model. `portrait`: command card and selection picture; `emblem`: faction picker; `icon`: ability line.
- *Text.* `name`/`names` and `text` (locale → {original: replacement}, original being the Korean source or the text as shown in that language) go through the game's translation.
- *Saves.* A save records the enabled mods (id, version, name) and the bases of new units and factions. Loaded without them it falls back to the stock data (new units become their base unit, new factions their base civilisation, queued new units their base) and shows a notice naming the missing mods in all seven languages. Saves from before mods load unchanged.
- *Colliding Worlds* (`"colliding-worlds"`, `minVersion` `2.5.2-public.12`): the same rules, except stock ids are `sf_<key>` faction keys (or the short key), lowercase roster unit keys (`etr_trooper_recruit`, …), the 30 buildings above plus `airbase animal-farm anti-infantry-turret anti-vehicle-turret anti-air-turret special-factory ancient-works tech-lab shield-generator power-plant reactor vacuum-device`, and the game's ability keys (`ability-<8 hex digits>` where a key is not a valid id); `colliding-worlds-ids.json` lists all 71 factions, 3376 units and 1555 abilities. Only existing ability rules exist: a stock ability id retunes it on every unit that has it, a new id reuses its `basedOn` rule with `params` `cooldown`, `range`, `damage`, `radius`, `duration`, `cost` (energy). `cost` maps `food wood gold stone` to the game's four resources in order. Saves fall back to stock with the notice in the game's six languages; the public rename pass never undoes mod names or keys.
- The website edition only receives the mods its visitor installed and switched on in that browser (*On the website* above); a browser without mods has no `/api/mods` and no `/__lucid_mods/`.
