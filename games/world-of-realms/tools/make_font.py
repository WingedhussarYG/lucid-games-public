#!/usr/bin/env python3
"""Noto Sans 가변 글꼴(KR·JP·SC)에서 게임에 필요한 글자만 남긴 정적 글꼴(보통·굵게)을 만든다.

- 한국어 글꼴(font-regular/bold.ttf): ASCII, 라틴-1(+Œœ), KS X 1001 한글 2,350자, 게임 데이터·Go 소스·
  라틴 언어 번역 목록(en·es·fr·de)에 쓰인 모든 글자. 기본 글꼴이자 다른 언어의 대체 글꼴.
- 일본어 글꼴(font-ja-*.ttf): 가나 전부 + 일본어 번역 목록에 쓰인 글자 + 언어 이름.
- 간체 글꼴(font-zh-*.ttf): 간체 번역 목록에 쓰인 글자 + 언어 이름.
사용: python3 tools/make_font.py tools/src assets
     (tools/src 에 NotoSansKR.ttf, NotoSansJP.ttf, NotoSansSC.ttf 가변 글꼴)
"""
import glob
import gzip
import io
import json
import os
import sys

from fontTools import subset
from fontTools.ttLib import TTFont
from fontTools.varLib import instancer

src, outdir = sys.argv[1], sys.argv[2]
root = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))

PUNCT = set('·×→←↑↓•…‘’“”–—±≥≤∞%℃①②③④⑤▶◀▲▼■□●○◆◇★☆「」『』（）、。・〜！？：；ー《》，')
LANGNAMES = set('한국어English (UK)Español (España)日本語简体中文FrançaisDeutschLanguages')
BASIC = set(chr(c) for c in range(0x20, 0x7F))


def catalog_chars(code):
    p = os.path.join(root, 'assets', 'lang', code + '.json.gz')
    if not os.path.exists(p):
        return set()
    d = json.loads(gzip.open(p).read())
    return set(''.join(d.values()))


kr = set(BASIC) | set(chr(c) for c in range(0xA0, 0x100)) | set('ŒœŸ') | PUNCT | LANGNAMES
for hi in range(0xB0, 0xC9):
    for lo in range(0xA1, 0xFF):
        try:
            kr.add(bytes([hi, lo]).decode('euc-kr'))
        except UnicodeDecodeError:
            pass
for path in [os.path.join(root, 'assets', 'gamedata.json')] + glob.glob(os.path.join(root, '*.go')):
    kr |= set(open(path, encoding='utf-8').read())
for code in ('en', 'es', 'fr', 'de'):
    kr |= catalog_chars(code)

ja = set(BASIC) | PUNCT | LANGNAMES | catalog_chars('ja')
ja |= set(chr(c) for c in range(0x3041, 0x3097)) | set(chr(c) for c in range(0x30A1, 0x30FB))
zh = set(BASIC) | PUNCT | LANGNAMES | catalog_chars('zh')

JOBS = [('NotoSansKR.ttf', kr, 'font-regular.ttf', 'font-bold.ttf'),
        ('NotoSansJP.ttf', ja, 'font-ja-regular.ttf', 'font-ja-bold.ttf'),
        ('NotoSansSC.ttf', zh, 'font-zh-regular.ttf', 'font-zh-bold.ttf')]

for fname, chars, reg, bold in JOBS:
    chars = {c for c in chars if c.isprintable() or c in ' \xa0'}
    for weight, name in [(500, reg), (700, bold)]:
        f = TTFont(os.path.join(src, fname))
        f = instancer.instantiateVariableFont(f, {'wght': weight})
        opts = subset.Options()
        opts.layout_features = ['*']
        opts.name_IDs = ['*']
        opts.notdef_outline = True
        opts.hinting = False
        sub = subset.Subsetter(opts)
        sub.populate(text=''.join(sorted(chars)))
        sub.subset(f)
        buf = io.BytesIO()
        f.save(buf)
        open(os.path.join(outdir, name), 'wb').write(buf.getvalue())
        print(name, len(buf.getvalue()) // 1024, 'KB', len(chars), 'chars')
