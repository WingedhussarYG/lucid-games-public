# Lucid Games Public · Android / iOS 런처

Flutter 안정판 3.29.3(`.metadata` 에 기록), Dart 3.7 이상. Android 빌드에는 Android SDK 와 JDK 17, iOS 빌드에는 macOS·Xcode·CocoaPods 가 필요합니다.
앱 ID 는 Android·iOS 모두 `games.lucidpublic.launcher`, 표시 이름은 `Lucid Games Public` 입니다.

## 빌드

웹사이트 주소와 GitHub 저장소는 빌드할 때 넣습니다(`../site.config.json` 과 같은 값).

```sh
python3 tools/verify_ci_shell.py
flutter pub get --enforce-lockfile
flutter build apk --release \
  --dart-define=LUCID_PUBLIC_ORIGIN=https://your.site \
  --dart-define=LUCID_PUBLIC_REPOSITORY=owner/repo
```

서명 키를 지정하지 않으면 릴리스 APK 는 디버그 키로 서명됩니다(개인 시험용). 배포용은 키 저장소의 절대 경로와 자격 증명을 `LUCID_ANDROID_KEYSTORE`, `LUCID_ANDROID_STORE_PASSWORD`, `LUCID_ANDROID_KEY_ALIAS`, `LUCID_ANDROID_KEY_PASSWORD` 환경 변수로 넘깁니다. 키와 비밀번호는 저장소에 넣지 않습니다. 앱을 업데이트하려면 같은 서명 키가 계속 필요합니다.

iOS 는 `flutter build ios --release --no-codesign` 으로 서명 없는 앱을 만들 수 있고, 기기에 설치하려면 Mac 의 Xcode 에서 `ios/Runner.xcworkspace` 를 열어 개발 팀을 선택하거나, 서명 없는 IPA 를 개인 서명 도구로 서명해야 합니다. [Apple 기기 배포 안내](https://developer.apple.com/kr/documentation/xcode/distributing-your-app-to-registered-devices)

## 실행과 저장

게임 목록은 `<웹사이트>/launcher/catalog.json` 에서 받고, 게임 패키지는 웹사이트 또는 설정한 GitHub 릴리스에서 내려받아 SHA-256 을 확인한 뒤 앱 전용 폴더에 풉니다. 내려받은 뒤에는 오프라인으로 플레이합니다. 일반·샌드박스 진행은 따로 저장됩니다. 왕국의 세계와 충돌하는 세계는 키보드와 마우스가 필요해서(`web/catalog.json` 의 `"requires": "keyboard-mouse"`) 목록에 사유와 함께 보이기만 하고, 이 앱에서는 내려받거나 실행할 수 없습니다. 휴대폰·태블릿의 웹사이트에서도 같은 이유로 실행되지 않습니다. 이 두 게임의 세이브는 통합 세이브 파일에 그대로 담겨 옮겨집니다.

통합 세이브는 웹·데스크톱과 같은 `lucid-public-save` 버전 1 파일(`.lpsave.json`)입니다. 불러오기는 새 저장 폴더에 복원을 마친 뒤 전환합니다. 앱을 지우기 전에 통합 파일을 앱 밖에 보관하세요. 로그인이나 계정 연결은 없습니다.

구단 게임 5종(터치라인·더그아웃·그리드아이언·피트·e-챔피언)은 같은 기기의 스포츠 엠파이어 세이브(같은 모드)에서 그 게임·그 모드 앞으로 발행된 대기 중 모기업 지원만 읽기 전용으로 받습니다(1.4.1부터, `lib/support.dart`, 웹·데스크톱과 같은 `env.PARENT_SUPPORT` 통로). 스포츠 엠파이어 세이브가 없으면 그 기능은 보이지 않습니다.
