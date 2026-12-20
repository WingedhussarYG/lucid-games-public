# Lucid Games Public

Twelve browser and desktop games with their launchers, the public website and every build tool.
일반 공개판 소스입니다. 게임 12종, 런처(데스크톱·모바일), 공개 웹사이트, 빌드 도구가 들어 있습니다.

| 폴더 | 내용 |
| --- | --- |
| `games/<game>` | 게임 12종의 소스. 10종은 웹(휴대용 모듈) 게임, `world-of-realms`·`colliding-worlds` 는 Go/WASM 실시간 전략 게임 |
| `web` | 공개 웹사이트(Cloudflare Workers 정적 자산). 홈, 브라우저 플레이, 세이브 내려받기·올리기, 다운로드, 위키 |
| `launcher-desktop` | Electron 데스크톱 런처(Windows·macOS·Linux) |
| `launcher-mobile` | Flutter 모바일 런처(Android·iOS) |
| `tools` | 게임 모듈 포장, 릴리스 조립, 제3자 고지 재생성 |
| `.github/workflows` | 전체 빌드 → 릴리스 자산 → 웹 배포 초안 |

## 12종 통합 다운로드 · Complete collection

[Lucid-Games-Public-Collection.zip](https://github.com/WingedhussarYG/lucid-games-public/releases/download/public-latest/Lucid-Games-Public-Collection.zip)에서 런처와 12종을 한 번에 받으세요. 코트 매니저를 포함한 12개 모듈은 `Lucid Public Content`에 있습니다. 코트 매니저의 독립 실행 HTML과 명단 MOD는 `Extras/Court-Manager`에 있습니다. 설치한 게임은 런처에서 목록을 새로고침하고 업데이트하세요.

All twelve modules are in `Lucid Public Content`. The standalone Court Manager HTML and name mod are in `Extras/Court-Manager`. Individual LGM files support updates through the launcher.

## 설정은 한 곳

`site.config.json` 에 웹사이트 주소(`siteOrigin`), GitHub 저장소(`repository`: `WingedhussarYG/lucid-games-public`), 릴리스 태그(`releaseTag`), Worker 이름이 있습니다.
환경 변수 `LUCID_PUBLIC_ORIGIN`, `LUCID_PUBLIC_REPOSITORY`, `LUCID_PUBLIC_RELEASE_TAG` 가 있으면 그 값이 우선합니다.
소스의 다른 곳에는 주소나 저장소 이름이 적혀 있지 않습니다. 런처에 들어가는 기본값(`launcher-desktop/app/site.json`, `launcher-mobile/lib/common.dart`)이 이 파일과 다르면 `python3 tools/site-settings.py --lint` 가 실패합니다.

사이트가 아직 없는 페이지로 연결하지 않도록 스위치가 두 개 있습니다(환경 변수 `LUCID_PUBLIC_REPOSITORY_PUBLISHED`, `LUCID_PUBLIC_RELEASES_PUBLISHED` 로도 지정, 값은 true/false).

| 스위치 | false(기본) | true |
| --- | --- | --- |
| `repositoryPublished` | 바닥글의 "소스 저장소" 링크를 숨김 | 저장소 링크 표시 |
| `releasesPublished` | 런처·패키지·소스·게임 모듈 다운로드를 "준비 중"으로 표시, 런처 카탈로그 비움 | GitHub 릴리스 주소로 연결, 런처가 모듈을 내려받음 |

저장소를 공개하고 릴리스 자산을 올린 뒤 두 값을 true 로 바꾸고 웹사이트를 다시 빌드합니다. `releasesPublished` 는 `repositoryPublished` 가 true 일 때만 효과가 있습니다. 하나만 닫아 두려면 `web/catalog.json` 의 해당 다운로드에 `"status": "hold"` 를 적습니다(지금은 iOS IPA 와 통합 패키지 ZIP 이 hold). Android APK 는 정식 서명 키 없이 디버그 키로 서명한 시험판이라 파일 이름이 `lucid-games-public-<버전>-android-test.apk` 입니다. 정식 서명판을 올릴 때는 catalog 의 파일 이름을 `-android.apk` 로 되돌립니다. Actions 의 `website.yml` 은 저장소에서 돌기 때문에 저장소 링크를 켜고(저장소 변수 `LUCID_PUBLIC_REPOSITORY_PUBLISHED=false` 로 끌 수 있음), 초안이 아닌 릴리스가 있을 때만 다운로드를 엽니다.

## 필요한 도구

Node.js 22.13 이상, Python 3.12 이상, pnpm(게임별 잠금 파일 기준), Go 1.25(RTS 2종), Flutter 3.29.3 + JDK 17(모바일), Electron 45.2.2 배포 묶음 4개(데스크톱, `launcher-desktop/runtime-lock.json` 에 크기와 SHA-256 기록).

## 처음부터 빌드하기

```sh
# 1. 게임 모듈(.lgm) 12개. 각 게임 폴더에서 잠금 파일대로 의존성을 설치한 뒤 실행합니다.
#    (pnpm-lock.yaml 이 있으면 pnpm install --frozen-lockfile, 아니면 npm ci; portable/package-lock.json 이 있으면 npm ci --prefix portable)
python3 tools/pack-game.py <game> ../out/<game>

# 2. 데스크톱 런처 4종
python3 launcher-desktop/package.py --runtimes /path/to/electron-archives --output ../out/desktop --jobs 1
python3 launcher-desktop/verify-release.py --packages ../out/desktop

# 3. 모바일 런처 (자세한 내용은 launcher-mobile/README.md)
cd launcher-mobile && flutter build apk --release \
  --dart-define=LUCID_PUBLIC_ORIGIN=https://your.site --dart-define=LUCID_PUBLIC_REPOSITORY=owner/repo

# 4. 릴리스 폴더: 모듈, catalog.json, 런처, 통합 패키지 ZIP, 통합 소스 ZIP, SHA256SUMS.txt
python3 tools/release.py --modules ../out --desktop ../out/desktop --mobile ../out/mobile --output ../out/release

# 5. 웹사이트
cd web && npm ci && python3 build.py --modules ../../out --require-all
node tools/dev-server.mjs            # http://localhost:8788 에서 확인
node tests/home.mjs http://127.0.0.1:8788 /tmp/shots              # 홈 검사(Playwright Chromium)
node tests/voyage.mjs http://127.0.0.1:8788 /tmp/work             # 항해 3종: 플레이 → 세이브 내보내기 → 새 브라우저에서 가져오기
node tests/play.mjs http://127.0.0.1:8788 /tmp/work pit-manager -  # 휴대용 게임 1종(pit-manager, e-champion-manager) 커리어·세이브 왕복
node tests/rts.mjs http://127.0.0.1:8788 /tmp/work world-of-realms # 실시간 전략: 스커미시·저장·불러오기·세이브 왕복
node tests/migrate-hook.mjs                                         # 세이브 변환기(migrate-private.mjs·migrate/): 묶기·설치·제공·ctx.data (브라우저 불필요)
cd dist && npx wrangler deploy        # 배포(Cloudflare 계정 필요)
```

웹사이트에서 게임을 여는 스위치는 `web/catalog.json` 입니다(다운로드는 위의 `releasesPublished`). `status` 가 `ready` 이고 해당 모듈이 `--modules` 폴더에 있을 때만 게임이 공개됩니다. `approvedSha256` 을 적은 게임은 그 해시와 같은 모듈 파일만 쓰고, 같은 이름으로 다시 만든 파일은 해시를 고칠 때까지 열리지 않습니다(`tools/release.py --ready-only` 도 같은 규칙).
게임에 `"requires": "keyboard-mouse"` 를 적으면(왕국의 세계, 충돌하는 세계) 홈과 플레이 화면에 "데스크톱 컴퓨터에서 키보드와 마우스로 플레이해야 원활하다"는 안내가 붙고, 휴대폰·태블릿에서는 목록에 사유와 함께 보이기만 하고 실행되지 않습니다(게임 파일도 받지 않음. 세이브 내보내기·가져오기는 그대로 됩니다). 휴대폰·태블릿 판정은 `web/runtime/device.js` 한 곳에 있습니다: 모바일 사용자 에이전트, Mac 으로 표시되는 iPadOS(터치 지원), 또는 터치 화면만 있고 마우스·트랙패드가 없는 기기. 창 너비는 보지 않으므로 좁은 데스크톱 창이나 터치 화면 노트북은 막지 않습니다. 모바일 앱도 이 두 게임을 같은 사유와 함께 보여 주기만 하고, 데스크톱 런처는 영향이 없습니다. 검사는 `web/tests/device.mjs`.
모듈 파일(.lgm), 런처, 통합 패키지, 통합 소스는 GitHub 릴리스 자산으로 올리고 웹사이트는 그 주소로 연결합니다(Workers 정적 자산은 파일당 25MiB 제한).

## 저장 데이터

웹·데스크톱·모바일은 같은 통합 세이브 파일(`lucid-public-save` 버전 1, `.lpsave.json`)을 씁니다. 자세한 설명은 웹사이트의 `/saves/` 페이지(`web/pages/saves.html`)에 있습니다.

- 기본(구글 계정 없이): 세이브는 그 브라우저의 저장소(IndexedDB 등)에만 있고 서버로 보내지 않습니다. **브라우저의 사이트 데이터·기록을 지우거나, 시크릿 창을 닫거나, 다른 브라우저·다른 컴퓨터에서 열면 세이브가 없습니다.** 일반 창을 닫는 것만으로는 지워지지 않습니다. "세이브 내보내기" 파일이나 세이브 폴더로 따로 보관하세요.
- 구글 드라이브(선택): 홈에서 "구글 드라이브 연결"을 누르면 그 구글 계정의 내 드라이브 맨 위 `Lucid Games Public` 폴더에 게임별 `<게임>.lpsave.json` 이 저장됩니다. 게임에서 저장하면 최대 2분 간격과 게임을 나갈 때 자동으로 올리고, "드라이브와 맞추기" 버튼은 슬롯마다 더 나중에 저장된 쪽을 남깁니다. 게임을 열 때 드라이브에 더 최근 세이브가 있으면 불러올지 묻고, 더 새 기록을 덮어쓰기 전에는 경고한 뒤 이전 파일을 `백업` 하위 폴더에 남깁니다(게임·모드당 1개, 7일 뒤 삭제). 권한은 `drive.file` 하나라서 사이트가 만든 파일만 보입니다. 드라이브 폴더에 직접 복사해 넣은 파일은 사이트가 읽지 못하니 "세이브 불러오기" 버튼을 쓰세요. 구글 계정 저장 공간이 가득 차면 업로드되지 않습니다. 토큰은 그 탭의 sessionStorage에만 있고(약 1시간, 홈과 게임 화면이 함께 사용, 이후 버튼 한 번으로 다시 연결) 서버로 보내지 않습니다. 클라이언트 ID 는 `site.config.json` 의 `googleClientId`.
- 데스크톱 런처·모바일 앱: 기기의 앱 데이터 폴더에 저장합니다. 앱을 지우면 세이브도 지워지니 먼저 "통합 세이브 내보내기"를 하세요.

## 모드

데스크톱 런처(1.5.0)와 모바일 앱(1.4.0)은 사용자가 만든 모드(데이터와 이미지만, 코드 불가)를 불러옵니다. 스포츠 게임 6종에서 구단·인물·스태프·리그 이름, 엠블럼, 화면 문구를 id로 바꿀 수 있습니다. 공개판에는 실제 이름·구단·엠블럼이 없으며 모드는 사용자가 넣는 것입니다. 웹사이트에서는 홈의 "모드" 칸에서 zip을 골라 그 브라우저에만 설치합니다(서버에 올라가지 않고 다른 사람·기기에는 보이지 않음; `web/runtime/mods.js`, `web/sw.js`). 직접 창단한 팀은 바뀌지 않습니다. 세이브에는 쓰인 모드의 id·버전이 기록되고, 그 모드 없이 열면 기본 데이터와 안내가 나옵니다. 형식·검사 규칙·템플릿 내보내기는 `docs/MODDING.md`. 검사: `node --test launcher-desktop/tests/mods.test.cjs`, `node tools/mods/test-hooks.mjs`, 웹: `node web/tests/mods.mjs <origin> <작업 폴더>`.

## 앱 설치

- 안드로이드: 릴리스의 `lucid-games-public-<버전>-android.apk`(정식 서명, 구글 플레이 미등록). "출처를 알 수 없는 앱" 설치를 허용한 뒤 설치합니다.
- iOS·iPadOS: 릴리스의 `lucid-games-public-<버전>-ios-unsigned.ipa` 는 서명이 없습니다. Sideloadly·AltStore 같은 사이드로딩 도구로 본인 애플 ID로 서명해 설치합니다(무료 애플 ID는 7일마다 다시 서명, 동시에 3개까지). 순서는 웹사이트 `/ios/` 페이지(`web/pages/ios.html`).
- 왕국의 세계·충돌하는 세계는 키보드와 마우스가 필요해 모바일 앱에서는 실행되지 않습니다.

## 세계관 고지

게임 속 진영·인물·세계관은 저작권자의 소설 시리즈 「신성 연대기」와 「마지막 기사단」을 원작으로 합니다. 그 밖의 설정은 다른 작품에서 모티브를 얻은 독자 설정이며, 다른 게임·영화·리그·구단·인물과 제휴하거나 승인받은 관계가 아닙니다.

## 라이선스

| 대상 | 라이선스 | 파일 |
| --- | --- | --- |
| 프로그램 코드(소스 코드, 빌드 스크립트, 설정, 테스트, 메뉴·버튼·메시지 같은 프로그램 화면 문구) | MIT | `LICENSE` |
| 게임 콘텐츠(그림·음악·영상·3D 모델, 게임 제목·로고, 세계관·이야기·등장인물·진영·이름·대사·설명 등 창작 텍스트) | All rights reserved. 개인적·비상업적 플레이와 빌드만 허용 | `CONTENT-LICENSE` |
| 제3자 소프트웨어·글꼴 | 각자의 라이선스 | `THIRD-PARTY-NOTICES.txt`, `THIRD-PARTY.spdx.json` |

`LICENSE` 는 MIT 원문 그대로이며(GitHub 가 MIT 로 인식), **MIT 는 프로그램 코드에만 적용됩니다.** 콘텐츠는 소스·데이터·번역 파일 안에 문자열이나 데이터 표로 들어 있어도 콘텐츠이며 MIT 가 적용되지 않습니다(`CONTENT-LICENSE` 0·1절). 코드를 가져다 쓸 때는 콘텐츠를 직접 만든 것으로 바꿔야 합니다. 세계관 고지(『신성 연대기』·『마지막 기사단』 원작)도 `CONTENT-LICENSE` 에 있습니다. 웹사이트 바닥글은 세 파일을 사이트에서 바로 보여 줍니다.

고지 파일은 `python3 tools/notices.py` 로 다시 만들고 `--check` 로 최신인지 확인합니다(`check.yml`). 자체 저작물은 SPDX 문서에 `MIT AND LicenseRef-Lucid-Games-Content` 로 선언됩니다.

### SPDX 헤더 정책

- 파일마다 헤더를 달 필요는 없습니다. 기본 규칙은 최상위 `LICENSE`(코드)와 `CONTENT-LICENSE`(콘텐츠)가 정합니다.
- 헤더를 달 때는 첫 주석 줄에 한 줄만 씁니다. 코드: `SPDX-License-Identifier: MIT`. 주로 콘텐츠를 담은 파일(인물·진영·세계관 데이터, 이야기 텍스트, 그 번역): `SPDX-License-Identifier: LicenseRef-Lucid-Games-Content`. 저작권 줄을 함께 쓸 때는 `SPDX-FileCopyrightText: 2026 Lucid Games`.
- 콘텐츠가 섞인 코드 파일에 `MIT` 헤더를 달지 않습니다(콘텐츠까지 MIT 로 읽힐 수 있음).
- 제3자 파일(`games/*/vendor/`, `*/licenses/`, 복사해 온 라이브러리)의 원래 헤더와 저작권 표시는 지우거나 바꾸지 않습니다. 새로 들여오면 라이선스 원문을 옆에 두고 `tools/notices.py` 를 다시 돌립니다.
- JSON 처럼 주석을 못 쓰는 파일은 헤더 없이 기본 규칙을 따릅니다. `package.json` 의 `license` 는 `MIT` 입니다.

## English summary

`site.config.json` is the only place that names the site address and the GitHub repository. Build the twelve game modules with `tools/pack-game.py`, the desktop launchers with `launcher-desktop/package.py`, the mobile launcher with Flutter, assemble release assets with `tools/release.py`, then build the site with `web/build.py` and deploy `web/dist` with `npx wrangler deploy`. `web/catalog.json` opens a game on the site; `repositoryPublished` and `releasesPublished` in `site.config.json` open the repository link and the release downloads once they exist. Download links and the launchers' module catalog come from `web/release-manifest.json`, which lists what the GitHub release holds (`tools/release.py --manifest web/release-manifest.json` writes it); `/play` uses the approved modules, which can be newer than the release. `build.py` stops if a download link names a file the manifest does not list.

Saves: by default only in the browser's storage on that device (lost when site data is cleared, a private window closes, or another browser or computer is used; closing a normal window does not delete them). Optional Google Drive sync (`drive.file` scope, token kept in the tab's sessionStorage for about an hour) writes one `<game>.lpsave.json` per game to a "Lucid Games Public" folder at the top of the account's My Drive, asks before loading a newer Drive save, warns before overwriting newer saves and keeps one backup per game in a `백업` subfolder for 7 days; files copied into that folder by hand are not visible to the site, use the import button. See `/saves/`. Android: release-signed APK. iOS: unsigned IPA, installed by sideloading (Sideloadly or AltStore, re-sign every 7 days with a free Apple ID); see `/ios/`.

Mods: the desktop (1.5.0) and mobile (1.4.0) launchers load user-made mods, data and images only, that rename clubs, people, staff and leagues by id, replace crests and change text in the six sports games (and factions, units and buildings in the two strategy games); never on teams the player created. On the website a visitor installs a mod zip in their own browser only, under Mods on the home page: it is checked there, kept in IndexedDB and never uploaded (`web/runtime/mods.js`, `web/sw.js`; test: `node web/tests/mods.mjs`). Saves record the mods used and fall back to stock data with a notice. Format and checks: `docs/MODDING.md`.

Licences: the MIT License in `LICENSE` (the unmodified MIT text) applies to the program code only; the game content (art, music, worlds, stories, characters, names and other creative text, also where it sits inside source or data files) is all rights reserved (`CONTENT-LICENSE`); third-party components keep their own licences (`THIRD-PARTY-NOTICES.txt`). SPDX headers are optional: `MIT` for code, `LicenseRef-Lucid-Games-Content` for content files, and third-party headers are never changed.

Settings, factions and characters come from the copyright holder's novel series *Chronica Divina* (신성 연대기) and *The Last Knights* (마지막 기사단); everything else is an independent setting inspired by genre conventions, with no affiliation with or endorsement by any other publisher, studio, league, club or person.
