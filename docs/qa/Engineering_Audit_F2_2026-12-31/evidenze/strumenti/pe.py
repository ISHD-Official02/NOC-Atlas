import struct,sys,hashlib
for p in sys.argv[1:]:
    d=open(p,'rb').read(); e=struct.unpack_from('<I',d,0x3c)[0]; m,n,t=struct.unpack_from('<HHI',d,e+4); o=e+24; mg,=struct.unpack_from('<H',d,o); ss,dc=struct.unpack_from('<HH',d,o+68); sec=struct.unpack_from('<II',d,o+112+32)
    S=[(d[o+240+i*40:o+248+i*40].rstrip(b'\0').decode(),*struct.unpack_from('<IIII',d,o+248+i*40)) for i in range(n)]; ir=struct.unpack_from('<I',d,o+112+8)[0]; off=lambda r:next(r-v+raw for _,vs,v,rs,raw in S if v<=r<v+max(vs,rs)); L=[]; i=off(ir)
    while struct.unpack_from('<I',d,i+12)[0]: x=off(struct.unpack_from('<I',d,i+12)[0]); L.append(d[x:d.index(b'\0',x)].decode()); i+=20
    print(p.split('/')[-1],len(d),'byte',hashlib.sha256(d).hexdigest()); print('  formato','PE32+' if mg==0x20b else hex(mg),'macchina','AMD64' if m==0x8664 else hex(m),'sottosistema',{2:'Windows GUI',3:'console'}[ss],'timestamp',t,'\n  ASLR',bool(dc&0x40),'DEP',bool(dc&0x100),'HighEntropyVA',bool(dc&0x20),'\n  firma Authenticode','assente' if sec==(0,0) else sec,'\n  DLL importate',L,'\n  UPX',b'UPX!' in d,'\n  FileVersion 1.0.0.0','1.0.0.0' in d.decode('utf-16le','ignore') or '1.0.0.0' in d[1:].decode('utf-16le','ignore'))
