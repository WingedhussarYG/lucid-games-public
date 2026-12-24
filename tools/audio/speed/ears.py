"""Batched listening: several short clips, each with its own language, in one short window."""
import numpy as np, librosa
from faster_whisper.audio import pad_or_trim
from faster_whisper.transcribe import get_ctranslate2_storage
def listen(ear,clips,B=10):
    """clips: [(wave 16 kHz, language)] -> [text]"""
    out=[None]*len(clips); order=sorted(range(len(clips)),key=lambda i:len(clips[i][0])); tk=ear.hf_tokenizer; tid=tk.token_to_id
    for a in range(0,len(order),B):
        ix=order[a:a+B]; n=int(min(3000,max(len(clips[i][0]) for i in ix)//160+300)); n+=n%2
        f=np.stack([pad_or_trim(ear.feature_extractor(clips[i][0]),n) for i in ix]); e=ear.model.encode(get_ctranslate2_storage(f))
        p=[[tid("<|startoftranscript|>"),tid(f"<|{clips[i][1]}|>"),tid("<|transcribe|>"),tid("<|notimestamps|>")] for i in ix]
        for i,r in zip(ix,ear.model.generate(e,p,beam_size=2,max_length=120,suppress_blank=True)): out[i]=tk.decode([t for t in r.sequences_ids[0] if t<tid("<|endoftext|>")]).strip()
    return out
