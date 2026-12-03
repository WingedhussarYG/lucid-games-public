#!/usr/bin/env bash
set -euo pipefail
if [[ -z "${CERTIFICATE_B64:-}" && -z "${PROFILE_B64:-}" ]]; then
  echo 'Apple signing credentials are not configured. Device code compiled without an installable IPA.' >> "$GITHUB_STEP_SUMMARY"
  echo 'signed=false' >> "$GITHUB_OUTPUT"
  exit 0
fi
: "${CERTIFICATE_B64:?Missing Apple certificate}" "${PROFILE_B64:?Missing provisioning profile}"
umask 077
tmp=$(mktemp -d "$RUNNER_TEMP/lucid-sign.XXXXXX")
chain="$tmp/sign.keychain-db"
keypass=$(openssl rand -hex 32)
old_chain=$(security default-keychain -d user | sed 's/^[[:space:]]*"//;s/"$//')
cleanup() {
  security default-keychain -d user -s "$old_chain" || true
  security delete-keychain "$chain" || true
  rm -rf "$tmp"
}
trap cleanup EXIT
printf '%s' "$CERTIFICATE_B64" | base64 -D > "$tmp/cert.p12"
printf '%s' "$PROFILE_B64" | base64 -D > "$tmp/profile.mobileprovision"
security cms -D -i "$tmp/profile.mobileprovision" > "$tmp/profile.plist"
uuid=$(/usr/libexec/PlistBuddy -c 'Print UUID' "$tmp/profile.plist")
team=$(/usr/libexec/PlistBuddy -c 'Print TeamIdentifier:0' "$tmp/profile.plist")
mkdir -p "$HOME/Library/MobileDevice/Provisioning Profiles"
cp "$tmp/profile.mobileprovision" "$HOME/Library/MobileDevice/Provisioning Profiles/$uuid.mobileprovision"
security create-keychain -p "$keypass" "$chain"
security set-keychain-settings -lut 3600 "$chain"
security unlock-keychain -p "$keypass" "$chain"
security import "$tmp/cert.p12" -k "$chain" -P "${P12_PASSWORD:-}" -T /usr/bin/codesign
security list-keychains -d user -s "$chain" "$old_chain"
security default-keychain -d user -s "$chain"
security set-key-partition-list -S apple-tool:,apple:,codesign: -s -k "$keypass" "$chain" >/dev/null
python3 - "$tmp/profile.plist" "$tmp/Export.plist" "$team" <<'PY'
import datetime, plistlib, sys
src, dest, team = sys.argv[1:]
p = plistlib.load(open(src,'rb'))
if p['ExpirationDate'] <= datetime.datetime.utcnow() or not p.get('ProvisionedDevices'):
    sys.exit('A current profile for registered devices is required')
bundle='games.lucidpublic.launcher'
ent=p['Entitlements']
from fnmatch import fnmatchcase
if not fnmatchcase(bundle,ent['application-identifier'].split('.',1)[1]):
    sys.exit('The provisioning profile does not cover '+bundle)
development=bool(ent.get('get-task-allow'))
plistlib.dump(dict(method='debugging' if development else 'release-testing',signingStyle='manual',
                   teamID=team,provisioningProfiles={bundle:p['UUID']}),open(dest,'wb'))
PY
ruby -rxcodeproj - "$team" "$uuid" "$tmp/profile.plist" <<'RUBY'
team,uuid,profile=ARGV
development=IO.popen(['/usr/libexec/PlistBuddy','-c','Print Entitlements:get-task-allow',profile], &:read).strip=='true'
project=Xcodeproj::Project.open('ios/Runner.xcodeproj')
target=project.targets.find { |t| t.name=='Runner' }
target.build_configurations.each do |config|
  config.build_settings['DEVELOPMENT_TEAM']=team
  config.build_settings['CODE_SIGN_STYLE']='Manual'
  config.build_settings['CODE_SIGN_IDENTITY']=development ? 'Apple Development' : 'Apple Distribution'
  config.build_settings['PROVISIONING_PROFILE_SPECIFIER']=uuid
end
project.save
RUBY
flutter build ipa --release --export-options-plist="$tmp/Export.plist"
mkdir -p dist
cp build/ios/ipa/*.ipa dist/lucid-games-public-ios.ipa
unzip -q dist/lucid-games-public-ios.ipa -d "$tmp/unpacked"
codesign --verify --deep --strict "$tmp/unpacked"/Payload/*.app
python3 tools/verify_ci_shell.py dist/lucid-games-public-ios.ipa
echo 'signed=true' >> "$GITHUB_OUTPUT"
