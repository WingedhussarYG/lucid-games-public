"""Native macOS app layout and checks, without a shell-script main executable."""
from pathlib import PurePosixPath
import json, plistlib, posixpath, stat, struct, zipfile

TARGETS={'macOS-arm64':('darwin-arm64','arm64',0x0100000c),'macOS-x64':('darwin-x64','x86_64',0x01000007)}

def bundle_plist(name,data,config):
 value=plistlib.loads(data)
 if name=='Electron.app/Contents/Info.plist':
  value.update(CFBundleName=config['title'],CFBundleDisplayName=config['title'],
   CFBundleIdentifier='local.lucidgames.'+config['slug'],CFBundleVersion=str(config['webSourceVersion']),
   CFBundleShortVersionString=config['version'],LSApplicationCategoryType='public.app-category.games')
  value.pop('ElectronAsarIntegrity',None)
 elif '/Electron Helper' in name:
  suffix=value.get('CFBundleIdentifier','com.github.Electron.helper').replace('com.github.Electron','')
  value['CFBundleIdentifier']='local.lucidgames.'+config['slug']+suffix
 return plistlib.dumps(value)

def diagnostic(slug,platform):
 arch=TARGETS[platform][1]
 return '''#!/bin/sh
# Collect diagnostics and request a normal LaunchServices launch. No security settings are changed.
ROOT=$(CDPATH= cd "$(dirname "$0")" && pwd) || exit 1
APP="$ROOT/'''+slug+'''.app"
LOG_DIR="$HOME/Lucid Games/'''+slug+'''"
mkdir -p "$LOG_DIR" || exit 1
LOG="$LOG_DIR/desktop-launcher.log"
{
 /bin/date
 /usr/bin/sw_vers
 /usr/bin/uname -m
 /usr/bin/file "$APP/Contents/MacOS/Electron"
 /usr/bin/codesign --verify --deep --strict --verbose=2 "$APP"
 /usr/sbin/spctl --assess --type execute --verbose=4 "$APP"
} >> "$LOG" 2>&1
VERSION=$(/usr/bin/sw_vers -productVersion)
MAJOR=${VERSION%%.*}
if [ "$MAJOR" -lt 13 ]; then
 printf 'macOS 13 or later is required. Current: %s\\n' "$VERSION" | /usr/bin/tee -a "$LOG"
 exit 1
fi
ACTUAL=$(/usr/bin/uname -m)
# sysctl detects Apple Silicon even if Terminal is running through Rosetta.
if [ "$(/usr/sbin/sysctl -n hw.optional.arm64 2>/dev/null)" = 1 ]; then ACTUAL=arm64; fi
if [ "$ACTUAL" != "'''+arch+'''" ]; then
 printf 'This ZIP is for '''+arch+'''. Download the package for %s.\\n' "$ACTUAL" | /usr/bin/tee -a "$LOG"
 exit 1
fi
/usr/bin/open "$APP" --args "$@" >> "$LOG" 2>&1
STATUS=$?
printf 'Launch request exit code: %s\\nDiagnostic log: %s\\n' "$STATUS" "$LOG" | /usr/bin/tee -a "$LOG"
printf 'If no window appears, include this log and desktop-startup.log in your report.\\n'
exit "$STATUS"
'''

def validate_macos_zip(filename,slug,platform):
 expected_cpu=TARGETS[platform][2]
 with zipfile.ZipFile(filename) as z:
  all_names=set(z.namelist());plists=[n for n in all_names if n.endswith('/'+slug+'.app/Contents/Info.plist')]
  assert len(plists)==1,'Exactly one native app is required'
  info_name=plists[0];contents=info_name[:-len('Info.plist')];app=contents[:-len('Contents/')]
  info=plistlib.loads(z.read(info_name));exe=contents+'MacOS/'+info['CFBundleExecutable']
  assert exe in all_names,'CFBundleExecutable target is missing'
  code=z.read(exe)
  assert code[:4]==bytes.fromhex('cffaedfe'),'CFBundleExecutable must be native Mach-O, not a script'
  assert struct.unpack_from('<I',code,4)[0]==expected_cpu,'Main executable CPU mismatch'
  assert (z.getinfo(exe).external_attr>>16)&0o111,'Main executable lacks execution permissions'
  assert info['NSPrincipalClass']=='AtomApplication' and info['NSMainNibFile']=='MainMenu','Electron native app metadata is missing'
  assert any(n.startswith(contents) and n.endswith('/Resources/MainMenu.nib') for n in all_names),'MainMenu resource missing'
  assert info['LSMinimumSystemVersion']=='13.0'
  assert info['CFBundleIdentifier']=='local.lucidgames.'+slug
  assert not any('/Resources/runtime/' in n or n.endswith('/MacOS/Play') for n in all_names),'Nested shell launcher remains'
  game=contents+'Resources/app/'
  package=json.loads(z.read(game+'package.json'))
  assert game+package['main'] in all_names and game+'server.mjs' in all_names
  assert json.loads(z.read(game+'config.json'))['slug']==slug
  link_map={e.filename:z.read(e).decode() for e in z.infolist() if stat.S_ISLNK(e.external_attr>>16)}
  def resolve_link(target):
   for _ in range(40):
    parts=target.split('/');found=False
    for i in range(1,len(parts)+1):
     first='/'.join(parts[:i])
     if first in link_map:
      target=posixpath.normpath(posixpath.join(posixpath.dirname(first),link_map[first],*parts[i:]));found=True;break
    if not found:return target
   raise AssertionError('Framework symlink loop')
  macho=0;links=0
  for entry in z.infolist():
   mode=entry.external_attr>>16
   if stat.S_ISLNK(mode):
    link=z.read(entry).decode();target=posixpath.normpath(posixpath.join(posixpath.dirname(entry.filename),link))
    assert not PurePosixPath(link).is_absolute() and target.startswith(app),'Symlink escapes app'
    target=resolve_link(target)
    assert target.startswith(app) and (target in all_names or any(n.startswith(target+'/') for n in all_names)),'Broken framework symlink: '+entry.filename
    links+=1
   elif entry.filename.startswith(app):
    with z.open(entry) as f:header=f.read(8)
    if header[:4]==bytes.fromhex('cffaedfe'):
     assert struct.unpack_from('<I',header,4)[0]==expected_cpu,'Nested binary CPU mismatch: '+entry.filename
     macho+=1
  assert macho>=10 and links>0,'Incomplete Electron framework'
  return {'game':slug,'platform':platform,'passed':True,'nativeMainExecutable':True,'machoFiles':macho,'frameworkSymlinks':links,'macOSExecutionTested':False,'developerIDNotarized':False}

if __name__=='__main__':
 import argparse
 p=argparse.ArgumentParser();p.add_argument('zip');p.add_argument('slug');p.add_argument('platform',choices=TARGETS);a=p.parse_args()
 print(json.dumps(validate_macos_zip(a.zip,a.slug,a.platform)))
