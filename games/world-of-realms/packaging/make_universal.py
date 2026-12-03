#!/usr/bin/env python3
"""Combine two unchanged little-endian Mach-O executables into a fat binary.

Used on build hosts without lipo. All offsets are 16 KiB aligned, including
arm64's page alignment. The original signed slices remain byte-for-byte intact.
"""
from pathlib import Path
import struct
import sys

def combine(output, inputs):
    slices=[]
    seen=set()
    offset=16384
    for name in inputs:
        data=Path(name).read_bytes()
        magic,cpu,subtype,kind=struct.unpack_from('<IIII',data)
        if magic!=0xfeedfacf or cpu not in (0x1000007,0x100000c) or kind!=2 or cpu in seen:
            raise ValueError('Expected distinct arm64 and x86_64 Mach-O executables')
        seen.add(cpu)
        slices.append((cpu,subtype,offset,data))
        offset=(offset+len(data)+16383)&~16383
    if seen!={0x1000007,0x100000c}:
        raise ValueError('Both arm64 and x86_64 are required')
    with Path(output).open('wb') as f:
        f.write(struct.pack('>II',0xcafebabe,len(slices)))
        for cpu,subtype,off,data in slices:
            f.write(struct.pack('>IIIII',cpu,subtype,off,len(data),14))
        for _,_,off,data in slices:
            f.seek(off);f.write(data)
    Path(output).chmod(0o755)
    check=Path(output).read_bytes()
    for _,_,off,data in slices:
        if check[off:off+len(data)]!=data:
            raise ValueError('Slice verification failed')

if __name__=='__main__':
    if len(sys.argv)!=4:
        raise SystemExit('usage: make_universal.py OUTPUT ARM64 AMD64')
    combine(sys.argv[1],sys.argv[2:])
