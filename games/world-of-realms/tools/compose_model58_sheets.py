from PIL import Image, ImageDraw, ImageFont
from pathlib import Path
import json

# TestRenderModelSheets58의 원본 PNG를 같은 배율의 검수 시트로 묶는다.
src=Path(__file__).resolve().parents[1]
out=src/'docs/validation/5.8.0'
pre=out/'models-before'
post=out/'models-after'
fontpath=src/'tools/src/NotoSansKR.ttf'
if not fontpath.exists(): fontpath=src/'assets/font-regular.ttf'
font=lambda n: ImageFont.truetype(str(fontpath),n)
bg=(70,83,59)
ink=(242,235,216)
muted=(197,203,188)

def canvas(title, subtitle, cols, rows, cw, ch):
 im=Image.new('RGB',(cols*cw,104+rows*ch+34),(28,32,27))
 d=ImageDraw.Draw(im)
 d.text((22,16),title,font=font(27),fill=ink)
 d.text((22,56),subtitle,font=font(16),fill=muted)
 d.text((22,im.height-28),'코드 모형 검수 · CPU 렌더 · 실제 게임 화면 아님',font=font(14),fill=muted)
 return im

def cell(im,index,cols,cw,ch,path,label,scale=1,head=None):
 x=(index%cols)*cw;y=104+(index//cols)*ch
 d=ImageDraw.Draw(im)
 d.rectangle((x+2,y+2,x+cw-3,y+ch-3),fill=bg)
 if path:
  p=Image.open(path).convert('RGBA')
  factor=min(scale,(cw-28)/p.width,(ch-72)/p.height)
  if factor!=1:p=p.resize((max(1,round(p.width*factor)),max(1,round(p.height*factor))),Image.Resampling.LANCZOS)
  px=x+(cw-p.width)//2;py=y+28+(ch-70-p.height)//2
  im.paste(p,(px,py),p)
 if head:d.text((x+14,y+9),head,font=font(17),fill=ink)
 d.text((x+cw/2,y+ch-32),label,font=font(16),fill=ink,anchor='mt')

# 같은 배율·같은 방향으로 원본과 수정 결과를 비교한다.
for filename,title,ids,cw,ch in [
 ('art58-organ-before-after.png','정예 오르간 포: 공성추 모형 오류 수정',[1003,1003],510,300),
 ('art58-unit-fixes-before-after.png','유닛 모형 전수 점검: 추가 오류 수정',[1122,1009,868,694,1746,1942],470,330),
 ('art58-all-upgrades-before-after.png','고유 승급 모형 수정 전체 비교',[530,557,694,726,881,868,878,1009,1012,1018,1015,1003,1006,1128,1122,1125,1131,2587,2712,2706,2709],410,280)
]:
 im=canvas(title,'왼쪽: 수정 전 원본 5.7.2  ·  오른쪽: 수정 후  ·  각 행의 모형 배율 동일',2,len(ids),cw,ch)
 meta={x['ID']:x for x in json.loads((post/'manifest.json').read_text()) if x['Kind']=='unit'}
 for row,id in enumerate(ids):
  view=row if filename.startswith('art58-organ') else 0
  a=Image.open(pre/f'unit-{id}-{view}.png');b=Image.open(post/f'unit-{id}-{view}.png')
  factor=min(1,(cw-28)/max(a.width,b.width),(ch-72)/max(a.height,b.height))
  label=meta[id]['Label']
  if filename.startswith('art58-organ'): label+=' · '+str(view+1)
  cell(im,row*2,2,cw,ch,pre/f'unit-{id}-{view}.png',label,factor,'수정 전')
  cell(im,row*2+1,2,cw,ch,post/f'unit-{id}-{view}.png',label,factor,'수정 후')
 im.save(out/filename)

# 집과 축사를 모두 동일 배율로 배치한다.
keys=['Britons','Portuguese','Koreans','Japanese','Mongols','Saracens','Siamese','Khmer','Aztecs','Malians','Egyptians','Athenians','Shang','Yamato','Romans','Wei']
cw,ch=344,292
im=canvas('문명별 축사와 집 크기 비교','집 2×2칸  ·  축사 3×3칸  ·  모든 칸의 모형 배율 동일',4,len(keys)//2,cw,ch)
paths=[post/f'{kind}-{key}-2.png' if kind=='barn' else post/f'house-{key}.png' for key in keys for kind in ['house','barn']]
factor=min(1,min((cw-28)/Image.open(p).width for p in paths),min((ch-72)/Image.open(p).height for p in paths))
for row,key in enumerate(keys):
 cell(im,row*2,4,cw,ch,post/f'house-{key}.png',key+' · 집',factor)
 cell(im,row*2+1,4,cw,ch,post/f'barn-{key}-2.png',key+' · 축사',factor)
im.save(out/'art58-barns-house-scale.png')

# 77개 문명 축사 전체. 이 시트는 확대해서 보는 개발 검수 자료다.
manifest=json.loads((post/'manifest.json').read_text())
keys=[it['Civ'] for it in manifest if it['Kind']=='barn' and it['Age']==2]
cw,ch=344,292
im=canvas('77개 문명 축사 전체 양식','각 문명의 벽 · 지붕 · 목재 · 강조색을 재사용한 3×3 축사',7,(len(keys)+6)//7,cw,ch)
for i,key in enumerate(keys):cell(im,i,7,cw,ch,post/f'barn-{key}-2.png',key,factor)
im.save(out/'art58-barns-all-civilizations.png')

keys=['Britons','Koreans','Siamese','Egyptians','Yamato','Mongols']
im=canvas('축사 시대별 변화','왼쪽부터 1–4시대  ·  같은 문명 양식과 3×3 건설 면적 유지',4,len(keys),cw,ch)
for row,key in enumerate(keys):
 for age in range(4):cell(im,row*4+age,4,cw,ch,post/f'barn-{key}-{age}.png',key+' · '+str(age+1)+'시대',factor)
im.save(out/'art58-barns-ages.png')
print('\n'.join(str(x) for x in sorted(out.glob('art58-*.png'))))
