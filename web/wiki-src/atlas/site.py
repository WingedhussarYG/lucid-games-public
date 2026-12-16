"""Static pages for the deployed wiki and one self-contained offline copy."""
import base64,html,json,re,sys
from pathlib import Path
HERE=Path(__file__).resolve().parent
DATA=HERE/'data'
GAMES={'realms':'world-of-realms','cw':'colliding-worlds'}
LANGS='ko en ja zh es fr de'.split()

def bundle():
    labels={}
    for line in (HERE/'labels.txt').read_text().splitlines():
        k,*values=line.split('|')
        if k in labels or len(values)!=len(LANGS):raise ValueError(k)
        labels[k]=dict(zip(LANGS,values))
    result={'labels':labels,'slugs':GAMES}
    for g in GAMES:
        def read(k):return json.loads((DATA/(g+'-'+k+'.json')).read_bytes())
        d=read('index')
        d['words']={l:read('words-'+l)for l in LANGS}
        for group in ['maps','missions','shapes']:
            d[group]=[x for p in sorted(DATA.glob(g+'-'+group+'-*.json'))for x in json.loads(p.read_bytes())]
        keys={x['key']for x in d['maps']}
        if not keys or len(keys)!=len(d['maps']):raise ValueError(g)
        for m in d['maps']:
            if not re.fullmatch('[a-z0-9_-]+',m['key']):raise ValueError(m['key'])
            if 'pool'in m:
                if not set(m['pool'])<=keys:raise ValueError(m['key'])
            elif len(m['start'])!=8 or len(m['counts'])!=9 or not m['pic']:raise ValueError(m['key'])
        for m in d['missions']:
            if m['map'] not in keys:raise ValueError(m['map'])
        result[g]=d
    return result

def models(dest=None):
    # The playable map and the terrain diagram both use the same 144-tile sample.
    result={}
    for path in sorted((HERE/'landmarks').glob('*.webp')):
        key,kind,*variant=path.stem.split('-')
        label='model_'+kind+('_'+variant[0] if kind=='14' else '')
        if dest:
            (dest/path.name).write_bytes(path.read_bytes())
            src='/wiki/maps/landmarks/'+path.name
        else:
            src='data:image/webp;base64,'+base64.b64encode(path.read_bytes()).decode()
        result.setdefault(key,[]).append(dict(kind=int(kind),label=label,src=src))
    return result

def write(dest,offline=None):
    b=bundle()
    def payload():return 'const ATLAS='+json.dumps(b,ensure_ascii=False,separators=(',',':')).replace('<','\\u003c')+';'
    css=(HERE/'atlas.css').read_text()
    js=(HERE/'atlas.js').read_text()
    def doc(title,body,extra,footer):
        return ('<!doctype html><html lang="ko"><head><meta charset="UTF-8"><meta name="viewport" content="width=device-width,initial-scale=1">'
                '<meta name="robots" content="noindex,nofollow"><title>'+html.escape(title)+' · Lucid Games</title>'+extra+
                '</head><body><div id="atlas">'+body+'</div>'+footer+'</body></html>')
    if offline:
        b['cw']['models']=models()
        Path(offline).write_text(doc('전장 지도첩','<noscript>JavaScript를 켜 주세요.</noscript>','<style>'+css+'</style>',
            '<script>const LOCAL=true;'+payload()+'</script><script>'+js+'</script>'),encoding='utf-8')
    if not dest:return
    dest=Path(dest)
    dest.mkdir(exist_ok=True,parents=True)
    (dest/'atlas.css').write_text(css)
    (dest/'landmarks').mkdir(exist_ok=True)
    b['cw']['models']=models(dest/'landmarks')
    for key,entries in b['cw']['models'].items():
        if key not in {x['key'] for x in b['cw']['maps']} or 'site_'+key not in b['labels']:
            raise ValueError('Missing map or note for '+key)
        for row in entries:
            if row['label'] not in b['labels']:raise ValueError(row['label'])
    (dest/'data.js').write_text(payload())
    (dest/'atlas.js').write_text(js)
    def page(key,title,body):
        p=dest/key
        p.mkdir(exist_ok=True,parents=True)
        h='<link rel="stylesheet" href="/wiki/maps/atlas.css"><link rel="icon" href="/_site/art/mark.svg">'
        s='<script>const LOCAL=false;</script><script src="/wiki/maps/data.js"></script><script src="/wiki/maps/atlas.js"></script>'
        (p/'index.html').write_text(doc(title,'<main class="fallback"><h1>'+html.escape(title)+'</h1>'+body+'</main>',h,s))
    page('','전장 지도첩',''.join('<p><a href="'+slug+'/">'+b['labels'][g]['ko']+'</a></p>'for g,slug in GAMES.items()))
    for g,slug in GAMES.items():
        data=b[g]
        ko=data['words']['ko']
        cover=next(x for x in data['maps'] if x['key']==('korea' if g=='realms' else 'p_buturov'))
        (dest/(g+'.png')).write_bytes(base64.b64decode(cover['pic']))
        title=b['labels'][g]['ko']
        index=[]
        for x in data['maps']+data['missions']+data['shapes']:
            k=x['key']
            name=ko[x['name']]
            if 'camp'in x:name=ko[x['camp']]+' · '+name
            desc=ko[x['desc']] if 'desc'in x else ''
            index.append('<li><a href="./'+k+'/">'+html.escape(name)+'</a></li>')
            body='<p>'+html.escape(desc)+'</p>'
            if k in data.get('models',{}):body+='<p>'+html.escape(b['labels']['site_'+k]['ko'])+'</p>'
            if 'pic'in x:body+='<img width="480" style="max-width:100%" alt="'+html.escape(name)+'" src="data:image/png;base64,'+x['pic']+'">'
            if 'pool'in x:body+=''.join('<p><a href="../'+v['key']+'/">'+html.escape(ko[v['name']])+'</a></p>' for v in data['maps'] if v['key']in x['pool'])
            page(slug+'/'+k,name+' · '+title,body+'<p><a href="../">'+title+'</a></p>')
        if g=='cw':page(slug+'/galaxy',title+' · 은하 정복','<a href="../">'+title+'</a>')
        page(slug,title+' · 전장 지도첩','<ul>'+''.join(index)+'</ul>')
if __name__=='__main__':write(sys.argv[1],sys.argv[2] if len(sys.argv)>2 else None)
