import torch
class Packed(torch.nn.Module):
    """A Linear whose weight is laid out for the CPU once, instead of on every call. Same numbers, same precision."""
    def __init__(s,l,b):
        super().__init__(); w=l.weight.data
        s.p=torch.ops.mkldnn._reorder_linear_weight(w,b); s.bias=None if l.bias is None else l.bias.data; s.in_features=l.in_features; s.out_features=l.out_features; s.weight=w[:0]
    def forward(s,x): return torch.ops.mkldnn._linear_pointwise(x.contiguous(),s.p,s.bias,"none",[],"")
def pack(m,b=40):
    n=0
    for k,c in list(m.named_children()):
        if type(c) is torch.nn.Linear and c.weight.numel()>4096: setattr(m,k,Packed(c,b)); n+=1
        else: n+=pack(c,b)
    return n
