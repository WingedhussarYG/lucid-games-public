"""Extract an exact release module into a temporary test directory."""
import base64, gzip, hashlib, json, struct, sys
from pathlib import Path
f=Path(sys.argv[1]);root=Path(sys.argv[2]).resolve()
assert hashlib.sha256(f.read_bytes()).hexdigest()==sys.argv[3]
with gzip.open(f,'rb') as items:
    while n:=struct.unpack('>I',items.read(4))[0]:
        m=json.loads(items.read(n))
        dest=(root/m['path']).resolve()
        assert dest.is_relative_to(root)
        data=items.read(m['size'])
        assert len(data)==m['size']
        dest.parent.mkdir(parents=True,exist_ok=True)
        dest.write_bytes(data)
    assert not items.read(1)
