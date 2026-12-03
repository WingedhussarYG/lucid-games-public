#!/usr/bin/env python3
"""게임이 그린 아이콘 PNG(icon-<크기>.png)로 Windows .ico와 macOS .icns를 만든다.

사용: make_icons.py <PNG 폴더> <출력 폴더>
"""
import struct
import sys
from pathlib import Path

src, out = Path(sys.argv[1]), Path(sys.argv[2])
out.mkdir(parents=True, exist_ok=True)
png = lambda s: (src / f"icon-{s}.png").read_bytes()

# ICO: 크기마다 PNG를 그대로 담는다(Windows Vista 이후 지원)
sizes = [16, 24, 32, 48, 64, 128, 256]
datas = [png(s) for s in sizes]
head = struct.pack("<HHH", 0, 1, len(sizes))
off = 6 + 16 * len(sizes)
dirs = b""
for s, d in zip(sizes, datas):
    dim = 0 if s >= 256 else s
    dirs += struct.pack("<BBBBHHII", dim, dim, 0, 0, 1, 32, len(d), off)
    off += len(d)
(out / "icon.ico").write_bytes(head + dirs + b"".join(datas))

# ICNS: PNG를 담는 형식(icp4~ic10)
kinds = [("icp4", 16), ("icp5", 32), ("icp6", 64), ("ic07", 128), ("ic08", 256), ("ic09", 512), ("ic10", 1024)]
body = b""
for k, s in kinds:
    d = png(s)
    body += k.encode() + struct.pack(">I", 8 + len(d)) + d
(out / "icon.icns").write_bytes(b"icns" + struct.pack(">I", 8 + len(body)) + body)
print("icon.ico, icon.icns 만듦")
