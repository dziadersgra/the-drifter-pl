"""Robi łatkę dla launchera.
usage: paczka.py <wersja> <folder pobierz> <oryginalny TheDrifter_Data> <zmienione .assets> <translation.csv> [zdanie o nowościach]
W łatce są tylko różnice między plikami, nie ma w niej plików gry."""
import sys,os,json,zipfile,hashlib
wersja,dokad,stare,nowe,csv=sys.argv[1:6]; zmiany=sys.argv[6] if len(sys.argv)>6 else ''
sha=lambda b:hashlib.sha256(b).hexdigest()
def uv(n):
    o=bytearray()
    while n>127: o.append(n&127|128); n>>=7
    o.append(n); return bytes(o)
B=32
def dl(a,i,b,j):  # ile bajtów zgadza się od a[i] i b[j]
    n=0; k=1<<20; m=min(len(a)-i,len(b)-j)
    while k and n<m:
        x=min(k,m-n)
        if a[i+n:i+n+x]==b[j+n:j+n+x]: n+=x
        else: k=x//2
    return n
def roznice(a,b):
    ix={}
    for i in range(0,len(a)-B+1,B): ix.setdefault(a[i:i+B],i)
    o=bytearray(); czek=(0,0); lit=0; j=0; wsk=0
    def krok(do): o.extend(uv(czek[0])+uv(czek[1])+uv(do-lit)+b[lit:do])
    while j<len(b):
        i=wsk+j if 0<=wsk+j<len(a) and a[wsk+j:wsk+j+B]==b[j:j+B] and len(b)-j>=B else ix.get(b[j:j+B],-1)
        if i<0: j+=1; continue
        while j>lit and i>0 and a[i-1]==b[j-1]: i-=1; j-=1
        n=dl(a,i,b,j); krok(j); czek=(n,i); wsk=i-j; j+=n; lit=j
    krok(len(b)); return bytes(o)
opis=dict(pliki=[],dodane=['translation.csv']); wpisy=[]
for n in ('sharedassets0.assets','sharedassets1.assets'):
    a=open(f'{stare}/{n}','rb').read(); b=open(f'{nowe}/{n}','rb').read(); r=roznice(a,b)
    opis['pliki'].append(dict(nazwa='TheDrifter_Data/'+n,przed=sha(a),po=sha(b),roznice=n+'.roznice')); wpisy.append((n+'.roznice',r)); print(n,len(b),'różnice',len(r))
wpisy=[('opis.json',json.dumps(opis,ensure_ascii=False,indent=1).encode()),('translation.csv',open(csv,'rb').read())]+wpisy
os.makedirs(dokad,exist_ok=True); z=zipfile.ZipFile(dokad+'/spolszczenie.zip','w',zipfile.ZIP_DEFLATED,compresslevel=9)
for n,b in wpisy:
    i=zipfile.ZipInfo(n,(2026,12,30,0,0,0)); i.compress_type=zipfile.ZIP_DEFLATED; z.writestr(i,b)
z.close(); b=open(dokad+'/spolszczenie.zip','rb').read(); j=dict(wersja=wersja,sha256=sha(b),launcher='1.0')
if zmiany: j['zmiany']=zmiany
json.dump(j,open(dokad+'/wersja.json','w'),ensure_ascii=False); print(wersja,'paczka',len(b))
