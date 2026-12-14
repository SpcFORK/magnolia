#!/usr/bin/env python3
"""Small selected-main class-file probe of the experimental scheduler.

Not a normal Applet, live audio service, concurrency test, or device test.
"""
import argparse
import os
import subprocess
import tempfile
from pathlib import Path

ROOT = Path(__file__).resolve().parent
JDK = Path(os.environ.get('JDK_HOME', '/usr/lib/jvm/jdk-11')) / 'bin'

def run(args, timeout=600):
    p=subprocess.run([str(x) for x in args],cwd=ROOT.parent,stdout=subprocess.PIPE,stderr=subprocess.PIPE,timeout=timeout)
    if p.returncode:
        raise RuntimeError('command failed: '+str(args)+'\n'+p.stdout.decode(errors='replace')[-3000:]+'\n'+p.stderr.decode(errors='replace')[-3000:])
    return p.stdout

def main():
    ap=argparse.ArgumentParser(description=__doc__)
    ap.add_argument('--magnolia',required=True,type=Path)
    a=ap.parse_args()
    mag=a.magnolia.resolve()
    with tempfile.TemporaryDirectory(prefix='flash-audio-scheduler-targets-') as td:
        d=Path(td)
        run([JDK/'javac','--release','8','-g:none','-d',d,ROOT/'src/com/macromedia/flash/FlashUlawPcm.java',
             ROOT/'experimental/FlashAudioScheduler.java',ROOT/'experimental/FlashAudioVmOwner.java',
             ROOT.parent/'java-runtime/src/org/magnolia/jvm/VmLane.java',
             ROOT/'test/FlashAudioSchedulerMagnoliaFixture.java'])
        cp=d/'com/macromedia/flash'
        saved=ROOT/'experimental-classes/com/macromedia/flash'
        for name in ('FlashAudioScheduler.class','FlashAudioScheduler$1.class','FlashAudioScheduler$Request.class',
                     'FlashAudioScheduler$Channel.class','FlashAudioVmOwner.class'):
            if (cp/name).read_bytes()!=(saved/name).read_bytes():
                raise ValueError('saved experimental class differs: '+name)
        if (cp/'FlashUlawPcm.class').read_bytes()!=(ROOT/'extension-classes/com/macromedia/flash/FlashUlawPcm.class').read_bytes():
            raise ValueError('saved decoder class differs')
        if (d/'org/magnolia/jvm/VmLane.class').read_bytes()!=(ROOT.parent/'java-runtime/classes/org/magnolia/jvm/VmLane.class').read_bytes():
            raise ValueError('saved generic VmLane class differs')
        classes=[cp/'FlashUlawPcm.class',cp/'FlashAudioScheduler.class',cp/'FlashAudioScheduler$Request.class',cp/'FlashAudioScheduler$Channel.class']
        listing=','.join(map(str,classes));entry=d/'FlashAudioSchedulerMagnoliaFixture.class'
        jdk=run([JDK/'java','-Xverify:all','-cp',d,'FlashAudioSchedulerMagnoliaFixture'])
        native=run([mag,'experiments/tools/applet.oak','run','--entry',entry,'--class','FlashAudioSchedulerMagnoliaFixture',
                    '--include',listing,'--max-steps','1000000'])
        js=d/'scheduler.js'
        run([mag,'build','--entry',entry,'--entry-class','FlashAudioSchedulerMagnoliaFixture',
             '--class-files',listing,'--max-steps','1000000','--output',js])
        node=run(['node',js])
        if jdk!=b'1512277319\n' or native!=jdk or node!=jdk:
            raise ValueError('JDK/native/Node mismatch: '+repr((jdk,native,node)))
        print('PASS selected scheduler class-file fixture on JDK, Magnolia native and Node; no Applet/audio device')

if __name__=='__main__':main()
