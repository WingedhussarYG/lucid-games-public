#!/usr/bin/env python3
"""Package dedicated-window games for Windows/Linux x64 and macOS Universal."""
from pathlib import Path,PurePosixPath
import argparse,hashlib,json,os,plistlib,stat,subprocess,tempfile,zipfile,shutil
from electron_runtime import archive,LOCK,sha
from macos_bundle import bundle_plist,diagnostic,validate_macos_zip
HERE=Path(__file__).resolve().parent;PROJECT=HERE.parent
CONFIG=json.loads((HERE/'config.json').read_text())
PLATFORMS={'Linux-x64':['linux-x64'],'Windows-x64':['win32-x64'],'macOS-arm64':['darwin-arm64'],'macOS-x64':['darwin-x64']}
LABELS={'Linux-x64':'Linux x64','Windows-x64':'Windows x64','macOS-arm64':'macOS · Apple Silicon (M 시리즈)','macOS-x64':'macOS · Intel'}
def readme(platform):
 return f'''{CONFIG['title']} · 독립 창 데스크톱판 {CONFIG['version']}-{CONFIG['releaseTag']}

ZIP 전체를 새 폴더에 풉니다. ZIP 내부에서 바로 실행하지 마십시오.
Windows: {CONFIG['slug']}.exe / Linux: ./{CONFIG['slug']} / macOS: {CONFIG['slug']}.app
전용 게임 창이 열리면 일반 또는 개발자 샌드박스를 선택합니다. 샌드박스 차이를 확인해야 시작됩니다.
Electron {LOCK['electron']} 실행 환경을 포함하므로 Node·Electron·별도 브라우저 설치가 필요하지 않습니다.
지원 묶음: {LABELS[platform]}. Linux에는 운영체제의 GTK/NSS/오디오 등 기본 데스크톱 라이브러리가 필요합니다.
Linux 실행 권한이 사라졌다면 chmod +x {CONFIG['slug']} chrome-sandbox 로 복구하십시오.
OS의 사용자 네임스페이스/Chromium 샌드박스를 사용할 수 있어야 합니다. 배포 실행기는 샌드박스를 끄지 않습니다.
macOS 13 Ventura 이상이 필요합니다. Apple M 시리즈는 macOS-arm64, Intel Mac은 macOS-x64 ZIP을 선택하십시오. 이 Mac에 관하여에서 칩을 확인할 수 있습니다.
Windows 배포 서명·macOS Developer ID 서명/공증은 포함하지 않습니다. macOS는 공식 런타임의 네이티브 실행 파일을 그대로 포함합니다. 모든 OS 버전의 호환성을 보증하지 않습니다.
macOS 앱의 주 실행 파일은 네이티브 Mach-O이며 셸 스크립트나 중첩된 다른 앱을 경유하지 않습니다.
창이 뜨지 않을 때: Windows는 Start-Windows.cmd, Linux는 Start-Linux.sh, macOS는 Start-macOS.command를 실행해 원인 안내를 확인하십시오.
그래픽 드라이버 문제는 같은 실행기에 --safe-graphics 인수를 전달해 확인할 수 있습니다. 보안 샌드박스는 유지합니다.
실행 기록은 아래 게임 저장 폴더의 desktop-startup.log 및 desktop-launcher.log에 기록됩니다.
macOS 보안 경고가 뜨면 시스템 설정의 개인정보 보호 및 보안에서 본인이 다운로드한 앱인지 확인하십시오. 실행기는 보안 검사를 자동으로 해제하지 않습니다.

저장 위치는 이전 패키지와 동일합니다.
Windows: %USERPROFILE%\\Lucid Games\\{CONFIG['slug']}\\
macOS/Linux: ~/Lucid Games/{CONFIG['slug']}/
일반 player/ · 샌드박스 sandbox/. 각 모드에 saves.sqlite, objects, preferences.json, backups를 보관합니다.
업데이트할 때 프로그램 ZIP을 새 폴더에 풀면 기존 진행을 계속 사용합니다. 저장 폴더는 삭제하지 마십시오.
게임 내 저장 완료를 확인하고 창을 닫으면 전송 중인 저장·설정 저장과 서버 백업을 마친 뒤 종료합니다.
같은 게임을 다시 실행하면 기존 창으로 전환합니다. 수동 백업은 게임을 종료하고 해당 모드 폴더 전체를 복사합니다.

통합 세이브: 공개판 웹·런처에서 내려받은 .lpsave.json 통합 세이브 파일 → 이 앱 시작 화면의 통합 세이브 불러오기.
게임·버전·모드·슬롯과 파일 손상을 검사하고, 기존 진행은 백업 후 대체합니다. 웹과 자동 동기화되지 않습니다.
이 패키지는 로컬 싱글플레이입니다. 온라인 연결·PvP는 오프라인에서 사용할 수 없습니다.

샌드박스 차이:
'''+''.join('- '+v+'\n' for v in CONFIG['sandboxNotice'])+'''
검증: PACKAGE-MANIFEST.json의 모든 파일 SHA-256·실행 권한·심볼릭 링크와 ZIP CRC를 검사했습니다.
Linux Electron의 독립 창·저장·종료 통합 검사는 배포 소스의 검증 기록을 확인하십시오.
Windows/macOS 실기기 플레이와 서명·공증은 이번 검사에 포함되지 않습니다.
제작 원본·프롬프트·소스는 별도 개발 인수인계 ZIP에 있습니다. 라이선스는 Electron-LICENSE, LICENSES.chromium.html,
Game-Credits 및 각 실행 환경에 포함된 문서를 확인하십시오.
'''
def package(cache,out,platform):
 build=PROJECT/'portable-build';info=json.loads((build/'build-info.json').read_text())
 current=json.loads(subprocess.check_output(['node',str(HERE/'source-fingerprint.mjs')],cwd=PROJECT))
 if info['fingerprint']!=current['fingerprint']:raise ValueError('Desktop build is stale; rebuild shared source first.')
 slug=CONFIG['slug'];release=CONFIG['version']+'-'+CONFIG['releaseTag'];name=f'{slug}-Desktop-{platform}-{release}.zip'
 out.mkdir(parents=True,exist_ok=True);target=out/name;prefix=slug+'-'+platform+'/'
 mac=platform.startswith('macOS-');appbase=prefix+(slug+'.app/Contents/Resources/app/' if mac else 'resources/app/')
 records=[];written=set()
 with tempfile.NamedTemporaryFile(dir=out,suffix='.zip',delete=False) as temp:temporary=Path(temp.name)
 try:
  with zipfile.ZipFile(temporary,'w',zipfile.ZIP_DEFLATED,compresslevel=6,allowZip64=True) as z:
   def put(name,data,mode=0o100644,stored=False):
    assert name not in written,name;written.add(name)
    zi=zipfile.ZipInfo(name,(2026,11,4,0,0,0));zi.create_system=3;zi.external_attr=mode<<16;zi.compress_type=zipfile.ZIP_STORED if stored else zipfile.ZIP_DEFLATED
    h=hashlib.sha256();size=0
    if isinstance(data,Path):
     with data.open('rb') as src,z.open(zi,'w') as dst:
      for b in iter(lambda:src.read(1024*1024),b''):h.update(b);size+=len(b);dst.write(b)
    elif hasattr(data,'read'):
     with z.open(zi,'w') as dst:
      for b in iter(lambda:data.read(1024*1024),b''):h.update(b);size+=len(b);dst.write(b)
    else:
     if isinstance(data,str):data=data.encode()
     h.update(data);size=len(data);z.writestr(zi,data)
    rec={'path':name[len(prefix):],'bytes':size,'sha256':h.hexdigest(),'executable':bool(mode&0o111)}
    if stat.S_ISLNK(mode):rec['symlink']=data.decode() if isinstance(data,bytes) else data
    records.append(rec)
   for arch in PLATFORMS[platform]:
    source=archive(cache,arch)
    with zipfile.ZipFile(source) as runtime:
     for entry in runtime.infolist():
      if entry.is_dir():continue
      rp=PurePosixPath(entry.filename)
      if rp.is_absolute() or '..' in rp.parts:raise ValueError('Invalid runtime path')
      if entry.filename in ('Electron.app/Contents/Resources/default_app.asar','resources/default_app.asar'):continue
      dest=prefix+(slug+'.app/'+entry.filename[len('Electron.app/'):] if mac and entry.filename.startswith('Electron.app/') else entry.filename)
      if not mac and entry.filename in ['electron','electron.exe']:dest=prefix+slug+('.exe' if arch=='win32-x64' else '')
      if entry.filename=='LICENSE':dest=prefix+'Electron-LICENSE.txt'
      if mac and entry.filename.startswith('Electron.app/') and entry.filename.endswith('/Info.plist'):
       put(dest,bundle_plist(entry.filename,runtime.read(entry),CONFIG));continue
      mode=entry.external_attr>>16
      mode=(0o120777 if stat.S_ISLNK(mode) else 0o100755 if mode&0o111 or entry.filename in ['electron','electron.exe'] else 0o100644)
      if stat.S_ISLNK(mode):
       link=runtime.read(entry);assert not PurePosixPath(link.decode()).is_absolute();put(dest,link,mode)
      else:
       with runtime.open(entry) as stream:put(dest,stream,mode)
   for f in sorted(build.rglob('*')):
    relative=f.relative_to(build)
    if not f.is_file() or relative.parts[0] in ('.compressed-www','bundle-inputs.json','build-info.json'):continue
    if relative.parts[0]=='www':
     packed=build/'.compressed-www'/Path(*relative.parts[1:])
     packed=packed.with_name(packed.name+'.br')
     if packed.is_file():
      put(appbase+relative.as_posix()+'.br',packed,stored=True)
      continue
    put(appbase+relative.as_posix(),f,0o100755 if f.stat().st_mode&0o111 else 0o100644)
   for license_file in sorted((HERE/'licenses').rglob('*')):
    if license_file.is_file():
     put(prefix+'Game-Credits/dependencies/'+license_file.relative_to(HERE/'licenses').as_posix(),license_file)
   put(prefix+'README.ko.txt',readme(platform))
   for base in [PROJECT,PROJECT/'public',PROJECT/'docs']:
    if base.exists():
     for f in base.iterdir():
      if f.is_file() and any(k in f.name.lower() for k in ['license','credit','attribution']):put(prefix+'Game-Credits/'+base.name+'-'+f.name,f)
   if mac:
    put(prefix+'Start-macOS.command',diagnostic(slug,platform),0o100755)
   elif platform=='Windows-x64':
    put(prefix+'Start-Windows.cmd',('@echo off\r\nsetlocal\r\nset "ELECTRON_RUN_AS_NODE="\r\nset "NODE_OPTIONS="\r\nset "NODE_PATH="\r\nset "GAME_LOG_DIR=%USERPROFILE%\\Lucid Games\\'+slug+'"\r\nif not exist "%GAME_LOG_DIR%" mkdir "%GAME_LOG_DIR%"\r\n"%~dp0'+slug+'.exe" %* >> "%GAME_LOG_DIR%\\desktop-launcher.log" 2>&1\r\nif errorlevel 1 (\r\n echo Game startup failed. See "%GAME_LOG_DIR%\\desktop-launcher.log"\r\n pause\r\n)\r\n').encode())
   else:
    put(prefix+'Start-Linux.sh','#!/bin/sh\nunset ELECTRON_RUN_AS_NODE NODE_OPTIONS NODE_PATH\nROOT=$(CDPATH= cd -- "$(dirname -- "$0")" && pwd)\nLOG_DIR="$HOME/Lucid Games/'+slug+'"\nmkdir -p "$LOG_DIR" || exit 1\n"$ROOT/'+slug+'" "$@" >> "$LOG_DIR/desktop-launcher.log" 2>&1\nSTATUS=$?\n[ "$STATUS" -eq 0 ] || printf \'Game startup failed (%s). See %s/desktop-launcher.log\\n\' "$STATUS" "$LOG_DIR" >&2\nexit "$STATUS"\n',0o100755)
   manifest={'game':slug,'version':release,'platform':platform,'shell':'electron','electron':LOCK['electron'],'node':'24.22.2','sourceFingerprint':info['fingerprint'],'sourceBaseCommit':CONFIG['sourceBaseCommit'],'webSourceVersion':CONFIG['webSourceVersion'],'files':records}
   z.writestr(prefix+'PACKAGE-MANIFEST.json',json.dumps(manifest,ensure_ascii=False,indent=2)+'\n')
  with zipfile.ZipFile(temporary) as z:
   assert z.testzip() is None
   for rec in records:
    entry=z.getinfo(prefix+rec['path']);h=hashlib.sha256();size=0
    with z.open(entry) as f:
     for chunk in iter(lambda:f.read(1024*1024),b''):h.update(chunk);size+=len(chunk)
    assert size==rec['bytes'] and h.hexdigest()==rec['sha256'],rec['path']
    assert bool((entry.external_attr>>16)&0o111)==rec['executable'],rec['path']
    if 'symlink' in rec:assert stat.S_ISLNK(entry.external_attr>>16) and z.read(entry).decode()==rec['symlink']
  if mac:
   verification=validate_macos_zip(temporary,slug,platform)
   (out/(platform+'-verification.json')).write_text(json.dumps(verification,indent=2)+'\n')
  os.replace(temporary,target)
 finally:temporary.unlink(missing_ok=True)
 parts=[]
 with target.open('rb') as f:
  for chunk in iter(lambda:f.read(8*1024*1024),b''):
   h=hashlib.sha256(chunk).hexdigest();parts.append({'key':'portable/releases/'+h,'bytes':len(chunk),'sha256':h})
 return {'name':name,'label':LABELS[platform],'bytes':target.stat().st_size,'sha256':sha(target),'parts':parts}
if __name__=='__main__':
 parser=argparse.ArgumentParser();parser.add_argument('--runtimes',type=Path,default=HERE/'.electron-cache');parser.add_argument('--output',type=Path,default=PROJECT/'desktop-releases');parser.add_argument('--platform',action='append',choices=list(PLATFORMS));args=parser.parse_args()
 files=[]
 for platform in args.platform or PLATFORMS:
  result=package(args.runtimes,args.output,platform);files.append(result);print(json.dumps({k:v for k,v in result.items() if k!='parts'}),flush=True)
 info=json.loads((PROJECT/'portable-build/build-info.json').read_text())
 catalog={'version':CONFIG['version']+'-'+CONFIG['releaseTag'],'desktopShell':'electron','electronVersion':LOCK['electron'],'sourceFingerprint':info['fingerprint'],'sourceBaseCommit':CONFIG['sourceBaseCommit'],'webSourceVersion':CONFIG['webSourceVersion'],'files':files}
 (PROJECT/'lib/portable-releases.json').write_text(json.dumps(catalog,ensure_ascii=False,indent=2)+'\n')
