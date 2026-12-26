#!/usr/bin/env python3
"""Package the Oak installer with a target Magnolia runtime; no third-party modules.

The runtime must have been built from the same source tree. The resulting
executable uses Magnolia's existing packed-source VFS format, not code signing.
"""
import argparse
from pathlib import Path
import struct

ROOT = Path(__file__).resolve().parent.parent
LICENSES = ["LICENSE", "OAK-LICENSE", "internal/readline/LICENSE",
            "internal/readline/LICENSE-Go", "internal/readline/unix/LICENSE",
            "internal/websocket/LICENSE", "internal/websocket/LICENSE-Go",
            "licenses/FLURRY-BSD-3-CLAUSE.txt"]


def mp_string(data):
    if len(data) > 0xffffffff:
        raise ValueError("entry too large")
    return b'\xdb' + struct.pack('>I', len(data)) + data


def windows_x64(data):
    if len(data) < 64 or data[:2] != b'MZ':
        return False
    off = struct.unpack_from('<I', data, 60)[0]
    return (off >= 64 and off + 24 <= len(data) and data[off:off+4] == b'PE\0\0'
            and struct.unpack_from('<H', data, off+4)[0] == 0x8664
            and not struct.unpack_from('<H', data, off+22)[0] & 0x2000)


def windows_subsystem(data):
    if not windows_x64(data):
        return None
    off = struct.unpack_from('<I', data, 60)[0]
    optional = off + 24
    size = struct.unpack_from('<H', data, off + 20)[0]
    if size < 70 or optional + size > len(data) or struct.unpack_from('<H', data, optional)[0] != 0x20b:
        return None
    return struct.unpack_from('<H', data, optional + 68)[0]


def main():
    p = argparse.ArgumentParser(description=__doc__)
    p.add_argument('--interp', type=Path, required=True, help='target console Magnolia runtime to install')
    p.add_argument('--launcher', type=Path, help='optional target launcher from the same tree (e.g. a Windows GUI-subsystem build)')
    p.add_argument('--target', choices=['windows-amd64', 'linux-amd64', 'linux-arm64', 'darwin-amd64', 'darwin-arm64'], default='windows-amd64')
    p.add_argument('--output', type=Path, required=True)
    a = p.parse_args()
    image = a.interp.read_bytes()
    launcher = a.launcher.read_bytes() if a.launcher else image
    target = a.target
    valid = windows_x64(image) if target == 'windows-amd64' else False
    if target.startswith('linux-') and len(image) >= 20 and image[:6] == b'\x7fELF\x02\x01':
        valid = struct.unpack_from('<H', image, 18)[0] == {'linux-amd64': 62, 'linux-arm64': 183}[target]
    if target.startswith('darwin-') and len(image) >= 8 and image[:4] == b'\xcf\xfa\xed\xfe':
        valid = struct.unpack_from('<I', image, 4)[0] == {'darwin-amd64': 0x1000007, 'darwin-arm64': 0x100000c}[target]
    if not valid:
        p.error('interpreter does not match the selected target')
    if target == 'windows-amd64':
        if not a.launcher or windows_subsystem(launcher) != 2:
            p.error('windows-amd64 requires --launcher built with -ldflags=-H=windowsgui')
        if windows_subsystem(image) != 3:
            p.error('--interp must be a Windows console-subsystem executable')
    elif a.launcher:
        p.error('--launcher is supported only for windows-amd64')
    notices = b''.join(('===== ' + f + ' =====\n\n').encode() + (ROOT / f).read_bytes() + b'\n\n' for f in LICENSES)
    files = {
        '__oak_entry__': b'installer/main.oak',
        'installer/main.oak': (ROOT / 'installer/main.oak').read_bytes(),
        'payload/magnolia': image,
        'payload/magnolia-licenses.txt': notices,
    }
    encoded = bytes([0x80 + len(files)]) + b''.join(mp_string(k.encode()) + mp_string(v) for k, v in files.items())
    if len(encoded) > 64 * 1024 * 1024:
        p.error('packed VFS exceeds 64 MiB')
    # A zero-length Oak bundle precedes the packed VFS. Its manifest causes
    # the launcher to interpret the pinned source entry using embedded libs.
    trailer = b'0'.rjust(24) + b'oak \x19\x98\x10\x15' + encoded + str(len(encoded)).encode().rjust(24) + b'vfs \x01\x00\x00\x00'
    with a.output.open('xb') as out:
        out.write(launcher)
        out.write(trailer)
    a.output.chmod(0o755)
    print(f'Wrote {a.output} ({a.output.stat().st_size} bytes)')


if __name__ == '__main__':
    main()
