#!/usr/bin/env python3
"""Build a small bootstrapper pinned to a published clean Magnolia runtime.

Use the exact bytes uploaded at --url as --runtime. The bootstrapper downloads
those bytes once, verifies size and SHA-256, and runs its built-in setup.
"""
import argparse
import hashlib
import os
from pathlib import Path
import subprocess
import struct
from urllib.parse import urlsplit

ROOT = Path(__file__).resolve().parent.parent
p = argparse.ArgumentParser(description=__doc__)
p.add_argument('--runtime', type=Path, required=True)
p.add_argument('--url', required=True)
p.add_argument('--target', choices=['windows-amd64', 'linux-amd64', 'linux-arm64', 'darwin-amd64', 'darwin-arm64'], required=True)
p.add_argument('--output', type=Path, required=True)
a = p.parse_args()
u = urlsplit(a.url)
if u.scheme != 'https' or not u.hostname or u.username or u.password or u.fragment or any(c.isspace() or c in "'\"\\" for c in a.url):
    p.error('URL must be HTTPS without credentials, whitespace or fragment')
size = a.runtime.stat().st_size
with a.runtime.open('rb') as f:
    f.seek(max(0, size - 10))
    tail = f.read()
if tail.endswith((b'oak \x19\x98\x10\x15', b'vfs \x01\x00\x00\x00', b'mgsnap\x01\x00\x00\x00')):
    p.error('runtime must not be a packed or self-updated image')
if not 0 < size <= 128 * 1024 * 1024:
    p.error('runtime must be between 1 byte and 128 MiB')
if a.output.exists():
    p.error('output already exists')
# A typo must not ship a bootstrapper that downloads an incompatible runtime.
with a.runtime.open('rb') as f:
    header = f.read(4096)
goos, goarch = a.target.split('-')
valid = False
if goos == 'linux' and len(header) >= 20 and header[:6] == b'\x7fELF\x02\x01':
    valid = struct.unpack_from('<H', header, 18)[0] == {'amd64': 62, 'arm64': 183}[goarch]
elif goos == 'darwin' and len(header) >= 8 and header[:4] == b'\xcf\xfa\xed\xfe':
    valid = struct.unpack_from('<I', header, 4)[0] == {'amd64': 0x1000007, 'arm64': 0x100000c}[goarch]
elif goos == 'windows' and len(header) >= 64 and header[:2] == b'MZ':
    off = struct.unpack_from('<I', header, 60)[0]
    if 64 <= off and off + 94 <= len(header) and header[off:off+4] == b'PE\0\0':
        valid = (struct.unpack_from('<H', header, off+4)[0] == 0x8664 and
                 struct.unpack_from('<H', header, off+24)[0] == 0x20b and
                 struct.unpack_from('<H', header, off+24+68)[0] == 3)
if not valid:
    p.error('runtime does not match the selected target (Windows must be a console executable)')
h = hashlib.sha256()
with a.runtime.open('rb') as f:
    for chunk in iter(lambda: f.read(1024 * 1024), b''):
        h.update(chunk)
env = dict(os.environ, GOOS=goos, GOARCH=goarch, CGO_ENABLED='0')
flags = ['-s', '-w', '-X=main.runtimeURL=' + a.url,
         '-X=main.runtimeSHA256=' + h.hexdigest(), '-X=main.runtimeSize=' + str(size)]
if goos == 'windows':
    flags.append('-H=windowsgui')
output = a.output.resolve()
subprocess.run(['go', 'build', '-trimpath', '-ldflags=' + ' '.join(flags), '-o', str(output), './installer/bootstrap'], cwd=ROOT, env=env, check=True)
print(f'Wrote {output} ({output.stat().st_size} bytes); pinned SHA-256 {h.hexdigest()}, size {size}')
