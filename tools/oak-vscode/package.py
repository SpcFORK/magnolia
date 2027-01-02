#!/usr/bin/env python3
"""Build or verify the reproducible, dependency-free source extension ZIP."""
import argparse
import io
from pathlib import Path
import zipfile

HERE = Path(__file__).resolve().parent
ROOT = HERE.parent.parent
OUTPUT = ROOT / 'tools/oak-vscode.zip'
FILES = {
    'CHANGELOG.md': HERE / 'CHANGELOG.md',
    'README.md': HERE / 'README.md',
    'language-configuration.json': HERE / 'language-configuration.json',
    'package.json': HERE / 'package.json',
    'syntaxes/oak.tmLanguage.json': HERE / 'syntaxes/oak.tmLanguage.json',
    'LICENSE': ROOT / 'LICENSE',
    'OAK-LICENSE': ROOT / 'OAK-LICENSE',
}


def archive_bytes():
    data = io.BytesIO()
    # Stored entries avoid zlib-version-dependent output across build hosts.
    with zipfile.ZipFile(data, 'w', compression=zipfile.ZIP_STORED) as archive:
        for name, path in sorted(FILES.items()):
            info = zipfile.ZipInfo('oak-vscode/' + name, date_time=(2020, 1, 1, 0, 0, 0))
            info.create_system = 3
            info.compress_type = zipfile.ZIP_STORED
            info.external_attr = 0o100644 << 16
            # Bundled inputs are text; normalize Windows checkouts to LF.
            archive.writestr(info, path.read_bytes().replace(b'\r\n', b'\n'))
    return data.getvalue()


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--check', action='store_true', help='fail if the checked-in ZIP is stale')
    args = parser.parse_args()
    data = archive_bytes()
    if args.check:
        if not OUTPUT.is_file() or OUTPUT.read_bytes() != data:
            parser.exit(1, f'{OUTPUT} is missing or stale; run {__file__}\n')
        print(f'{OUTPUT} is current')
    else:
        OUTPUT.write_bytes(data)
        print(f'wrote {OUTPUT} ({len(data)} bytes)')


if __name__ == '__main__':
    main()
