import sys
from band import *

def azure():
    """푸른 수평선: 6/8, D major then E major. One unit is an eighth."""
    s=Score(330,11); s.bar=6
    A1="a4/2 d5/1 d5/2 e5/1 | f#5/2 e5/1 f#5/2 a5/1 | b5/3 a5/2 g5/1 | a5/3 e5/3 | f#5/2 g5/1 a5/2 f#5/1 | d5/3 b4/2 d5/1 | e5/2 f#5/1 g5/2 e5/1 | d5/5 r/1"
    A2="a4/2 d5/1 d5/2 e5/1 | f#5/2 e5/1 f#5/2 a5/1 | b5/3 a5/2 g5/1 | c#6/3 b5/2 a5/1 | b5/2 a5/1 g5/2 b5/1 | a5/2 f#5/1 d5/3 | e5/2 d5/1 e5/2 c#5/1 | d5/6"
    CA1="D D G A D Bm G:3 A7:3 D"; CA2="D D G A G D/F# Em:3 A7:3 D"
    B="d6/4 b5/2 | a5/6 | g5/4 b5/2 | a5/3 e5/3 | b5/3 c#6/1.5 d6/1.5 | a5/4 f#5/2 | g5/3 g#5/3 | a5/6 | d6/3 b5/3 | c#6/3 a5/3 | a5/2 b5/1 c#6/3 | d6/4 b5/2 | b5/3 d6/3 | e6/3 c#6/3 | d6/6 | d6/3 r/3"
    CB="G D/F# Em A G D/F# Em:3 E7:3 A G A F#m Bm G Em:3 A7:3 D D"
    # call of the horn over a waking sea
    s.pads(["vntr","vatr","vntr"],0,"D G/D D A7",54,floor=57); s.bass("cb",0,"D D D D",60); s.arp("harp",0,"D G D A",56,"0 1 2 3 4 5",1,floor=50)
    s.mel(["horn",("horn",-5,-14)],0,"a3/2 d4/1 d4/3 | e4/2 f#4/1 g4/3 | a4/6 | a4/3 r/3",84); s.mel("glock",12,"a5/1 d6/1 f#6/1 a6/3 | r/6",46); s.roll("timp",18,6,45,30,84); s.hit("kit",22,1,"..",1,57,50)
    # the tune, light on its feet
    t=24
    jig=[(0,1.6,0),(3,1.6,7)]
    for part,(m,c) in enumerate(((A1,CA1),(A2,CA2))):
        u=t+48*part; s.bass("pizzb",u,c,78,pat=jig); s.arp("guitar",u,c,58,"0 2 3 1 2 3",1,floor=50); s.arp("harp",u,c,48,"0 2 4 3 2 1",1,floor=62)
        s.mel("flute",u,m,86,12); s.mel("violin",u,m,82); s.hit("kit",u,8,"6.35.3",1,54,60); s.hit("taiko",u,8,"5..3..",1,50,46)
        if part: s.pads(["va","vn2"],u,c,50); s.mel("clar",u,"f#4/6 a4/6 g4/6 e4/3 g4/3 g4/6 f#4/6 g4/3 g4/3 f#4/6",60); s.roll("timp",u+42,6,45,30,76)
    # full strings and horns
    t=120
    for part,(m,c) in enumerate(((A1,CA1),(A2,CA2))):
        u=t+48*part; s.crash(u,78 if part else 92); s.mel(["vn1",("vn1f",0,-6),("vn2",-12,-2)],u,m,92); s.mel("oboe",u,m,72); s.bass("vc",u,c,78,floor=40); s.bass("cb",u,c,80,pat=jig)
        s.arp("vaf",u,c,58,"0 1 2 1 2 1",1,floor=50,hold=.7); s.arp("guitar",u,c,60,"0 2 3 1 2 3",1,floor=50)
        s.mel("horn",u,"a4/3 f#4/3 | d4/3 f#4/3 | g4/3 b4/3 | c#5/3 a4/3 | f#4/3 a4/3 | f#4/3 d4/3 | b4/3 a4/3 | a4/6" if not part else "f#4/3 a4/3 | d5/6 | b4/3 d5/3 | e5/3 c#5/3 | d5/3 b4/3 | a4/6 | g4/3 g4/3 | f#4/6",72)
        s.hit("kit",u,8,"7.46.4",1,54,64); s.hit("taiko",u,8,"8..5.3",1,48,70); s.timp(u,c,70,"8.....",1); s.hit("kit",u,8,"5.35.3",1,38,40)
    s.roll("timp",210,6,43,30,86); s.arp("harp",213,"G:3",70,"0 1 2 3 4 5 6 7 8",.334,floor=43)
    # the horizon opens
    t=216; s.crash(t,84)
    s.mel(["vn1",("vn2",-12,-3),("violin",0,-10)],t,B,94); s.pads(["va","vn2","aah"],t,CB,62,floor=55); s.bass("vc",t,CB,76,floor=40); s.bass("cb",t,CB,76)
    s.arp("harp",t,CB,62,"0 1 2 3 4 3",1,floor=50); s.timp(t,CB,56,"7.....",1)
    s.mel(["horn"],t,"r/6 f#4/2 a4/1 d5/3 | r/6 e4/2 a4/1 c#5/3 | r/6 f#4/2 a4/1 d5/3 | r/6 e4/2 a4/1 c#5/1.5 e5/1.5 | b4/6 a4/6 a4/6 b4/6 b4/6 b4/3 a4/3 a4/6 f#4/6",80)
    s.mel("flute",t+48,"d6/3 b5/3 | c#6/3 a5/3 | a5/2 b5/1 c#6/3 | d6/4 b5/2 | b5/3 d6/3 | e6/3 c#6/3 | d6/6 | d6/3 r/3",70)
    # lift to E
    t=312; s.pads(["vntr","vatr","vntr"],t,"A/E B/E E/B B7",62,floor=57); s.bass("cb",t,"A/E B/E E/B B7",70); s.bass("vcf",t,"A/E B/E E/B B7",70,floor=40,pat=[(k,.8,0) for k in range(6)])
    s.mel(["tpt",("horn",-12,4)],t,"e4/2 a4/1 a4/3 | f#4/2 b4/1 b4/3 | g#4/2 b4/1 e5/3 | d#5/2 f#5/1 b5/3",80); s.roll("timp",t+12,12,47,30,104); s.hit("kit",t+12,2,"4 45 567 8",1,38,70)
    s.swell(["vntr","vatr"],t,t+24,70,124)
    t=336
    for part,(m,c) in enumerate(((A1,CA1),(A2,CA2))):
        u=t+48*part; s.crash(u,104); s.mel(["vn1",("vn1f",0,-4),("vn2",-12,0),("flute",12,-10),("picc",12,-16)],u,m,104,2); s.mel([("tpt",0,-4),("horn",-12,4)],u,m,90,2)
        s.pads(["tbn","tbn","aah"],u,c,70,2,floor=47); s.bass("vc",u,c,86,2,floor=40); s.bass("cb",u,c,90,2,pat=jig); s.bass("tuba",u,c,74,2,floor=33)
        s.arp("vaf",u,c,70,"0 1 2 1 2 1",1,2,floor=50,hold=.7); s.arp("harp",u,c,64,"0 2 4 3 2 1",1,2,floor=62)
        s.hit("kit",u,8,"8.57.5",1,54,72); s.hit("taiko",u,8,"9..6.4",1,46,88); s.timp(u,c,88,"9..5..",1,2); s.hit("kit",u,8,"6.46.4",1,38,56)
    # land
    t=432; s.crash(t,108); s.roll("timp",t,10,40,60,104); s.pads(["vn1","vn2","va","tbn","tbn","aah"],t,"A/E E:12",98,floor=50); s.bass("cb",t,"E:18",96); s.bass("tuba",t,"E:18",84,floor=33)
    s.mel([("tpt",0,0),("horn",-12,6)],t,"e5/2 f#5/1 a5/3 | g#5/11",96); s.arp("harp",t+6,"E:6",86,"0 1 2 3 4 5 6 7 8 9 10 11",.5,floor=40); s.crash(t+17,112); s.add("timp",t+17,3,40,112)
    render(s,"01_azure_푸른수평선",t+21,.4,2.6)

def bluewater():
    """함대 결전: D minor, 4/4 at 132."""
    s=Score(132,12); s.bar=4
    CA="Dm Bb F C Dm Bb Gm A"; CB="Bb C Dm Dm/F Gm Eb A7 A"
    A="d4/3 a4/1 | bb4/1.5 a4/.5 f4/2 | c5/3 a4/1 | g4/3 e4/1 | f4/1 g4/1 a4/1 d5/1 | f5/1.5 e5/.5 d5/2 | bb4/1 d5/1 g5/1.5 f5/.5 | e5/2 c#5/2"
    B="f5/2 d5/2 | g5/2 e5/2 | a5/3 g5/1 | f5/4 | bb5/2 a5/1 g5/1 | g5/2 bb5/2 | a5/3 g5/1 | a5/2 c#6/2"
    O="0 0 7 0 0 8 0 0 7 0 0 5 0 T 0 2"; ac=(0,2,5,8,11,13); snare="7.45 .4 7. 4.7. 4546"
    def drive(t,ch,v,hi=True,tr=0):
        s.ost("vcf",t,ch,v,O,.25,tr,36,ac); s.ost("vaf",t,ch,v-8,O,.25,tr,48,ac)
        if hi: s.ost("vn2f",t,ch,v-16,"12 - 7 12 - 7 12 - 7 12 - 7 12 - 7 -",.25,tr,48,(0,6,12))
    # sonar in the dark
    t=0; ch="Dm Dm Dm Dm Bb/D Bb/D Gm/D A/D"; s.bass("cb",t,ch,66,floor=26); s.bass("cello",t,"Dm:16 Bb/D:8 Gm/D:8",52,floor=38); s.pads(["vatr","vntr"],16,"Bb Bb Gm A",38,floor=57)
    for k in range(4): s.add("vibe",k*8,6,86,74); s.add("vibe",k*8+.75,4,86,44); s.add("vibe",k*8+1.5,4,86,28); s.add("agogo",k*8+4,2,38,34)
    s.mel("clar",8,"d4/3 e4/1 | f4/4 | r/4 | d4/2 f4/2 | g4/3 f4/1 | e4/4",70); s.hit("kit",16,4,"3.... ...3.. .2.3.",.25,38,40); s.roll("timp",24,8,38,18,84); s.swell(["vatr","vntr"],16,32,60,126)
    # engines
    t=32; s.crash(t,88); drive(t,"Dm Dm Bb C",78,False); s.bass("cbf",t,"Dm Dm Bb C",86,pat=[(0,.8,0),(1.25,.4,0),(2,.8,0),(3.25,.4,0)]); s.hit("kit",t,4,snare,.25,38,52); s.hit("taiko",t,4,"9....5..8....6..",.25,45,92)
    for k in range(4): s.add("agogo",t+k*4+2,1,40,70)
    s.mel(["tbn",("tuba",-12,-6)],t+8,"bb3/3 d4/1 | c4/2 e4/2",84)
    # the fleet
    t=48; s.crash(t,100); drive(t,CA,80,False); s.bass("cbf",t,CA,88,pat=[(0,.8,0),(1.25,.4,0),(2,.8,0),(3.25,.4,0)]); s.mel(["horn",("horn",0,-8)],t,A,100); s.mel("tbn",t,A,74,-12)
    s.hit("kit",t,8,snare,.25,38,58); s.hit("taiko",t,8,"9....5..8....6..",.25,45,96); s.timp(t,CA,78,"9...",1); s.pads(["vatr","vntr"],t,CA,44,floor=58)
    t=80; s.crash(t,100); drive(t,CA,86); s.bass("cbf",t,CA,92,pat=[(0,.8,0),(1.25,.4,0),(2,.8,0),(3.25,.4,0)]); s.mel([("vn1",12,0),("vn1f",12,-6),("horn",0,-2)],t,A,100); s.pads(["tbn","tbn","tbn"],t,CA,70,floor=48); s.bass("tuba",t,CA,74,floor=33)
    s.hit("kit",t,8,snare,.25,38,64); s.hit("taiko",t,8,"9..5.5..8....678",.25,45,100); s.timp(t,CA,86,"9..6",1); s.mel("tpt",t+16,"r/2 a4/.5 a4/.5 d5/1 | r/2 bb4/.5 bb4/.5 f5/1 | r/2 g4/.5 bb4/.5 d5/1 | e5/.5 e5/.5 e5/1 a5/2",86)
    for k in range(8): s.add("agogo",t+k*4+2,1,40,74)
    # contact lost: everything drops to a pulse
    t=112; s.crash(t,92); ch="Dm Dm Eb/D Eb/D Dm Dm"; s.ost("pizz",t,ch,58,O,.25,0,48,ac,.8); s.bass("cb",t,ch,56,floor=26); s.pads(["vatr","vntr"],t,ch,42,floor=60)
    for k in range(3): s.add("vibe",t+k*8,6,86,80); s.add("vibe",t+k*8+.75,4,86,46)
    s.mel("cello",t+4,"a3/3 bb3/1 | g3/4 | bb3/3 a3/1 | f3/4",72); s.hit("kit",t+8,4,"3..3 ..3. 3..3 2345",.25,38,50); s.roll("timp",t+16,8,38,24,106); s.swell(["vatr","vntr"],t+8,t+24,70,127)
    # high and desperate
    t=136; s.crash(t,104); drive(t,CB,82,False); s.bass("cbf",t,CB,90,pat=[(0,1.6,0),(2,1.6,0)]); s.mel(["vn1",("vn2",-12,0),("violin",0,-12)],t,B,102); s.pads(["horn","horn","aah"],t,CB,68,floor=52); s.timp(t,CB,76,"8..5",1); s.hit("taiko",t,8,"9.....6.8.....6.",.25,45,88)
    s.hit("kit",t,8,"5...5.4.5...5.45",.25,38,54)
    t=168; s.crash(t,108); drive(t,CB,88); s.bass("cbf",t,CB,94,pat=[(0,.8,0),(1.25,.4,0),(2,.8,0),(3.25,.4,0)]); s.mel(["vn1",("vn1f",0,-3),("vn2",-12,0),("tpt",-12,-6)],t,B,106); s.pads(["tbn","tbn","horn","aah"],t,CB,76,floor=48); s.bass("tuba",t,CB,80,floor=33)
    s.hit("kit",t,8,snare,.25,38,70); s.hit("taiko",t,8,"9..5.6..9..5.678",.25,45,106); s.timp(t,CB,92,"9.67",1)
    for k in range(8): s.add("agogo",t+k*4+2,1,40,80)
    # the flagship turns: theme up a third in F minor
    t=200; s.crash(t,116); drive(t,CA,92,True,3); s.bass("cbf",t,CA,98,3,pat=[(0,.8,0),(1.25,.4,0),(2,.8,0),(3.25,.4,0)]); s.mel(["horn",("tpt",0,-2),("tbn",-12,0)],t,A,108,3); s.mel(["vn1",("vn1f",0,-4)],t,A,106,15); s.pads(["aah","aah","aah"],t,CA,84,3,floor=58); s.bass("tuba",t,CA,84,3,floor=33)
    s.hit("kit",t,8,snare,.25,38,76); s.hit("taiko",t,8,"9.65.6..9..5.678",.25,45,112); s.timp(t,CA,98,"9678",1,3); s.crash(t+16,108)
    t=232; hits=[0,.75,1.5,2.5,3,3.5,4]
    for k in hits:
        d=.35 if k<4 else 3
        for i,p in (("vn1f",80),("vn2f",77),("vaf",65),("vcf",53),("cbf",29),("tbn",53),("tbn",60),("horn",65),("tpt",72),("tuba",41)): s.add(i,t+k,d,p,112)
        s.add("timp",t+k,.5,41,112); s.add("gran",t+k,.6,40,104)
    s.crash(t+4,118); s.roll("timp",t+4,2.5,41,110,60)
    render(s,"02_bluewater_함대결전",t+7,.32,2.0)

def chronica():
    """별의 성가: D lydian colours, slow 4/4."""
    s=Score(80,13); s.bar=4
    P1="f#5/3 e5/1 | d5/2 c#5/1 a4/1 | b4/3 d5/1 | e5/4 | f#5/2 a5/2 | e5/2 c#5/2 | d5/2 f5/2 | g5/2 e5/1 d5/1"; C1="DM9 Bm9 GM7 As4 DM9 F#m7 BbM7 C9"
    P2="f#5/3 g5/1 | a5/2 f#5/1 d5/1 | b5/3 a5/1 | g5/2 f#5/2 | e5/2 a5/2 | f#5/3 d5/1 | e5/2 d5/2 | d5/4"; C2="DM9 Bm9 GM7#11 Em9 F#m7 GM9 As4:2 A7:2 D"
    up="0 2 4 5 7 5 4 2"; star="4 6 8 7 9 8 6 5"
    def sky(t,ch,v,tr=0): s.pads(["vntr","vn1","vn2","va"],t,ch,v,tr,floor=62); s.bass("cb",t,ch,v+4,tr); s.bass("organ",t,ch,v-4,tr,floor=36)
    # one star, then many
    sky(0,"DM9 GM7#11/D DM9 GM7#11/D",36); s.arp("cel",0,"DM9:16",44,"9 - - 6 - - 8 - - - 7 - - 4 - -",.5,floor=62,hold=3); s.arp("harp",8,"DM9 GM7#11",48,up,.5,floor=50,hold=2.5); s.swell(["vntr","vn1","vn2","va"],0,16,50,108)
    s.mel("glock",4,"a6/2 r/2 e6/2 r/2 f#6/3 r/1",38)
    # the hymn
    t=16; sky(t,C1,44); s.arp("harp",t,C1,54,up,.5,floor=50,hold=2.5); s.mel(["ooh",("vox",0,-16)],t,P1,84); s.arp("cel",t,C1,34,"- - 8 - - 6 - 9",.5,floor=62,hold=3); s.mel("ooh",t,"a4/4 a4/2 f#4/2 | g4/4 | a4/4 | a4/4 | a4/4 | a4/2 bb4/2 | c5/4",60)
    t=48; sky(t,C2,52); s.arp("harp",t,C2,58,up,.5,floor=50,hold=2.5); s.mel(["ooh",("flute",0,-14),("vox",0,-14)],t,P2,88); s.mel("aah",t,"d5/4 c#5/4 d5/4 b4/4 c#5/4 b4/4 a4/2 g4/2 f#4/4",66); s.mel("cello",t,"a3/4 | d4/3 c#4/1 | b3/2 d4/2 | e4/4 | c#4/2 e4/2 | d4/4 | d4/2 c#4/2 | a3/4",70)
    s.arp("cel",t,C2,38,"- 9 8 - - 6 - 9",.5,floor=62,hold=3)
    # between the stars: thirds that never settle
    t=80; ch="FM7 FM7 AbM7 AbM7 BM7 BM7 Em9 A7"; sky(t,ch,46); s.arp("vibe",t,ch,54,"0 2 4 6 5 3 1 -",.5,floor=57,hold=3); s.arp("cel",t,ch,46,star,.25,floor=62,hold=1.2)
    s.mel(["flute"],t,"a5/3 g5/1 | e5/4 | g5/3 eb5/1 | c5/4",78); s.mel(["cor"],t+16,"d#5/3 c#5/1 | a#4/4 | b4/2 d5/2 | c#5/2 e5/2",80); s.mel(["horn"],t+16,"r/8 | g4/2 b4/2 | a4/4",66)
    s.roll("timp",t+28,4,45,16,92); s.swell(["vntr","vn1","vn2","va"],t+24,t+32,84,127); s.arp("harp",t+30,"A7:2",74,"0 1 2 3 4 5 6 7 8 9 10 11 12 13 14 15",.125,floor=45,hold=2)
    # the light arrives
    t=112; s.crash(t,86); s.bass("cb",t,C1+" "+C2,78); s.bass("organ",t,C1+" "+C2,74,floor=36); s.bass("vc",t,C1+" "+C2,78,floor=40); s.pads(["aah","aah","va","vn2"],t,C1+" "+C2,78,floor=55); s.pads(["horn","tbn","tbn"],t,C1+" "+C2,60,floor=48)
    s.mel([("vn1",12,0),("vn2",0,2),("ooh",0,4),("aah",0,2)],t,P1,98); s.mel([("vn1",12,2),("vn2",0,4),("ooh",0,4),("aah",0,4),("horn",-12,-8)],t+32,P2,102); s.arp("harp",t,C1+" "+C2,72,up,.5,floor=50,hold=2); s.arp("cel",t,C1+" "+C2,54,star,.25,floor=62,hold=1)
    s.timp(t,C1+" "+C2,72,"8...",1); s.crash(t+32,92); s.mel("tub",t,"d5/16 | d5/12 c5/4 | d5/16 | a4/12 d5/4",70); s.roll("timp",t+28,4,48,24,92)
    # it leaves the way it came
    t=176; sky(t,"GM7#11/D DM9 GM7#11/D D",44); s.swell(["vntr","vn1","vn2","va"],t,t+16,110,40); s.mel("ooh",t,"b4/4 | a4/4 | r/8",64); s.mel("glock",t+4,"f#6/2 e6/2 a6/4",40); s.arp("harp",t,"GM7#11 DM9",50,up,.5,floor=50,hold=3); s.arp("cel",t+8,"DM9:8",38,"4 - 6 - 7 - 8 - - 9 - - - - - -",.5,floor=62,hold=4)
    render(s,"03_chronica_별의성가",t+17,.62,5.2)

def realms():
    """왕국의 세계, 서유럽: the game's own dorian tune (seeds 199 and 144), harpsichord and orchestra, 96 bpm."""
    s=Score(98,14); s.bar=4
    A="f5/1 g5/1 a5/2 | g5/.5 e5/.5 f5/1 g5/2 | e5/1 d5/.5 e5/.5 c5/1 d5/1 | d5/1 e5/1 a5/2 | f5/1 g5/1 a5/2 | g5/.5 e5/.5 f5/1 g5/2 | a5/.5 b5/.5 d6/.5 c6/.5 a5/1 f5/1 | d5/4"
    CA="Dm C Am:2 C:2 Dm Dm C F Dm"
    B="d5/1.5 g5/.5 a5/2 | c6/1.5 a5/.5 e5/2 | f5/1.5 g5/.5 f5/1 g5/1 | a5/1.5 f5/.5 c5/1 e5/1 | d5/1.5 g5/.5 a5/2 | c6/1.5 a5/.5 e5/2 | c5/.5 b4/.5 b4/1 c5/2 | d5/4"
    CB="Dm Am F F:2 C:2 Dm Am G:2 C:2 D5"
    # lower voice that moves in fourths and fifths under the tune, like old parallel singing
    A5="a4/1 c5/1 d5/2 | c5/.5 a4/.5 a4/1 c5/2 | a4/1 a4/1 g4/1 g4/1 | f4/1 a4/1 d5/2 | a4/1 c5/1 d5/2 | c5/.5 a4/.5 a4/1 c5/2 | c5/1 a4/1 f4/1 a4/1 | a4/4"
    run="0 2 3 2 4 3 2 1"; estampie="8..5 6.5. 8.55 6.5."
    def cemb(t,m,ch,v,orn=False,who="cemb",tr=0):
        s.mel(who,t,m,v,tr,.98)
        for a,d,c in s.chords(ch): # left hand: rolled fifth then a walking tenor
            r=low(c["root"]+tr,41); q=c["q"][1] if len(c["q"])>2 else 7
            for k,iv in enumerate((0,7,12)): s.add(who,t+a+k*.035,min(d,1.9),r+iv,v-12)
            for x,iv in ((1,7),(1.5,12),(2,12+q),(2.5,12),(3,7),(3.5,12)):
                if x<d: s.add(who,t+a+x,.55,r+iv,v-20)
        if orn:
            for a,p in ((2,69+12),(6,67+12),(14,69+12)): # mordents on the long notes
                for k,iv in enumerate((0,2,0)): s.add(who,t+a+k*.09,.1,p+tr+iv,v-6)
    # alone in the hall
    for k,p in enumerate((38,45,50,57,62,65,69,74,77,81)): s.add("cembd",.0+k*.11,4-k*.11,p,82)
    s.mel("cembd",2,"a5/.5 g5/.5 f5/.5 e5/.5 | d5/.5 e5/.5 f5/.5 d5/.5 e5/.5 c5/.5 a4/1",76,0,.98)
    t=8; cemb(t,A,CA,84,True)
    # recorder and lute join, low strings hold the open fifth
    t=40; s.mel("rec",t,A,84); s.arp("lute",t,CA,66,run,.5,floor=50); s.arp("cemb",t,CA,58,"0 - 2 - 3 - 2 -",.5,floor=50); s.bass("vc",t,"D5 D5 D5 D5 D5 D5 D5 D5",48,floor=38); s.bass("va",t,"A5 A5 A5 A5 A5 A5 A5 A5",44,floor=55); s.hit("kit",t,8,"6..3 4.3. 6.33 4.3.",.25,54,50); s.hit("taiko",t,8,"7.....4.6...4...",.25,52,50)
    # second tune: harpsichord leads, strings answer
    t=72; cemb(t,B,CB,88,False,"cembd"); s.pads(["vn2","va"],t,CB,50,floor=55); s.bass("vc",t,CB,60,floor=38); s.bass("pizzb",t,CB,66,pat=[(0,.9,0),(2,.9,7)]); s.mel("oboe",t+16,"d5/1.5 g5/.5 a5/2 | c6/1.5 a5/.5 e5/2 | c5/.5 b4/.5 b4/1 c5/2 | d5/4",74); s.hit("kit",t,8,"5..3 4.3. 5.33 4.3.",.25,54,46)
    # the procession: drums, shawm, horns in fifths
    t=104; s.crash(t,82); s.mel(["shawm",("rec",0,2),("vn1",0,-4)],t,A,90); s.mel([("horn",0,0),("vn2",0,-4)],t,A5,80); s.arp("cembd",t,CA,80,"0 2 3 4 3 2 3 2",.5,floor=50); s.bass("vcf",t,CA,80,floor=38,pat=[(0,.9,0),(1,.4,7),(1.5,.4,12),(2,.9,0),(3,.4,7),(3.5,.4,7)]); s.bass("cb",t,CA,76); s.hit("taiko",t,8,estampie,.25,48,80); s.hit("kit",t,8,"6.45 5.4. 6.45 5.45",.25,38,46); s.hit("kit",t,8,"7..4 6.4. 7.44 6.4.",.25,54,58)
    # harpsichord alone with a cello: the quiet before the feast
    t=136; ch="Bb F Gm Dm Bb F Em:2 A:2 D5"; s.arp("cemb",t,ch,76,"0 2 3 4 5 4 3 2",.25,floor=50,hold=.5); s.mel("cello",t,"d4/2 f4/2 | a4/3 g4/1 | bb4/2 a4/1 g4/1 | a4/4 | d4/2 f4/2 | c5/3 a4/1 | g4/2 e4/2 | d4/4",84); s.pads(["vntr","vatr"],t+16,"Bb F Em:2 A:2 D5",44,floor=60); s.roll("timp",t+28,4,38,20,92); s.hit("kit",t+28,1,"3.3.4455 5566 6778",.25,38,60)
    # the whole castle
    t=168; s.crash(t,104); s.mel(["vn1",("vn1f",0,-4),("flute",12,-8),("tpt",0,-8)],t,A,104); s.mel([("horn",0,2),("vn2",0,0),("aah",0,-4)],t,A5,90); s.arp("cembd",t,CA,96,"0 2 3 4 5 4 3 2",.25,floor=50,hold=.4); s.arp("cemb",t,CA,84,"3 4 5 6 7 6 5 4",.25,floor=50,hold=.4); s.bass("vcf",t,CA,90,floor=38,pat=[(0,.9,0),(1,.4,7),(1.5,.4,12),(2,.9,0),(3,.4,7),(3.5,.4,7)]); s.bass("cb",t,CA,88); s.pads(["tbn","tbn"],t,CA,64,floor=48); s.bass("tuba",t,CA,64,floor=33)
    s.timp(t,CA,84,"9.57",1); s.hit("taiko",t,8,estampie,.25,48,92); s.hit("kit",t,8,"7.56 6.5. 7.56 6.56",.25,38,48); s.hit("kit",t,8,"8..5 7.5. 8.55 7.5.",.25,54,52)
    t=200; s.crash(t,104); s.mel(["vn1",("vn1f",0,-4),("shawm",0,-6),("tpt",0,-8),("vn2",-12,0)],t,B,106); s.pads(["horn","tbn","tbn","aah"],t,CB,74,floor=50); s.arp("cembd",t,CB,98,"0 2 3 4 5 4 3 2",.25,floor=50,hold=.4); s.arp("cemb",t,CB,86,"3 4 5 6 7 6 5 4",.25,floor=50,hold=.4); s.bass("vcf",t,CB,90,floor=38,pat=[(0,.9,0),(1,.4,7),(1.5,.4,12),(2,.9,0),(3,.4,7),(3.5,.4,7)]); s.bass("cb",t,CB,88); s.bass("tuba",t,CB,68,floor=33)
    s.timp(t,CB,86,"9.57",1); s.hit("taiko",t,8,estampie,.25,48,94); s.hit("kit",t,8,"7.56 6.5. 7.56 6.56",.25,38,56); s.hit("kit",t,8,"8..5 7.5. 8.55 7.5.",.25,54,52); s.mel("tub",t,"d5/16 d5/12 d5/4",60)
    # and the harpsichord has the last word
    t=232; s.crash(t,96); s.pads(["vn1","vn2","va","horn"],t,"D",84,floor=55); s.bass("cb",t,"D",84); s.add("timp",t,4,38,104)
    s.mel("cembd",t+4,"a5/.5 g5/.5 f5/.5 e5/.5 d5/.5 e5/.5 c5/1",82,0,.98)
    for k,p in enumerate((38,45,50,57,62,66,69,74,78,86)): s.add("cembd",t+8+k*.1,5-k*.1,p,88)
    s.pads(["va","vc"],t+8,"D5",46,floor=45); render(s,"04_realms_왕국의세계_서유럽",t+13,.34,2.2)

def colliding():
    """성역의 깃발: C minor to C major, then a tone higher. 4/4 at 108."""
    s=Score(108,15); s.bar=4
    A="g4/1 c5/1.5 d5/.5 eb5/1 | eb5/2 c5/1 ab4/1 | bb4/1.5 c5/.5 eb5/1 g5/1 | f5/3 d5/1 | ab5/1.5 g5/.5 f5/1 eb5/1 | eb5/1 f5/1 c5/2 | d5/1.5 c5/.5 d5/1 eb5/1 | d5/2 b4/2"; CA="Cm Ab Eb Bb Fm Ab Gs4 G"
    A2="g4/1 c5/1.5 d5/.5 eb5/1 | ab5/2 g5/1 eb5/1 | g5/1.5 f5/.5 eb5/1 bb4/1 | f5/2 d5/1 f5/1 | eb5/1.5 f5/.5 ab5/2 | f5/1.5 g5/.5 bb5/2 | c6/4 | g5/4"; CA2="Cm Ab Eb/G Bb Ab Bb C C"
    B="c5/3 eb5/1 | bb5/2 g5/2 | ab5/3 f5/1 | g5/2 eb5/2 | f5/3 ab5/1 | eb5/2 c5/2 | eb5/2 f5/2 | d5/2 f5/2"; CB="Ab Eb/G Fm Cm Db Ab/C Bbs4 Bb"
    sn="8..8 8.7. 8.7. 8788"
    # out of the dark
    ch="Cm Cm Ab/C Fm/C Gs4/C G/C"; s.bass("cb",0,ch,64,floor=24); s.bass("organ",0,ch,56,floor=36); s.pads(["vatr","vntr","aah","aah"],0,ch,50,floor=55); s.swell(["vatr","vntr","aah"],0,24,50,127); s.ost("vcf",8,"Ab/C Fm/C Gs4 G",70,"0 0 0 7 0 0 0 7",.5,0,36,(0,4))
    s.mel(["horn"],4,"g3/2 c4/2 | c4/2 eb4/2 | f4/2 ab4/2 | g4/4 | g4/1.5 d5/.5 g5/2",82); s.mel(["tpt",("tpt",-5,-8)],16,"r/2 g4/.75 g4/.25 c5/1 | d5/1.5 d5/.5 g5/2",92); s.roll("timp",16,8,43,24,112); s.hit("kit",20,1,"4455 5566 6677 7889",.25,38,80); s.timp(0,"Cm Cm Cm Cm",60,"7...",1)
    def pomp(t,ch,k,tr=0):
        s.bass("cbf",t,ch,84*k,tr,pat=[(0,1.4,0),(1.5,.4,0),(2,.9,0),(3,.9,0)]); s.bass("tuba",t,ch,76*k,tr,floor=33); s.ost("vcf",t,ch,78*k,"0 - 0 0 7 - 0 0 12 - 7 7 0 - 7 7",.25,tr,36,(0,4,8,12)); s.ost("vaf",t,ch,72*k,"0 - 12 12 7 - 12 12 T - 12 12 7 - 12 12",.25,tr,48,(0,4,8,12))
        s.timp(t,ch,88*k,"9.76",1,tr); s.hit("kit",t,8,sn,.25,38,56*k); s.hit("taiko",t,8,"9.....5.8...6.5.",.25,45,84*k)
    # the banner
    t=24; s.crash(t,108); pomp(t,CA,.92); s.mel(["horn",("horn",-12,-6),("tbn",-12,-6)],t,A,104); s.pads(["vntr","vn2","va"],t,CA,60,floor=60)
    t=56; s.crash(t,108); pomp(t,CA2,.98); s.mel(["tpt",("horn",-12,4),("vn1",0,0),("vn2",-12,-2)],t,A2,104); s.pads(["tbn","tbn","aah","aah"],t,CA2,74,floor=50); s.crash(t+24,112); s.roll("timp",t+28,4,48,60,100)
    # the nebula: strings alone, then the choir beneath them
    t=88; s.mel(["vn1",("violin",0,-8),("vn2",-12,-4)],t,B,88); s.pads(["va","vn2","ooh"],t,CB,54,floor=53); s.bass("vc",t,CB,64,floor=38); s.bass("cb",t,CB,60); s.arp("harp",t,CB,62,"0 1 2 3 4 5 4 3",.5,floor=48,hold=2); s.mel("horn",t+4,"r/2 eb4/1 g4/1 | r/4 | r/2 g4/1 c5/1 | r/4 | r/2 c5/1 eb5/1 | r/4 | f4/2 bb4/2",70); s.arp("cel",t,CB,40,"- 6 - 8 - 7 - 9",.5,floor=60,hold=2)
    t=120; s.crash(t,92); s.mel([("vn1",12,0),("vn1f",12,-6),("vn2",0,2),("horn",-12,0)],t,B,102); s.pads(["aah","aah","aah","tbn","tbn"],t,CB,84,floor=52); s.bass("vc",t,CB,82,floor=38); s.bass("cb",t,CB,82); s.bass("tuba",t,CB,70,floor=33); s.arp("harp",t,CB,76,"0 1 2 3 4 5 4 3",.5,floor=48,hold=1.5); s.arp("vaf",t,CB,66,"0 1 2 1",.25,floor=52,hold=.24); s.timp(t,CB,78,"8..5",1); s.bass("organ",t,CB,66,floor=36)
    # the fleets form
    t=152; ch="Cm Cm Ab Ab Fm Bb"; s.crash(t,96); s.hit("kit",t,6,sn,.25,38,62); s.ost("vcf",t,ch,86,"0 - 0 0 0 - 0 0 0 - 0 0 3 - 2 -",.25,0,36,(0,4,8,12)); s.ost("cbf",t,ch,84,"0 - 0 0 0 - 0 0 0 - 0 0 3 - 2 -",.25,0,24,(0,4,8,12))
    s.mel(["tpt",("tpt",-5,-6)],t+4,"r/1 g4/.5 g4/.5 c5/1.5 g4/.5 | c5/4 | r/1 ab4/.5 ab4/.5 eb5/1.5 c5/.5 | f5/2 ab5/2 | bb5/2 a5/2",92); s.mel(["tbn",("tuba",-12,-4)],t,"c3/3 eb3/1 | c3/4 | ab2/3 c3/1 | ab2/4 | f3/4 | bb2/2 a2/2",96); s.pads(["vatr","vntr","aah"],t+8,"Ab Ab Fm Bb:2 A7:2",70,floor=58); s.swell(["vatr","vntr","aah"],t+8,t+24,70,127); s.roll("timp",t+16,8,45,40,118); s.hit("taiko",t,6,"9...6...9..66.66",.25,45,96)
    # the banner over the galaxy
    t=176; s.crash(t,118); pomp(t,CA,1.12,2); s.mel(["tpt",("horn",-12,6),("tbn",-12,0),("vn1",12,0),("vn2",0,2),("flute",12,-8)],t,A,110,2); s.pads(["aah","aah","aah","aah"],t,CA,96,2,floor=56); s.bass("organ",t,CA,84,2,floor=36)
    t=208; s.crash(t,118); pomp(t,CA2,1.15,2); s.mel(["tpt",("horn",-12,8),("tbn",-12,2),("vn1",12,2),("vn2",0,4),("picc",12,-10)],t,A2,112,2); s.pads(["aah","aah","aah","aah"],t,CA2,100,2,floor=56); s.bass("organ",t,CA2,90,2,floor=36); s.crash(t+24,122); s.mel("tub",t+24,"d5/2 a4/2 d5/2 a4/2",84)
    # one last fanfare
    t=240; ch="Bb C D:8"; s.crash(t,108); s.pads(["aah","aah","aah","tbn","tbn","vn2","va"],t,ch,104,floor=52); s.bass("cb",t,ch,104); s.bass("tuba",t,ch,92,floor=33); s.bass("organ",t,ch,92,floor=36); s.mel(["tpt",("horn",-12,8),("vn1",12,2)],t,"d5/1.5 f5/.5 bb5/2 | g5/1.5 c6/.5 c6/1 b5/1 | a5/8",112); s.mel("tpt",t+8,"f#5/8",96)
    s.roll("timp",t+8,6.5,38,70,118); s.crash(t+8,122); s.hit("kit",t+8,1,"9.99 9.9.",.25,38,90); s.mel("tub",t+8,"d5/4 d5/4",92); s.crash(t+15,120); s.add("timp",t+15,2,38,122)
    render(s,"05_colliding_성역의깃발",t+17,.46,3.4)

if __name__=="__main__":
    for k in sys.argv[1:]: globals()[k]()
