"""Package the cross-platform Electron launcher using pinned upstream runtime ZIPs."""
import argparse
from concurrent.futures import ThreadPoolExecutor
import hashlib
import json
import os
from pathlib import Path
import plistlib
import shutil
import tempfile
import zipfile
from windows_icon import brand_executable
import re

BASE=Path(__file__).resolve().parent
VERSION=json.loads((BASE/'app/package.json').read_text())['version']
LOCK=json.loads((BASE/'runtime-lock.json').read_text())
SLUG='lucid-games-public'
APP_ID='games.lucidpublic.launcher'

def site():
    """Website address and repository for this build: environment first, then ../site.config.json."""
    cfg=json.loads((BASE.parent/'site.config.json').read_text())
    origin=os.environ.get('LUCID_PUBLIC_ORIGIN') or cfg['siteOrigin'];repo=os.environ.get('LUCID_PUBLIC_REPOSITORY') or cfg['repository']
    if not re.fullmatch(r'https://[a-z0-9.-]+',origin.rstrip('/')):raise ValueError('siteOrigin must be an https origin')
    return json.dumps({'origin':origin.rstrip('/'),'repository':repo if repo!='OWNER/REPOSITORY' else ''},indent=2)+'\n'
SITE=site()
ARCHS={'win32-x64':'windows-x64','linux-x64':'linux-x64','darwin-x64':'macos-x64','darwin-arm64':'macos-arm64'}

def sha(path):
    with path.open('rb') as stream:return hashlib.file_digest(stream,'sha256').hexdigest()

def write_asset(archive, name, *, data=None, path=None):
    entry = zipfile.ZipInfo(name, (2026, 11, 28, 0, 0, 0))
    entry.create_system = 3
    entry.external_attr = 0o100644 << 16
    entry.compress_type = zipfile.ZIP_DEFLATED
    entry._compresslevel = 5
    if path is None:
        archive.writestr(entry, data)
    else:
        with path.open('rb') as src, archive.open(entry, 'w') as dest:
            shutil.copyfileobj(src, dest, 1024 * 1024)

def package(runtime,cache,out):
    arch=runtime['arch']
    source=cache/runtime['file']
    if not source.exists() or source.stat().st_size!=runtime['bytes'] or sha(source)!=runtime['sha256']:
        raise ValueError(f"Missing or mismatched runtime. Provide {runtime['file']} from the pinned Electron SDK and verify runtime-lock.json.")
    mac=arch.startswith('darwin')
    out.mkdir(exist_ok=True,parents=True)
    filename=f'{SLUG}-{VERSION}-{ARCHS[arch]}.zip'
    with tempfile.NamedTemporaryFile(dir=out,delete=False) as fp: temp=Path(fp.name)
    try:
        with zipfile.ZipFile(source) as src, zipfile.ZipFile(temp,'w',zipfile.ZIP_DEFLATED,compresslevel=5) as dest:
            for info in src.infolist():
                if info.is_dir() or info.filename.endswith('/default_app.asar'):continue
                name=info.filename
                if mac and name.startswith('Electron.app/'):name='Lucid Games Public.app/'+name[len('Electron.app/'):]
                if name=='electron.exe':name='Lucid Games Public.exe'
                if name=='electron':name=SLUG
                zi=zipfile.ZipInfo(name,info.date_time)
                zi.create_system=info.create_system;zi.external_attr=info.external_attr;zi.compress_type=zipfile.ZIP_DEFLATED;zi._compresslevel=5
                if mac and info.filename=='Electron.app/Contents/Info.plist':
                    p=plistlib.loads(src.read(info))
                    p.update(CFBundleName='Lucid Games Public',CFBundleDisplayName='Lucid Games Public',CFBundleIdentifier=APP_ID,CFBundleVersion='5',CFBundleShortVersionString=VERSION,CFBundleIconFile='lucid.icns',LSApplicationCategoryType='public.app-category.games')
                    p.pop('ElectronAsarIntegrity',None)
                    dest.writestr(zi,plistlib.dumps(p))
                elif arch=='win32-x64' and info.filename=='electron.exe':
                    with src.open(info) as a, dest.open(zi,'w') as b:
                        brand_executable(a,b,BASE/'app/icons/launcher.ico')
                else:
                    with src.open(info) as a, dest.open(zi,'w') as b:shutil.copyfileobj(a,b,2**20)
            prefix='Lucid Games Public.app/Contents/Resources/' if mac else 'resources/'
            if mac:write_asset(dest, prefix+'lucid.icns', path=BASE/'app/icons/launcher.icns')
            for file in sorted((BASE/'app').rglob('*')):
                if file.is_file() and file.suffix not in ['.icns','.ico'] and file.name!='site.json':write_asset(dest, prefix+'app/'+file.relative_to(BASE/'app').as_posix(), path=file)
            write_asset(dest, prefix+'app/site.json', data=SITE)
            if arch.startswith('win32'):write_asset(dest, 'launcher.ico', path=BASE/'app/icons/launcher.ico')
            if arch=='linux-x64':
                desktop=zipfile.ZipInfo('install-desktop-entry.sh')
                desktop.create_system=3;desktop.external_attr=0o100755<<16
                dest.writestr(desktop,'''#!/bin/sh
set -eu
here=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)
dir="${XDG_DATA_HOME:-$HOME/.local/share}/applications"
mkdir -p "$dir"
case "$here" in *'%'*|*'"'*|*'\\'*|*'`'*|*'$'*) echo 'Unsupported path for system menu entry'; exit 1;; esac
cat > "$dir/games.lucidpublic.launcher.desktop" <<EOF
[Desktop Entry]
Type=Application
Name=Lucid Games Public
Categories=Game;
Exec="$here/lucid-games-public"
Icon=$here/resources/app/icons/launcher-256.png
Terminal=false
EOF
''')
            write_asset(dest, prefix+'app/locale-xx.seed', data=b'')
            # Electron's own LICENSE and LICENSES.chromium.html stay at the top; the launcher's terms sit beside them.
            for name in ('LICENSE','CONTENT-LICENSE','THIRD-PARTY-NOTICES.txt'):
                write_asset(dest, 'Lucid-Games-Public-'+name.replace('.txt','')+'.txt', path=BASE.parent/name)
            write_asset(dest, 'README.txt', data='Lucid Games Public '+VERSION+'\n\nExtract the entire ZIP, then open the launcher. Use Download in the launcher for each game you want to play. Once downloaded, that game and its saves work offline.\nWindows: Lucid Games Public.exe\nLinux: ./lucid-games-public\nmacOS: Lucid Games Public.app (choose Apple Silicon or Intel for your Mac)\n\nSaved games are retained separately from executable files. Back up all games with Export saves. Import the file on the website or on another device.\n\nProgram code: MIT License (Lucid-Games-Public-LICENSE.txt). Game content: all rights reserved (Lucid-Games-Public-CONTENT-LICENSE.txt). Electron and Chromium: LICENSE and LICENSES.chromium.html.\n\nWindows binaries are not Authenticode-signed by the publisher. macOS packages are neither Developer ID signed nor notarized.\n')
        with zipfile.ZipFile(temp) as z:
            if z.testzip() is not None:raise ValueError('Package integrity error')
            prefix='Lucid Games Public.app/Contents/Resources/app/' if mac else 'resources/app/'
            pkg=json.loads(z.read(prefix+'package.json'))
            assert prefix+pkg['main'] in z.namelist()
            if mac:
                assert len([i for i in z.infolist() if (i.external_attr>>16)&0o170000==0o120000])>4
            executable='Lucid Games Public.app/Contents/MacOS/Electron' if mac else 'Lucid Games Public.exe' if arch.startswith('win') else SLUG
            with z.open(executable) as f:magic=f.read(4)
            assert magic in [b'\x7fELF',b'\xcf\xfa\xed\xfe'] or magic.startswith(b'MZ')
        final=out/filename
        os.chmod(temp,0o644);os.replace(temp,final)
        return {'platform':ARCHS[arch],'name':filename,'bytes':final.stat().st_size,'sha256':sha(final)}
    finally:temp.unlink(missing_ok=True)
if __name__=='__main__':
    parser=argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--runtimes',type=Path,required=True)
    parser.add_argument('--output',type=Path,required=True)
    parser.add_argument('--jobs',type=int,default=2)
    args=parser.parse_args()
    with ThreadPoolExecutor(max_workers=args.jobs) as pool:
        results=list(pool.map(lambda r:package(r,args.runtimes,args.output),LOCK['archives']))
    (args.output/'desktop-manifest.json').write_text(json.dumps({'version':VERSION,'files':results},indent=2)+'\n')
    for item in results:print(item,flush=True)
