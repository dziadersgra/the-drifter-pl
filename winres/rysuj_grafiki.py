"""Rysuje od zera pixel art launchera: wyglad/naglowek.png (215x67, w oknie 4x) i winres/ikona.png. Użycie: python3 rysuj_grafiki.py <launcher>"""
import random, sys, math
from PIL import Image, ImageDraw
D=sys.argv[1]; random.seed(4); W,H=215,67
h=lambda s:tuple(int(s[i:i+2],16) for i in (1,3,5))
NIEBO=[h(c) for c in('#07131c','#0b2230','#113748','#1c5262','#3c6f74','#8a7a5e','#d9793f','#ffb03a')]
NOC,CIEN,DAL,BLIZ=h('#060d12'),h('#0c1c27'),h('#174252'),h('#0f2c3a')
RDZA=[h(c) for c in('#4a1d16','#7a2d1c','#a8431f','#cf6229')]; SW,KREM=h('#ffd36b'),h('#fbeedd')
B=[[0,8,2,10],[12,4,14,6],[3,11,1,9],[15,7,13,5]]
im=Image.new('RGB',(W,H)); P=im.load(); d=ImageDraw.Draw(im); g=H-12  # g: poziom torów
def niebo(P,w,hh,x0=0,y0=0,do=1):
    for y in range(hh):
        for x in range(w):
            t=min(max(0,(y-3)/(hh*do))*(len(NIEBO)-1),len(NIEBO)-1.001); i=int(t); P[x0+x,y0+y]=NIEBO[i+(t-i>(B[y%4][x%4]+.5)/16)]
niebo(P,W,H,do=.78)
for _ in range(40): P[random.randrange(W),random.randrange(24)]=random.choice((KREM,h('#5f98a3'),h('#8fc0c4')))
# słońce tuż nad horyzontem, pocięte pasami mgły
cx,cy,r=177,40,14
for y in range(H):
    for x in range(W):
        q=math.hypot(x-cx,y-cy)
        if q<=r and not(y>cy+1 and (y-cy)%4==0): P[x,y]=h('#ffe08a') if y<cy-3 else h('#ffc04e')
        elif r<q<r+5 and B[y%4][x%4]<9-(q-r)*1.8: P[x,y]=h('#ffb03a')
# dalekie wzgórza i miasto
for x in range(W):
    y=int(g-7-3*math.sin(x/19)-2*math.sin(x/7+1)); d.line((x,y,x,g),fill=DAL)
for x in range(66,150,7):
    a=random.randint(9,24); w=random.randint(5,8); d.rectangle((x,g-a,x+w,g),fill=BLIZ)
    for yy in range(g-a+2,g-3,3):
        for xx in range(x+1,x+w,2):
            if random.random()<.3: P[xx,yy]=SW
d.line((104,g-31,104,g-20),fill=BLIZ); P[104,g-32]=h('#ff5a3a')
# słupy telegraficzne z drutami
sl=[60,112,164,216]
for a,b in zip([8]+sl,sl):
    for k in(0,2):
        for x in range(a,b):
            t=(x-a)/(b-a); y=int(g-30+k+5*4*t*(1-t)*.5)
            if x<W: P[x,y]=CIEN
for x in sl: d.line((x,g-33,x,g),fill=NOC); d.line((x-3,g-30,x+3,g-30),fill=NOC); d.line((x-2,g-28,x+2,g-28),fill=NOC)
# nasyp i tory
d.rectangle((0,g,W,H),fill=NOC)
for x in range(0,W): 
    if random.random()<.6: P[x,g+4+random.randrange(3)]=h('#1a3340')
for x in range(1,W,5): d.rectangle((x,g+2,x+2,g+3),fill=h('#3a2a22'))
d.line((0,g+1,W,g+1),fill=h('#7f8f93')); d.line((0,g+7,W,g+7),fill=h('#33505a'))
for x in range(0,W,3): P[x,g+1]=h('#c9a37a')
# wagony towarowe
def wagon(x,w,otwarty):
    y0,y1=g-21,g-3
    d.rectangle((x,y0,x+w,y1),fill=RDZA[1]); d.line((x,y0,x+w,y0),fill=RDZA[3]); d.line((x,y1,x+w,y1),fill=RDZA[0]); d.rectangle((x+1,y0-1,x+w-1,y0-1),fill=RDZA[0])
    for i in range(x+2,x+w,3): d.line((i,y0+2,i,y1-1),fill=RDZA[2] if (i//3)%2 else RDZA[0])
    for _ in range(w//2): P[x+1+random.randrange(w-1),y0+2+random.randrange(15)]=RDZA[3]
    m=x+w//2
    if otwarty: d.rectangle((m-8,y0+2,m+8,y1-1),fill=NOC); d.line((m-9,y0+1,m-9,y1),fill=RDZA[3]); d.line((m+9,y0+1,m+9,y1),fill=RDZA[3]); d.rectangle((m+10,y0+2,m+18,y1-1),fill=RDZA[2]); d.line((m+14,y0+3,m+14,y1-2),fill=RDZA[0])
    d.rectangle((x+2,y1+1,x+w-2,y1+1),fill=NOC)
    for k in(x+6,x+12,x+w-12,x+w-6): d.ellipse((k-2,y1+0,k+2,y1+4),fill=CIEN,outline=NOC); P[k,y1+2]=h('#7f8f93')
    return m
wagon(-26,60,0); m=wagon(38,58,1); d.line((34,g-4,38,g-4),fill=NOC); d.line((96,g-4,101,g-4),fill=NOC)
# światło latarki w środku wagonu
for y in range(g-13,g-4):
    for x in range(m-7,m+8):
        if (x+y)%2==0 and abs(x-m)<(y-g+15): P[x,y]=h('#3b2a14')
# włóczęga: długi płaszcz, kapelusz z miękkim rondem, tobołek, długi cień
L=("...####....","..######...",".########..","...ssss....","...ssso....","..cccccc...",".cccccccc..",".cccccccc.b","ccccrccccbb","ccccccccbbb","cc.cccccbbb",
   "s..ccccc.bb","...ccccc...","...ccccc...","..cccccc...","..ccc.cc...","...nn.nn...","...nn.nn...","...nn.nn...","..nnn.nnn..")
K={'#':h('#1b2a30'),'s':h('#e0a070'),'o':h('#8a4a30'),'c':h('#2f4a48'),'r':h('#ff8a3c'),'n':h('#14222a'),'b':h('#b8401f')}
def wloczega(P,x,y):
    for j,w in enumerate(L):
        for i,c in enumerate(w):
            if c!='.':
                kol=K[c]
                if c in'#cn' and (i+1>=len(w) or w[i+1] in'.b'): kol=h('#ffb03a') if c!='n' else h('#7a5a30')
                P[x+i,y+j]=kol
for i in range(26):
    if 128-i>0: d.line((132-i,H-3+i//14,134-i,H-3+i//14),fill=h('#02070a'))
wloczega(P,131,H-22)
# trawa na pierwszym planie
for x in list(range(150,215,3))+list(range(0,40,4)):
    k=random.randint(2,6); d.line((x,H,x+random.randint(-1,2),H-k),fill=h('#02070a'))
im.save(D+'/wyglad/naglowek.png')
# ikona: włóczęga na tle słońca i napis PL
I=Image.new('RGB',(32,32),NOC); p=I.load(); q=ImageDraw.Draw(I); niebo(p,30,30,1,1,.95)
q.ellipse((2,9,20,27),fill=h('#ffc04e')); q.rectangle((1,28,30,30),fill=NOC); wloczega(p,5,9)
q.rectangle((17,2,30,12),fill=NOC); q.rectangle((18,3,29,11),fill=h('#b8401f'))
for ox,rows in((19,("1110","1001","1001","1110","1000","1000","1000")),(25,("1000","1000","1000","1000","1000","1000","1111"))):
    for r_,row in enumerate(rows):
        for c,v in enumerate(row):
            if v=='1': I.putpixel((ox+c,4+r_),KREM)
I.resize((256,256),0).save(D+'/winres/ikona.png')
