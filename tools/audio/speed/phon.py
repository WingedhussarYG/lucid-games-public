"""Compare what was said, not how it is spelled: pinyin for Chinese, kana readings for Japanese, letters of the syllable for Korean."""
import unicodedata,difflib
from pypinyin import lazy_pinyin
import pykakasi
K=pykakasi.kakasi()
def plain(s): return "".join(c for c in unicodedata.normalize("NFKC",s).lower() if c.isalnum())
def phon(s,l):
    p=plain(s)
    if l=="zh": return "".join(lazy_pinyin(p))
    if l=="ja": return "".join(x["hepburn"] for x in K.convert(p)).replace("ou","o").replace("oo","o").replace("uu","u").replace("'","")
    if l=="ko":
        o=[]; q=[ord(c)-0xAC00 if "가"<=c<="힣" else None for c in p]
        for i,k in enumerate(q):
            if k is None: o.append(p[i]); continue
            a,v,t=k//588,k%588//28,k%28; n=q[i+1] if i+1<len(q) else None
            tail={1:0,2:1,4:2,7:3,8:5,16:6,17:7,19:9,20:10,22:12,23:14,24:15,25:16,26:17}
            # the final consonant slides over to an empty or h- syllable, as it does in speech
            if t in tail and n is not None and n//588 in (11,18): q[i+1]=n%588+588*tail[t]; t=0
            o.append(f"{'gGndDrmbBsS_jJckpt h'[a] if a<18 else 'h'}{chr(97+v)}{'' if a!=11 else ''}{'' if not t else chr(65+t)}".replace("_",""))
        return "".join(o)
    return p
def alike(a,b,l): return max(difflib.SequenceMatcher(None,plain(a),plain(b),autojunk=False).ratio(),difflib.SequenceMatcher(None,phon(a,l),phon(b,l),autojunk=False).ratio())
