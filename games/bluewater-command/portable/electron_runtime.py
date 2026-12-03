"""Pinned official Electron runtime downloads; no shell or package-manager hooks."""
from pathlib import Path, PurePosixPath
import hashlib,json,os,stat,urllib.request,zipfile,tempfile,shutil

HERE=Path(__file__).resolve().parent
LOCK=json.loads((HERE/'desktop/electron-lock.json').read_text())
def sha(file):
 with Path(file).open('rb') as f:return hashlib.file_digest(f,'sha256').hexdigest()
def archive(cache,arch):
 record=next(x for x in LOCK['archives'] if x['arch']==arch)
 cache=Path(cache);cache.mkdir(parents=True,exist_ok=True);target=cache/record['file']
 if target.exists() and target.stat().st_size==record['bytes'] and sha(target)==record['sha256']:return target
 with tempfile.NamedTemporaryFile(dir=cache,delete=False) as f:tmp=Path(f.name)
 try:
  with urllib.request.urlopen(LOCK['url']+record['file'],timeout=120) as response,tmp.open('wb') as out:
   shutil.copyfileobj(response,out,1024*1024)
  if tmp.stat().st_size!=record['bytes'] or sha(tmp)!=record['sha256']:raise ValueError('Electron official checksum mismatch: '+arch)
  os.replace(tmp,target)
 finally:tmp.unlink(missing_ok=True)
 return target
def unpack(cache,arch):
 source=archive(cache,arch);dest=Path(cache)/('unpacked-'+arch)
 marker=dest/'runtime-verified.json'
 if marker.exists():
  old=json.loads(marker.read_text())
  if old.get('archive_sha256')==sha(source) and all((dest/n).is_file() and sha(dest/n)==h for n,h in old.get('executables',{}).items()):return dest
 with tempfile.TemporaryDirectory(dir=cache) as temp:
  stage=Path(temp)
  with zipfile.ZipFile(source) as z:
   for info in z.infolist():
    name=PurePosixPath(info.filename)
    if name.is_absolute() or '..' in name.parts:raise ValueError('Unsafe runtime path')
    p=stage/name;p.parent.mkdir(parents=True,exist_ok=True)
    if info.is_dir():p.mkdir(exist_ok=True);continue
    mode=info.external_attr>>16
    if stat.S_ISLNK(mode):
     target=z.read(info).decode();resolved=(p.parent/target).resolve()
     if not resolved.is_relative_to(stage.resolve()):raise ValueError('External runtime symlink')
     p.symlink_to(target)
    else:
     with z.open(info) as src,p.open('wb') as out:shutil.copyfileobj(src,out,1024*1024)
     p.chmod(0o755 if mode&0o111 else 0o644)
  executables={str(p.relative_to(stage)):sha(p) for p in stage.rglob('*') if p.is_file() and not p.is_symlink() and (p.stat().st_mode&0o111 or p.name.endswith('.exe'))}
  (stage/'runtime-verified.json').write_text(json.dumps({'archive_sha256':sha(source),'executables':executables}))
  if dest.exists():shutil.rmtree(dest)
  os.replace(stage,dest)
 return dest
