#!/usr/bin/env python3
"""JDK-only experimental Sound bridge with a paced fake Java Sound sink.

Uses media-derived PCM from the pinned SWF, not an actual movie playback or
physical device. Builds all experimental classes in a temporary directory and
never changes the production upgraded classes or Magnolia admission guards.
"""
import argparse
import audioop
import hashlib
import importlib.util
import io
import os
import shutil
import subprocess
import tempfile
from pathlib import Path

import numpy as np
import soundfile as sf

ROOT = Path(__file__).resolve().parent
JDK = Path(os.environ.get('JDK_HOME', '/usr/lib/jvm/jdk-11')) / 'bin'
PIN = '2bde4d96b5b6695f8dd81afe005080c2bc6b9a14545f7cc8f35f49c71ac43cbc'

def run(*args):
    subprocess.run([str(x) for x in args], check=True, timeout=45)

def main():
    ap = argparse.ArgumentParser(description=__doc__)
    ap.add_argument('--swf', type=Path, required=True)
    args = ap.parse_args()
    movie = args.swf.read_bytes()
    if hashlib.sha256(movie).hexdigest() != PIN:
        raise ValueError('original SWF hash differs')
    spec = importlib.util.spec_from_file_location('extract', ROOT.parent/'experiments/tools/swf-stream-mp3-oracle.py')
    extract = importlib.util.module_from_spec(spec)
    spec.loader.exec_module(extract)
    mp3, _, _ = extract.independent(movie)
    audio, rate = sf.read(io.BytesIO(mp3), dtype='float64', always_2d=True, frames=88200)
    if rate != 44100 or audio.shape[1] != 2 or len(audio) < 66150:
        raise ValueError('unexpected SWF MP3 stream')
    ids = np.arange(12000, dtype=np.int64) * 44100 // 8000
    mono = (audio[ids, 0] + audio[ids, 1]) * 0.5
    encoded = io.BytesIO()
    sf.write(encoded, mono, 8000, format='RAW', subtype='ULAW')
    raw = encoded.getvalue()
    if len(raw) != 12000:
        raise ValueError('unexpected derived sample length')
    with tempfile.TemporaryDirectory(prefix='flash-audio-experiment-') as temp:
        d = Path(temp)
        (d/'audio.raw').write_bytes(raw)
        (d/'expected.pcm').write_bytes(audioop.ulaw2lin(raw, 2))
        tool = d/'tool'; tool.mkdir()
        cls = d/'classes'; cls.mkdir()
        exp = ROOT/'experimental'
        export = 'java.base/jdk.internal.org.objectweb.asm=ALL-UNNAMED'
        run(JDK/'javac', '--add-exports', export, '-d', tool, exp/'Flash5ExperimentalSoundTransformer.java')
        output = cls/'com/macromedia/flash/Sound.class'
        run(JDK/'java', '--add-exports', export, '-cp', tool, 'Flash5ExperimentalSoundTransformer',
            ROOT/'classes/com/macromedia/flash/Sound.class', output)
        classpath = str(cls) + os.pathsep + str(ROOT/'classes')
        run(JDK/'javac', '--release', '8', '-g:none', '-cp', classpath, '-d', cls,
            ROOT/'src/com/macromedia/flash/FlashUlawPcm.java', exp/'FlashAudioPlayer.java',
            exp/'FlashAudioScheduler.java', exp/'FlashAudioVmOwner.java',
            ROOT.parent/'java-runtime/src/org/magnolia/jvm/VmLane.java')
        run(JDK/'javac', '-g:none', '-cp', classpath, '-d', cls,
            exp/'ExperimentalMixerProvider.java', ROOT/'test/FlashAudioPlayerJdkTest.java',
            ROOT/'test/FlashAudioSchedulerJdkTest.java', ROOT/'test/FlashAudioAppletLifecycleJdkTest.java',
            ROOT/'test/FlashAudioVmOwnerJdkTest.java', ROOT.parent/'java-runtime/test/VmLaneJdkTest.java')
        service = cls/'META-INF/services/javax.sound.sampled.spi.MixerProvider'
        service.parent.mkdir(parents=True)
        service.write_text('ExperimentalMixerProvider\n')
        run(JDK/'java', '-Xverify:all', '-Djava.awt.headless=true',
            '-Djavax.sound.sampled.SourceDataLine=ExperimentalMixerProvider', '-cp', classpath,
            'FlashAudioPlayerJdkTest', d/'audio.raw', d/'expected.pcm')
        run(JDK/'java', '-Xverify:all', '-Djava.awt.headless=true', '-cp', classpath,
            'FlashAudioSchedulerJdkTest', d/'audio.raw', d/'expected.pcm')
        run(JDK/'java', '-Xverify:all', '-Djava.awt.headless=false', '-cp', classpath,
            'FlashAudioAppletLifecycleJdkTest')
        run(JDK/'java', '-Xverify:all', '-Djava.awt.headless=true', '-cp', classpath,
            'FlashAudioVmOwnerJdkTest')
        run(JDK/'java', '-Xverify:all', '-cp', classpath, 'VmLaneJdkTest')
        # Separate classpath: same rewritten Sound, but a different experimental
        # AudioPlayer shim delegates to the serialized owner rather than Java Sound.
        actor = d/'actor'; (actor/'com/macromedia/flash').mkdir(parents=True)
        shutil.copyfile(output, actor/'com/macromedia/flash/Sound.class')
        actorcp = str(actor) + os.pathsep + str(ROOT/'classes')
        run(JDK/'javac', '--release', '8', '-g:none', '-cp', actorcp, '-d', actor,
            ROOT/'src/com/macromedia/flash/FlashUlawPcm.java', exp/'FlashAudioScheduler.java',
            exp/'FlashAudioVmOwner.java', exp/'actor/FlashAudioPlayer.java',
            ROOT.parent/'java-runtime/src/org/magnolia/jvm/VmLane.java')
        run(JDK/'javac', '-g:none', '-cp', actorcp, '-d', actor, ROOT/'test/FlashAudioActorSoundJdkTest.java')
        run(JDK/'java', '-Xverify:all', '-Djava.awt.headless=true', '-cp', actorcp,
            'FlashAudioActorSoundJdkTest', d/'audio.raw', d/'expected.pcm')

if __name__ == '__main__':
    main()
