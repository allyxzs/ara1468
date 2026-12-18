#!/usr/bin/env python3
"""Generate print.png and demo.gif (PIL only, deterministic)."""
from PIL import Image, ImageDraw, ImageFont
from pathlib import Path
PAL="#a3e635"; TITLE="Backyard Astronomy Club"; N="1468"; MOTIF="chairs"
def font(s,b=False):
    for p in ["/usr/share/fonts/truetype/dejavu/DejaVuSans-Bold.ttf" if b else "/usr/share/fonts/truetype/dejavu/DejaVuSans.ttf"]:
        try: return ImageFont.truetype(p,s)
        except Exception: pass
    return ImageFont.load_default()
def frame(t=0):
    im=Image.new("RGB",(1200,720),(7,11,22)); d=ImageDraw.Draw(im,"RGBA")
    for i in range(90): d.ellipse([(i*137)%1200,(i*89)%650,(i*137)%1200+3,(i*89)%650+3],fill=(255,255,255,120))
    d.rounded_rectangle([50,45,1150,675],36,fill=(16,26,51,235),outline=(255,255,255,45),width=2)
    d.rounded_rectangle([85,80,330,125],22,fill=(255,255,255,22)); d.text((105,90),f"ARA {N} · local-first",font=font(24,True),fill=PAL)
    d.text((85,155),TITLE,font=font(54,True),fill="white")
    d.text((85,235),"club lawn chairs circle",font=font(28),fill=(199,212,238))
    cx,cy=900,360
    if MOTIF=="orbits":
        for r in (70,120,175): d.ellipse([cx-r,cy-r//2,cx+r,cy+r//2],outline=PAL,width=4)
        d.ellipse([cx-28,cy-28,cx+28,cy+28],fill=PAL); d.ellipse([cx+105+t*4,cy-75,cx+135+t*4,cy-45],fill="white")
    elif MOTIF=="rocket":
        d.polygon([(cx,cy-180),(cx+75,cy+70),(cx-75,cy+70)],fill=PAL); d.ellipse([cx-28,cy-80,cx+28,cy-24],fill=(7,11,22))
        d.polygon([(cx-75,cy+70),(cx-145,cy+160),(cx-30,cy+120)],fill=(255,255,255)); d.polygon([(cx+75,cy+70),(cx+145,cy+160),(cx+30,cy+120)],fill=(255,255,255))
        d.polygon([(cx-32,cy+95),(cx+32,cy+95),(cx,cy+190+t*5)],fill=(251,146,60))
    elif MOTIF=="chairs":
        for i in range(8):
            import math; x=cx+int(165*math.cos(i*0.785+t*0.02)); y=cy+int(120*math.sin(i*0.785+t*0.02))
            d.rounded_rectangle([x-38,y-28,x+38,y+34],12,fill=PAL if i%2 else (255,255,255))
        d.ellipse([cx-45,cy-45,cx+45,cy+45],fill=(7,11,22),outline=PAL,width=5)
    else:
        d.pieslice([cx-230,cy-190,cx+230,cy+190],180,360,fill=(129,140,248,90),outline=PAL,width=5)
        for i in range(6): d.rounded_rectangle([cx-190+i*64,cy+55,cx-140+i*64,cy+105],10,fill=PAL if i==t%6 else (255,255,255))
    for i,w in enumerate([300,250,200]):
        x=85+i*330; d.rounded_rectangle([x,500,x+300,620],24,fill=(255,255,255,18),outline=(255,255,255,35))
        d.text((x+24,525),str([98,42,7][i]),font=font(44,True),fill=PAL); d.text((x+24,580),["demo","local","offline"][i],font=font(22),fill=(199,212,238))
    return im
root=Path(__file__).resolve().parent.parent/"assets"; root.mkdir(exist_ok=True)
frame(0).save(root/"print.png")
frames=[frame(i) for i in range(12)]; frames[0].save(root/"demo.gif",save_all=True,append_images=frames[1:],duration=140,loop=0)
print("assets ok")
