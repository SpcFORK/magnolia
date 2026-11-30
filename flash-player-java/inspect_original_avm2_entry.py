#!/usr/bin/env python3
"""Pinned-original first-byte census, plus byte after getlocal_0; no execution."""
import argparse, collections, hashlib, importlib.util, json
from pathlib import Path
ROOT=Path(__file__).resolve().parent.parent
spec=importlib.util.spec_from_file_location('structures',ROOT/'experiments/tools/swf-as3-abc-structure-oracle.py')
structures=importlib.util.module_from_spec(spec);spec.loader.exec_module(structures)
base=structures.signatures.base
supported={0x02,0x08,0x09,0x24,0x25,0x2d,0x2e,0x50,0x51,0x52,0x73,0x74,0xc2,0xc3,0x62,0x63,0xd0,0xd1,0xd2,0xd3,0xd4,0xd5,0xd6,0xd7,0x29,0x2a,0x2b,0x10,0x11,0x12,0x13,0x14,0x15,0x16,0x17,0x18,0x82,0x83,0x88,0x97,0xa5,0xa6,0xa7,0xa8,0xa9,0xaa,0xc0,0xc1,0xc4,0xc5,0xc6,0xc7,0x48}

def main():
    p=argparse.ArgumentParser(description=__doc__);p.add_argument('--cache',type=Path,required=True);p.add_argument('--output',type=Path,required=True);a=p.parse_args()
    if a.output.exists():raise FileExistsError(a.output)
    results={}
    for name,(size,digest) in structures.ABC_PINS.items():
        swf=base.checked(a.cache/name,name);abc=base.extract_abc(swf)
        if len(abc)!=size or hashlib.sha256(abc).hexdigest()!=digest:raise ValueError('ABC pin mismatch')
        reader=structures.StructureReader(abc);meta=reader.scan();spans=reader.code_spans
        if len(spans)!=meta['methodBodyCount']:raise ValueError('span count mismatch')
        counts=collections.Counter(abc[start] for _,start,_ in spans)
        # d0/getlocal_0 has no operands; only after this exact first byte is
        # the next byte demonstrably another opcode boundary.
        following=collections.Counter(abc[start+1] for _,start,length in spans if length>1 and abc[start]==0xd0)
        results[name]={'swfSha256':base.PINS[name][1],'abcSha256':digest,'bodyCount':len(spans),
                       'firstByteCounts':{'0x%02x'%k:v for k,v in sorted(counts.items())},
                       'nextOpcodeCountsAfterOneByteGetlocal0':{'0x%02x'%k:v for k,v in sorted(following.items())},
                       'bodiesWithUnsupportedNextOpcodeAfterGetlocal0':sum(v for k,v in following.items() if k not in supported),
                       'bodiesStartingOutsideExperimentalSubset':sum(v for k,v in counts.items() if k not in supported),
                       'bodiesStartingWithinExperimentalSubset':sum(v for k,v in counts.items() if k in supported)}
    data={'scope':'Static first byte of each method body, and second opcode only when first is one-byte getlocal_0; no full bodies verified, no methods run.',
          'caveats':['Counts inside subset are not proof that whole bodies are supported or executable.',
                     'No runtime context, locals, objects, scopes, original control flow, ABC verification or game execution.',
                     'Original files are only opened after full SWF and extracted ABC SHA-256 checks.'], 'originals':results}
    a.output.write_text(json.dumps(data,indent=2)+'\n');print(json.dumps(results,indent=2))
if __name__=='__main__':main()
