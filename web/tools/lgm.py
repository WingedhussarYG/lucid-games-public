"""Read a Lucid game module (.lgm): gzip of repeated [u32 big-endian header length][JSON header {path,size}][bytes], ended by four zero bytes."""
import gzip, json, os, struct, sys
from pathlib import PurePosixPath

def extract(path, dest):
    count = 0
    with gzip.open(path, 'rb') as g:
        while True:
            n = struct.unpack('>I', g.read(4))[0]
            if n == 0: break
            if n > 65536: raise ValueError('Invalid module header')
            h = json.loads(g.read(n)); p = PurePosixPath(h['path'])
            if p.is_absolute() or '..' in p.parts or '\\' in h['path'] or ':' in h['path']: raise ValueError(h['path'])
            target = os.path.join(dest, *p.parts); os.makedirs(os.path.dirname(target), exist_ok=True)
            left = h['size']
            with open(target, 'wb') as f:
                while left:
                    b = g.read(min(1 << 20, left))
                    if not b: raise ValueError('Truncated module')
                    f.write(b); left -= len(b)
            count += 1
    return count

if __name__ == '__main__':
    print(extract(sys.argv[1], sys.argv[2]), 'files')
