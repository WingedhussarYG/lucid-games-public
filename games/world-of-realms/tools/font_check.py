#!/usr/bin/env python3
"""게임 글꼴이 소스의 모든 화면 문자열 글자와 언어별 번역 목록(assets/lang)의 글자를 담고 있는지 검사한다.

글꼴은 tools/make_font.py가 쓰인 글자만 골라 만든 부분 글꼴이다. 게임은 한국어·중국어·일본어 글꼴을
사슬로 묶어(ui.go face) 앞 글꼴에 없는 글자를 뒤 글꼴에서 찾으므로, 세 글꼴 중 하나에만 있으면 된다.
새 문구·번역을 넣은 뒤에는 반드시 글꼴을 다시 만들고(make_font.py) 이 검사로 빠진 글자가 0인지 확인한다.

사용: python3 tools/font_check.py            (프로젝트 루트에서)
"""
import glob
import gzip
import json
import re
import sys

from fontTools.ttLib import TTFont

cmaps = {}
for w in ('regular', 'bold'):
    cm = set()
    for f in (f'assets/font-{w}.ttf', f'assets/font-zh-{w}.ttf', f'assets/font-ja-{w}.ttf'):
        cm |= set(TTFont(f).getBestCmap())
    cmaps[w] = cm
chars = set()
for p in glob.glob('*.go') + ['assets/gamedata.json']:
    if p.endswith('_test.go'):
        continue
    s = open(p, encoding='utf-8').read()
    for m in re.findall(r'"((?:[^"\\\n]|\\.)*)"|`([^`]*)`', s):
        for t in m:
            for ch in t:
                if ord(ch) > 127:
                    chars.add(ch)
sources = [('소스', chars)]
for path in sorted(glob.glob('assets/lang/*.json.gz')):
    with gzip.open(path) as catalog:
        sources.append((path.split('/')[-1][:-8], set(''.join(json.load(catalog).values())) - set('\n')))
for path in sorted(glob.glob('assets/lang/*.tsv')):
    with open(path, encoding='utf-8') as catalog:
        sources.append((path.split('/')[-1], set(catalog.read()) - set('\n\t')))
bad = 0
for name, cs in sources:
    missing = sorted(c for c in cs if ord(c) > 127 and any(ord(c) not in cm for cm in cmaps.values()))
    print(f'{name}: 문자 {len(cs)}개 중 글꼴에 없는 것 {len(missing)}개', ''.join(missing)[:200])
    bad += len(missing)
sys.exit(1 if bad else 0)
