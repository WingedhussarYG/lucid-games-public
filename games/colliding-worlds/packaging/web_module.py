"""Build the offline public launcher module using the native game source and bundled Go dependencies."""
import argparse
import gzip
import hashlib
import json
import os
from pathlib import Path
import shutil
import struct
import subprocess
import tempfile

GAME = 'colliding-worlds'
VERSION = (Path(__file__).resolve().parents[1] / 'VERSION').read_text().strip() + '-public.6'
ROOT = Path(__file__).resolve().parents[1]


def make_module(output, wasm):
    output.mkdir(parents=True, exist_ok=True)
    with tempfile.TemporaryDirectory() as staging:
        temp = Path(staging)
        web = temp / 'module'
        shutil.copytree(ROOT / 'web', web)
        go = shutil.which('go')
        if not go:
            raise SystemExit('Go 1.25 is required on PATH')
        goroot = Path(subprocess.check_output([go, 'env', 'GOROOT'], text=True).strip())
        if wasm is None:
            wasm = temp / 'colliding.wasm'
            env = dict(os.environ, GOOS='js', GOARCH='wasm', GOTOOLCHAIN='local', GOPROXY='off')
            subprocess.run([go, 'build', '-trimpath', '-p=1', '-mod=vendor', '-buildvcs=false',
                            '-ldflags=-s -w -buildid=', '-o', str(wasm), '.'],
                           cwd=ROOT, env=env, check=True)
        inner = web / 'game'
        shutil.copy2(goroot / 'lib/wasm/wasm_exec.js', inner / 'wasm_exec.js')
        with wasm.open('rb') as f:
            if f.read(8) != b'\0asm\x01\0\0\0':
                raise ValueError('Invalid WebAssembly v1 input')
            f.seek(0)
            with (inner / ('colliding-' + VERSION + '.wasm.gz')).open('wb') as raw:
                with gzip.GzipFile(fileobj=raw, filename='', mode='wb', mtime=0, compresslevel=9) as compressed:
                    shutil.copyfileobj(f, compressed)
        (inner / 'fonts').mkdir()
        for name in ['font-regular.ttf', 'font-ja-regular.ttf', 'font-zh-regular.ttf']:
            shutil.copy2(ROOT / 'assets' / name, inner / 'fonts' / name)
        subprocess.run(['python3', str(ROOT / 'packaging/collect_licenses.py'), str(web / 'licenses')], check=True)
        name = GAME + '-' + VERSION + '.lgm'
        target = output / name
        with tempfile.NamedTemporaryFile(dir=output, delete=False) as tmp:
            tmp_path = Path(tmp.name)
            try:
                with gzip.GzipFile(fileobj=tmp, mode='wb', filename='', mtime=0, compresslevel=6) as dest:
                    for member in sorted(f for f in web.rglob('*') if f.is_file()):
                        meta = {'path': member.relative_to(web).as_posix(), 'size': member.stat().st_size}
                        head = json.dumps(meta, separators=(',', ':')).encode()
                        dest.write(struct.pack('>I', len(head)) + head)
                        with member.open('rb') as f:
                            shutil.copyfileobj(f, dest)
                    dest.write(b'\0\0\0\0')
                tmp.flush()
                os.fchmod(tmp.fileno(), 0o644)
                tmp_path.replace(target)
            finally:
                tmp_path.unlink(missing_ok=True)
        with target.open('rb') as source:
            digest = hashlib.file_digest(source, 'sha256').hexdigest()
        record = {'edition': 'public', 'id': GAME, 'version': VERSION, 'kind': 'static', 'entry': 'index.html',
                  'bytes': target.stat().st_size, 'sha256': digest, 'file': name}
        (output / (GAME + '.json')).write_text(json.dumps([record], indent=2) + '\n')
        print(json.dumps(record))


if __name__ == '__main__':
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('output', type=Path)
    parser.add_argument('--wasm', type=Path, help='Use an already built public binary')
    args = parser.parse_args()
    make_module(args.output, args.wasm)
