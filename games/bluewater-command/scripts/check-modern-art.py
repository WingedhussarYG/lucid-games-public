"""Validate deployed sprite coverage and transparency without network access."""
from pathlib import Path
import hashlib, json
from PIL import Image
root=Path(__file__).resolve().parents[1]
art=json.loads((root/'lib/harbor-artwork-data.json').read_text());roster=json.loads((root/'lib/modern-roster.json').read_text())
assert len(roster)==100
seen=set();total=0
for ship in roster:
 a=art['ships'][ship['id']];atlas=art['atlases'][a['atlas']];p=root/'public'/atlas['src'].lstrip('/');im=Image.open(p)
 assert im.mode=='RGBA' and im.size==(atlas['width'],atlas['height']),ship['id']
 low,high=im.getchannel('A').getextrema();assert low==0 and high>=200,ship['id']
 assert 65<a['waterline']<100 and 40<a['widthPercent']<=100,ship['id']
 digest=hashlib.sha256(p.read_bytes()).hexdigest();assert digest not in seen,ship['id'];seen.add(digest);total+=p.stat().st_size
 assert ship.get('source','').startswith('https://') and ship.get('configuration'),ship['id']
for port in art['ports'].values():assert (root/'public'/port['src'].lstrip('/')).is_file()
assert len(art['ships'])==200 and len(art['ports'])==16
print(json.dumps({'passed':True,'uniqueModernSprites':len(seen),'modernAssetBytes':total,'harborShipSlots':200,'ports':16,'sourceLinks':100}))
