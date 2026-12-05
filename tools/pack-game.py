"""Build a public LGM from its game source, including only built game files.

  python3 tools/pack-game.py <game> <output folder>
  python3 tools/pack-game.py <game> <output folder> --build <portable-build folder>   # pack an already built folder (tests)
"""
from pathlib import Path
import argparse,gzip,hashlib,json,os,shutil,struct,subprocess,tempfile

root=Path(__file__).resolve().parents[1]
# what a portable module carries: these files at the top, and these folders
# (migrate-private.mjs and migrate/ convert saves from the previous edition; see notes on the save migration;
#  mod-template.json lists the ids that user mods refer to, see docs/MODDING.md)
ROOT_FILES={'config.json','routes.mjs','save-import.mjs','server.mjs','storage.mjs','migrate-private.mjs','mod-template.json'}
FOLDERS={'www','migrations','hidden-data','migrate'}
def included(name,root_files):
    return name.split('/')[0] in FOLDERS and '/' in name or name in root_files
parser=argparse.ArgumentParser(description=__doc__,formatter_class=argparse.RawDescriptionHelpFormatter);parser.add_argument('game');parser.add_argument('output',type=Path)
parser.add_argument('--build',type=Path,help='an already built portable-build folder: skip the game build (used by the module tests)')
a=parser.parse_args();out=a.output.resolve();out.mkdir(exist_ok=True,parents=True)
if a.build:
    build=a.build.resolve()
else:
    source=root/'games'/a.game
    if not source.is_dir() or source.resolve().parent!=root/'games':raise SystemExit('Game source is unavailable')
    if (source/'packaging/web_module.py').is_file():
        subprocess.run(['python3','packaging/web_module.py',str(out)],cwd=source,check=True);raise SystemExit
    subprocess.run(['node','portable/build.mjs'],cwd=source,check=True)
    build=source/'portable-build'
config=json.loads((build/'config.json').read_text());version=config['releaseTag']
if 'public' not in version or not all(c.isalnum() or c in '.-_' for c in version):raise SystemExit('Public release version required')
name=f'{a.game}-{version}.lgm';target=out/name
root_files=set(ROOT_FILES)
if a.game not in {'azure-voyage','bluewater-command','chronica-divina'}:root_files.add('package.json')
with tempfile.NamedTemporaryFile(dir=out,delete=False) as tmp:
    try:
        with gzip.GzipFile(filename='',mode='wb',fileobj=tmp,mtime=0,compresslevel=6) as gz:
            for file in sorted(build.rglob('*')):
                if file.is_symlink():raise RuntimeError('Unexpected source symlink')
                if not file.is_file():continue
                name_in_archive=file.relative_to(build).as_posix()
                if not included(name_in_archive,root_files):continue
                if file.suffix.lower() in {'.zip','.lgm','.ipa','.apk','.tgz','.map'}:raise ValueError('Unexpected packed file')
                header=json.dumps({'path':name_in_archive,'size':file.stat().st_size},ensure_ascii=False,separators=(',',':')).encode()
                gz.write(struct.pack('>I',len(header))+header)
                with file.open('rb') as src:shutil.copyfileobj(src,gz)
            gz.write(bytes(4))
        tmp.flush();os.chmod(tmp.name,0o644);os.replace(tmp.name,target)
    finally:Path(tmp.name).unlink(missing_ok=True)
with target.open('rb') as stream:sha=hashlib.file_digest(stream,'sha256').hexdigest()
row={'edition':'public','id':a.game,'version':version,'kind':'portable','entry':'www/index.html','bytes':target.stat().st_size,'sha256':sha,'file':target.name}
(out/(a.game+'.json')).write_text(json.dumps([row],indent=2)+'\n');print(target.name,sha)
