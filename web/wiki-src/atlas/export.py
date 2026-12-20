"""Build the public wiki snapshot from the game's own tables, starts and tile arrays."""
import base64, collections, json, math, re, struct, sys, zlib
from pathlib import Path

BASE=Path(__file__).resolve().parent
LANGS='ko en ja zh es fr de'.split()
def enc(data):
    return base64.b64encode(data).decode('ascii')
def read(file):
    return json.loads(file.read_bytes())
def compact(v):
    return json.dumps(v,ensure_ascii=False,separators=(',',':'))
def u32(n):
    return struct.pack('>I',n)
def block(tag, data):
    return u32(len(data))+tag+data+u32(zlib.crc32(tag+data))
def diagram(w,h,palette,tiles):
    assert len(tiles)==w*h and max(tiles)<len(palette)
    colors=bytes(v for c in palette for v in c)
    lines=b''.join(b'\0'+bytes(tiles[i:i+w]) for i in range(0,w*h,w))
    return enc(b'\x89PNG\r\n\x1a\n'+block(b'IHDR',u32(w)+u32(h)+bytes([8,3,0,0,0]))+
               block(b'PLTE',colors)+block(b'IDAT',zlib.compress(lines,9))+block(b'IEND',b''))
def pct(t,n):
    return round(100*t/n,1)
def sample(x):
    w=x['W']
    raw=base64.b64decode(x['T'])
    assert w==144 and len(raw)==w*w and len(x['Homes'])==4
    pal=x['Pal']
    grid=bytearray(raw)
    count=collections.Counter(raw)
    points=[[]for _ in range(9)]
    for kind,i,j in x['Obs'] or []:
        if not (0<=i<w and 0<=j<w): continue
        if kind<9:points[kind].append((i,j))
        if kind==0:grid[j*w+i]=4
    # Zonal relief uses the actual grid. Forest points use the native forest colour.
    relief=base64.b64decode(x['Relief'] or '')
    if relief:
        pitch=math.isqrt(len(relief))
        assert pitch in (w,w+1)
        n=len(pal)
        pal=pal+[[round(c*.76)for c in rgb]for rgb in pal]+[[min(255,round(c*1.18))for c in rgb]for rgb in pal]
        for k,t in enumerate(grid):
            if t in (5,6,8,9):continue
            j,i=divmod(k,w)
            if min(i,j,w-i-1,w-j-1)<1:continue
            a=j*pitch+i
            step=relief[a-1-pitch]-relief[a+1+pitch]
            limit=2 if pitch>w else 14
            if abs(step)>limit:grid[k]+=n if step>0 else 2*n
    stats=[len(p) for p in points]
    co=[round(c,2)for p in x['Homes']for c in p]
    # Resource centres are kept at their own cells. 0 (forest) is already in the raster.
    marked=[enc(bytes(v for point in pts for v in point)) for pts in points[1:]]
    sites=[o for o in (x.get('sites')or[]) if o[3] not in (91,93)]
    return dict(pic=diagram(w,w,pal,grid),start=co,counts=stats,pts=marked,
       sites=[[i,j,r,k]for i,j,r,k in sites],forest=pct(count[4],len(raw)),
       water=pct(count[6]+count[8],len(raw)),ford=pct(count[5]+count[9],len(raw)),
       medium='lava' if x.get('lava') else 'void' if x.get('void') else 'ice' if x.get('ice') else 'water')
def generate(folder,key):
    data=read(folder/(key+'.json'))
    extra=read(folder/(key[0]+'sample.json'))
    tactical=set(read(folder/(key+'_tac.json'))['maps'])
    words=[]
    def local(s):
        if s not in words:words.append(s)
        return words.index(s)
    entries=[]
    for d in data['maps']:
        k=d['key']
        assert re.fullmatch('[a-z0-9_-]+',k)
        card=dict(key=k,name=local(d['name']),cat=local(d['cat']),desc=local(d['desc']),
                  flags=[n for n in ('legacy','real','naval','island','nomad','nolink') if d.get(n)])
        if k in tactical:card['flags'].append('tactical')
        if k in extra['pools']:
            card['pool']=extra['pools'][k]
        else:
            a=extra['maps'][k]
            card.update(sample(a))
            card['names']=[local(v) for v in a.get('names',['나무','금광','석재 광산','열매 덤불','양','사슴','멧돼지','물고기','유물'])]
        entries.append(card)
    keys={m['key']for m in entries}
    assert len(entries)==len(keys) and set(extra['maps'])|set(extra['pools'])==keys
    for pool in extra['pools'].values():assert pool and set(pool)<=set(extra['maps'])
    assert tactical<=keys
    out=dict(maps=entries,sizes=[x['n']for x in data['setup']['sizes']])
    if key=='realms':
        out['missions']=[]
        pal=extra['maps']['korea']['Pal']
        for i,c in enumerate(data['campaigns']):
            for j,m in enumerate(c['ms']):
                a=extra['missions'][len(out['missions'])]
                assert (a['campaign'],a['title'],a['map'])==(c['name'],m['title'],m['map']) and a['map'] in keys
                w=a['w']
                tiles=base64.b64decode(a['t'])
                # One pixel per mission tile. Keep the mission's own seed and placement.
                out['missions'].append(dict(key='m%d-%d'%(i+1,j+1),camp=local(c['name']),name=local(m['title']),
                    map=m['map'],size=w,civ=local(m.get('periodCivName',m['civName'])),base=a['base'] or [],pic=diagram(w,w,pal,tiles)))
        assert len(out['missions'])==len(extra['missions'])
    else:
        out['shapes']=[]
        out['kinds']=[local(v)for v in data['colony']['continentKinds']]
        out['regionSizes']=data['colony']['continentSizes']
        for i,a in enumerate(extra['continents']):
            colors=[[39,71,96]]+[[93+(j*61)%70,124+(j*31)%68,91+(j*13)%44] for j in range(60)]
            out['shapes'].append(dict(key='land%d'%(i+1),name=local(a['name']),kinds=a['kinds'],coast=a['coast'],routes=a['routes'],
                pic=diagram(a['w'],a['h'],colors,base64.b64decode(a['cells']))))
        out['worlds']=[dict(key=p['key'],name=local(p['name']),desc=local(p['desc']),cat=local(p['cat']),
                       map=extra['merged'].get(p['key'],p['key']))for p in data['planets']]
        assert all(x['map'] in keys for x in out['worlds'])
        out['galaxy']=[dict(p,name=local(p['name']),x=round(p['x'],5),y=round(p['y'],5))for p in extra['planets']]
    out['words']={}
    vocab=[r.split('|') for r in (BASE/'resources.txt').read_text().splitlines()]
    for l in LANGS:
        tr={**data['tr'].get(l,{}),**extra.get('tr',{}).get(l,{})}
        tr.update({row[0]:row[LANGS.index(l)] for row in vocab})
        out['words'][l]=[s if l=='ko' else tr.get(s,s)for s in words]
    return out
def main():
    folder=Path(sys.argv[1])
    output=BASE/'data'
    output.mkdir(exist_ok=True)
    for game in ('realms','cw'):
        data=generate(folder,game)
        data['version']=sys.argv[2 if game=='realms' else 3]
        # Store independent groups, for predictable diffs on map updates.
        for old in output.glob(game+'-*.json'):old.unlink()
        def save(name,value):
            (output/(game+'-'+name+'.json')).write_text(compact(value)+'\n',encoding='utf-8')
        for kind in ('missions','maps','shapes'):
            if kind not in data:continue
            rows=data.pop(kind)
            for i in range(0,len(rows),24):
                save('%s-%03d'%(kind,i//24+1),rows[i:i+24])
        for l,values in data.pop('words').items():save('words-'+l,values)
        save('index',data)
        print(game, sum(f.stat().st_size for f in output.glob(game+'-*')))
if __name__=='__main__':main()
