#!/usr/bin/env python3
"""Noto Sans 가변 글꼴(KR·JP·SC)에서 게임에 필요한 글자만 남긴 정적 글꼴(보통·굵게)을 만든다.

- 한국어 글꼴(font-regular/bold.ttf): ASCII, 라틴-1(+Œœ), KS X 1001 한글 2,350자, 게임 데이터·Go 소스·
  라틴 언어 번역 목록(en·es·fr·de)에 쓰인 모든 글자. 기본 글꼴이자 다른 언어의 대체 글꼴.
- 일본어 글꼴(font-ja-*.ttf): 가나 전부 + 일본어 번역 목록에 쓰인 글자 + 언어 이름.
- 간체 글꼴(font-zh-*.ttf): 간체 번역 목록에 쓰인 글자 + 언어 이름.
사용: python3 tools/make_font.py tools/src assets
     (tools/src 에 NotoSansKR.ttf, NotoSansJP.ttf, NotoSansSC.ttf 가변 글꼴)
     --extend-sc 를 덧붙이면 기존 세 글꼴에 없는 글자만 간체 대체 글꼴에 추가한다.
"""
import argparse
import glob
import gzip
import io
import json
import os

from fontTools import subset
from fontTools.pens.transformPen import TransformPen
from fontTools.pens.ttGlyphPen import TTGlyphPen
from fontTools.ttLib import TTFont
from fontTools.varLib import instancer

parser = argparse.ArgumentParser(description=__doc__)
parser.add_argument('src')
parser.add_argument('outdir')
parser.add_argument('--extend-sc', action='store_true')
args = parser.parse_args()
src, outdir = args.src, args.outdir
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


def add_superscript_e(font):
    # Noto Sans CJK에는 프랑스어 세기 표기의 ᵉ가 없다. 글꼴 자체의 위첨자 비율을 쓴다.
    if ord('ᵉ') in font.getBestCmap():
        return
    base = font.getBestCmap()[ord('e')]
    size, metrics = font['head'].unitsPerEm, font['OS/2']
    sx, sy = metrics.ySuperscriptXSize / size, metrics.ySuperscriptYSize / size
    pen = TTGlyphPen(None)
    font.getGlyphSet()[base].draw(TransformPen(pen, (sx, 0, 0, sy, 0, metrics.ySuperscriptYOffset)))
    name = 'uni1D49'
    font['glyf'][name] = pen.glyph()
    font['hmtx'][name] = tuple(round(v * sx) for v in font['hmtx'][base])
    if 'vmtx' in font:
        font['vmtx'][name] = font['vmtx'][base]
    for table in font['cmap'].tables:
        if table.isUnicode() and ord('e') in table.cmap:
            table.cmap[ord('ᵉ')] = name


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
for path in glob.glob(os.path.join(root, 'assets', 'lang', '*.tsv')):
    with open(path, encoding='utf-8') as file:
        for line in file:
            if line.strip() and not line.startswith('#'):
                ko, en, es, jp, cn, fr, de = line.rstrip('\n').split('\t')
                kr.update(ko + en + es + fr + de)
                ja.update(jp)
                zh.update(cn)

JOBS = [('NotoSansKR.ttf', kr, 'font-regular.ttf', 'font-bold.ttf'),
        ('NotoSansJP.ttf', ja, 'font-ja-regular.ttf', 'font-ja-bold.ttf'),
        ('NotoSansSC.ttf', zh, 'font-zh-regular.ttf', 'font-zh-bold.ttf')]

covered = {}
for _, chars, reg, bold in JOBS:
    for name in (reg, bold):
        path = os.path.join(root, 'assets', name)
        if not args.extend_sc and not os.path.exists(path):
            continue
        with TTFont(path) as font:
            covered[name] = set(map(chr, font.getBestCmap()))
            chars.update(covered[name])

if args.extend_sc:
    wanted = kr | ja | zh
    fname, _, reg, bold = JOBS[-1]
    extra = covered[reg] | covered[bold]
    for weight in (2, 3):
        extra |= wanted - set.union(*(covered[job[weight]] for job in JOBS))
    JOBS = [(fname, extra, reg, bold)]
else:
    # Go 소스에 직접 들어간 간체자 등 기본 글꼴에서 빠지는 문자는 SC에서 찾는다.
    for fname, chars, _, _ in JOBS[:2]:
        with TTFont(os.path.join(src, fname)) as source:
            zh.update(chars - set(map(chr, source.getBestCmap())))

for fname, chars, reg, bold in JOBS:
    chars = {c for c in chars if c.isprintable() or c in ' \xa0\u3000'}
    for weight, name in [(500, reg), (700, bold)]:
        f = TTFont(os.path.join(src, fname), recalcTimestamp=False)
        f = instancer.instantiateVariableFont(f, {'wght': weight})
        opts = subset.Options()
        opts.layout_features = ['*']
        opts.name_IDs = ['*']
        opts.notdef_outline = True
        opts.hinting = False
        sub = subset.Subsetter(opts)
        sub.populate(text=''.join(sorted(chars)))
        sub.subset(f)
        if fname == 'NotoSansSC.ttf' and 'ᵉ' in chars:
            add_superscript_e(f)
        if name in covered and not covered[name].issubset(map(chr, f.getBestCmap())):
            raise ValueError(f'{name}: 기존 글자 누락')
        buf = io.BytesIO()
        f.save(buf)
        open(os.path.join(outdir, name), 'wb').write(buf.getvalue())
        print(name, len(buf.getvalue()) // 1024, 'KB', len(f.getBestCmap()), 'chars')
