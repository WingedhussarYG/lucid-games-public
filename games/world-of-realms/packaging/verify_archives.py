#!/usr/bin/env python3
"""배포 ZIP의 무결성·바이너리 형식·아키텍처·실행 권한·설정 제외 확인."""
from pathlib import Path
import plistlib
import struct
import sys
import zipfile

dist = Path(sys.argv[1])
for target in ["windows-x64", "macos-universal", "linux-x64"]:
    base = "realms-" + target
    with zipfile.ZipFile(dist / (base + ".zip")) as z:
        assert z.testzip() is None, base + ": CRC error"
        names = z.namelist()
        assert all("realms-config.json" not in n and "/saves/" not in n for n in names)
        assert base + "/README.txt" in names
        assert base + "/licenses/go/LICENSE" in names
        if target == "windows-x64":
            data = z.read(base + "/realms.exe")
            assert data[:2] == b"MZ"
            pe = struct.unpack_from("<I", data, 60)[0]
            assert data[pe:pe+4] == b"PE\0\0"
            assert struct.unpack_from("<H", data, pe + 4)[0] == 0x8664
            assert struct.unpack_from("<H", data, pe + 24 + 68)[0] == 2  # Windows GUI
        elif target == "macos-universal":
            path = base + "/Realms.app/Contents/MacOS/realms"
            data = z.read(path)
            assert struct.unpack_from(">II", data) == (0xcafebabe, 2)
            archs = {struct.unpack_from(">I", data, 8 + 20*i)[0] for i in range(2)}
            assert archs == {0x01000007, 0x0100000c}, archs
            info = plistlib.loads(z.read(base + "/Realms.app/Contents/Info.plist"))
            assert info["CFBundleExecutable"] == "realms"
            assert info["LSMinimumSystemVersion"] == "12.0"
            assert (z.getinfo(path).external_attr >> 16) & 0o111
        else:
            path = base + "/realms"
            data = z.read(path)
            assert data[:6] == b"\x7fELF\x02\x01"
            assert struct.unpack_from("<H", data, 18)[0] == 62
            assert (z.getinfo(path).external_attr >> 16) & 0o111
            assert (z.getinfo(base + "/Start-Realms.sh").external_attr >> 16) & 0o111
        print(base + ": ZIP, executable, architecture, licences, clean settings OK")
