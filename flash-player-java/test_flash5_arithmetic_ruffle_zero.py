#!/usr/bin/env python3
"""Ruffle observes signed zero via reciprocal, without executing extension division by zero."""
import argparse,json,struct,tempfile
from pathlib import Path
import test_avm2_int as r
import test_flash5_number_compare as n
from test_flash5_extract import integer,push
# operands, opcode, expected IEEE sign of zero result
C=[(('d',0x8000000000000000),('i',4),12,1),(('i',0),('i',-4),12,1),(('d',0x8000000000000000),('i',4),13,1),(('i',0),('i',-4),13,1),(('d',0x8000000000000000),('d',0x8000000000000000),10,1),(('i',0),('i',4),12,0),(('i',0),('i',4),13,0),(('i',0),('i',0),11,0)]
def main():
 ap=argparse.ArgumentParser();ap.add_argument('--ruffle',type=Path,required=True);ap.add_argument('--output',type=Path,required=True);a=ap.parse_args();ruffle=a.ruffle.resolve(strict=True)
 if a.output.exists():raise FileExistsError(a.output)
 actions=b''
 for x,y,op,neg in C:
  actions+=push(integer(1)+n.num(*x)[0]+n.num(*y)[0])+bytes([op,13])+push(n.dbits(0xfff0000000000000 if neg else 0x7ff0000000000000))+b'\x49'+push(integer(1))+b'\x60\x26'
 actions+=b'\0';bits='01001'+format(0,'09b')+format(200,'09b')+format(0,'09b')+format(200,'09b');bits+='0'*(-len(bits)%8);data=int(bits,2).to_bytes(len(bits)//8,'big')+b'\x00\x18\x01\x00'+r.tag(12,actions)+r.tag(1,b'')+r.tag(0,b'')
 with tempfile.TemporaryDirectory() as tmp:
  swf=Path(tmp)/'zero.swf';swf.write_bytes(b'FWS\x05'+struct.pack('<I',len(data)+8)+data);r.ruffle_trace(ruffle,swf,[1]*len(C),5)
  a.output.write_text(json.dumps({'scope':'Ruffle-only reciprocal controls for arithmetic zero sign','cases':len(C),'ruffle_sha256':r.RUFFLE_SHA,'synthetic_swf_sha256':r.sha(swf),'limits':['The reciprocal divides by zero only in Ruffle test scaffolding; extension intentionally refuses a zero divisor.','Separate JDK/native/Node exact bit checks cover matching operations in arithmetic differential.']},indent=2)+'\n')
 print('PASS Ruffle signed-zero arithmetic reciprocal controls')
if __name__=='__main__':main()
