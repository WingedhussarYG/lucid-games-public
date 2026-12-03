"""Verify public release identity, app sources, font notices and four platforms."""
import argparse
import hashlib
import json
import plistlib
import re
import struct
import subprocess
import sys
from pathlib import Path
from zipfile import ZipFile

HERE = Path(__file__).resolve().parent
APP_ID = 'games.lucidpublic.launcher'
LANGUAGES = {'ko','en','zh','ja','de','fr','es'}
PLATFORMS = {'windows-x64','linux-x64','macos-x64','macos-arm64'}

def verify_platform(archive, platform, prefix):
    if platform.startswith('macos'):
        app = 'Lucid Games Public.app/Contents/'
        plist = plistlib.loads(archive.read(app+'Info.plist'))
        assert plist['CFBundleIdentifier'] == APP_ID
        assert plist['CFBundleDisplayName'] == 'Lucid Games Public'
        assert plist['CFBundleShortVersionString']==json.loads((HERE/'app/package.json').read_text())['version']
        with archive.open(app+'MacOS/'+plist['CFBundleExecutable']) as executable:
            magic, arch = struct.unpack('<II',executable.read(8))
            assert magic==0xfeedfacf and arch=={'macos-x64':0x1000007,'macos-arm64':0x100000c}[platform]
        assert archive.read(app+'Resources/lucid.icns') == (HERE/'app/icons/launcher.icns').read_bytes()
    elif platform=='linux-x64':
        info=archive.getinfo('lucid-games-public');assert (info.external_attr>>16)&0o111
        with archive.open(info) as executable:
            header=executable.read(20);assert header[:5]==b'\x7fELF\x02' and struct.unpack_from('<H',header,18)[0]==62
        assert (APP_ID+'.desktop').encode() in archive.read('install-desktop-entry.sh')
    else:
        with archive.open('Lucid Games Public.exe') as executable:
            header=executable.read(64);assert header.startswith(b'MZ');offset=struct.unpack_from('<I',header,60)[0]
            executable.seek(offset);assert executable.read(6)==b'PE\0\0\x64\x86'
        assert archive.read('launcher.ico')==(HERE/'app/icons/launcher.ico').read_bytes()
    assert all('Lucid Game Launcher' not in n for n in archive.namelist())
    root=HERE.parent
    for name in ('LICENSE','CONTENT-LICENSE','THIRD-PARTY-NOTICES.txt'):
        assert archive.read('Lucid-Games-Public-'+name.replace('.txt','')+'.txt')==(root/name).read_bytes(), name
    assert b'MIT License' in archive.read('Lucid-Games-Public-LICENSE.txt')
    pkg=json.loads(archive.read(prefix+'package.json'));assert pkg['name']=='lucid-games-public' and pkg['productName']=='Lucid Games Public'
    dialogs=json.loads(archive.read(prefix+'dialogs.json'));assert set(dialogs)==LANGUAGES and all(dialogs.values())
    css=archive.read(prefix+'fonts/lucid.css');assert all(n in css for n in [b'lucid-noto-sans.woff2',b'lucid-noto-sans-sc.woff2'])
    assert b'SIL OPEN FONT LICENSE' in archive.read(prefix+'fonts/OFL.txt')
    assert b'href="shell.css"' in archive.read(prefix+'index.html') and b'fonts/lucid.css' in archive.read(prefix+'shell.css')
    assert b"edition!=='public'" in archive.read(prefix+'main.cjs')
    site=json.loads(archive.read(prefix+'site.json'));assert re.fullmatch(r'https://[a-z0-9.-]+',site['origin'])
    for n in archive.namelist():
        if n.startswith(prefix) and n.endswith(('.cjs','.html','.css','.json')):
            assert not re.search(rb'chatgpt\.site|workers\.dev/|Private developer', archive.read(n)) or n.endswith('site.json'), n
    expected={p.relative_to(HERE/'app').as_posix():p for p in (HERE/'app').rglob('*') if p.is_file() and p.suffix not in ['.icns','.ico'] and p.name!='site.json'}
    actual={n[len(prefix):] for n in archive.namelist() if n.startswith(prefix)}-{'locale-xx.seed','site.json'}
    assert actual==expected.keys()
    assert all(archive.read(prefix+n)==p.read_bytes() for n,p in expected.items())

parser=argparse.ArgumentParser(description=__doc__)
parser.add_argument('--packages',type=Path,required=True);
args=parser.parse_args()
manifest=json.loads((args.packages/'desktop-manifest.json').read_text());assert len(manifest['files'])==4 and {e['platform'] for e in manifest['files']}==PLATFORMS
for item in manifest['files']:
    package=args.packages/item['name'];assert package.stat().st_size==item['bytes']
    with package.open('rb') as stream:assert hashlib.file_digest(stream,'sha256').hexdigest()==item['sha256']
    with ZipFile(package) as archive:
        prefix='Lucid Games Public.app/Contents/Resources/app/' if item['platform'].startswith('macos') else 'resources/app/'
        assert len(set(archive.namelist()))==len(archive.namelist()) and archive.testzip() is None
        verify_platform(archive,item['platform'],prefix)
code="""const assert=require('node:assert/strict');const {validateItem,ORIGIN,games}=require(process.argv[1]);assert.equal(Object.keys(games).length,11);
for(const id of Object.keys(games)){const version='1.0.0-public.1';const item={edition:'public',id,version,kind:['world-of-realms','colliding-worlds'].includes(id)?'static':'portable',bytes:1,sha256:'a'.repeat(64),url:ORIGIN+'/x/'+id+'-'+version+'.lgm'};
assert.equal(validateItem(item).id,id);assert.throws(()=>validateItem({...item,edition:'private'}));assert.throws(()=>validateItem({...item,url:'https://example.org/'+id+'-'+version+'.lgm'}));assert.throws(()=>validateItem({...item,id:'galactic-realms'}));}"""
subprocess.run(['node','-e',code,str(HERE/'app/modules.cjs')],check=True)
print('Verified four OS archives, PNG/ICO/ICNS resources, OFL files, eleven public catalog IDs, private-edition and foreign-origin rejection.')
