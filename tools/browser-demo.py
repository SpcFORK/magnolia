#!/usr/bin/env python3
"""Build and serve the Magnolia browser sample from the current checkout."""
import argparse
import functools
import http.server
import os
from pathlib import Path
from urllib.parse import urlsplit
import shutil
import subprocess
import sys
import tempfile

ROOT = Path(__file__).resolve().parent.parent
SOURCE = ROOT / 'samples' / 'text-browser'


class SampleHandler(http.server.SimpleHTTPRequestHandler):
    def send_head(self):
        # Do not let a cached pre-module demo survive an upgrade via 304.
        if urlsplit(self.path).path in ('/', '/index.html', '/browser-demo.js', '/browser-web-lib.mjs'):
            for name in ('If-Modified-Since', 'If-None-Match'):
                if name in self.headers:
                    del self.headers[name]
        return super().send_head()

    def end_headers(self):
        # A sandboxed iframe without allow-same-origin has Origin: null. ES
        # modules require CORS even when their URLs point at this same server.
        # Only the two public sample module files receive wildcard CORS.
        if urlsplit(self.path).path in ('/browser-demo.js', '/browser-web-lib.mjs'):
            self.send_header('Access-Control-Allow-Origin', '*')
        self.send_header('Cache-Control', 'no-store')
        super().end_headers()


def main():
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--magnolia', help='path to a trusted built Magnolia binary within the repository (default: go run .)')
    parser.add_argument('--site', type=Path, default=ROOT / 'tmp' / 'text-browser-site', help='directory for the generated site')
    parser.add_argument('--host', default='0.0.0.0', help='listen interface (default: 0.0.0.0)')
    parser.add_argument('--port', type=int, default=4174, help='listen port (default: 4174)')
    parser.add_argument('--voxel', action='store_true', help='opt in to the bounded Voxel script adapter')
    parser.add_argument('--prepare-only', action='store_true', help='build the site without starting a server')
    args = parser.parse_args()
    if not 0 <= args.port <= 65535:
        parser.error('--port must be between 0 and 65535')
    site = args.site.resolve()
    if site == SOURCE.resolve():
        parser.error('--site must differ from the sample source directory')
    site.mkdir(parents=True, exist_ok=True)
    # Always compile the Oak entry point: the generated bundle is intentionally
    # not checked in and a stale bundle may be incompatible with the sources.
    if args.magnolia:
        magnolia_path = Path(args.magnolia).resolve()
        if not magnolia_path.is_file():
            parser.error('--magnolia must point to an existing file')
        try:
            magnolia_path.relative_to(ROOT)
        except ValueError:
            parser.error('--magnolia must be located within the repository root')
        executable = [str(magnolia_path)]
    else:
        executable = ['go', 'run', '.']
    fd, temp_name = tempfile.mkstemp(prefix='.browser-web-', suffix='.mjs', dir=site)
    os.close(fd)
    staged = Path(temp_name)
    entry = 'samples/browser-voxel-web-lib.oak' if args.voxel else 'samples/browser-web-lib.oak'
    cmd = executable + ['--no-hints', 'build', '--web', '--esm', '--entry', entry, '--output', str(staged)]
    try:
        subprocess.run(cmd, cwd=ROOT, check=True)
        if not staged.is_file() or staged.stat().st_size == 0:
            raise OSError('compiler produced no browser library')
        staged.replace(site / 'browser-web-lib.mjs')
    except (OSError, subprocess.CalledProcessError) as exc:
        print(f'Could not build Magnolia browser library: {exc}', file=sys.stderr)
        return 1
    finally:
        staged.unlink(missing_ok=True)
    for name in ('index.html', 'browser-demo.js'):
        shutil.copy2(SOURCE / name, site / name)
    print(f'Browser sample built in {site}', flush=True)
    if args.prepare_only:
        return 0
    handler = functools.partial(SampleHandler, directory=os.fspath(site))
    try:
        with http.server.ThreadingHTTPServer((args.host, args.port), handler) as server:
            shown_host = 'localhost' if args.host in ('0.0.0.0', '::') else args.host
            print(f'Browser sample: http://{shown_host}:{server.server_port}/', flush=True)
            print('The server exposes this sample on the requested interface. Press Ctrl-C to stop.', flush=True)
            try:
                server.serve_forever()
            except KeyboardInterrupt:
                pass
    except OSError as exc:
        print(f'Could not start browser sample server: {exc}', file=sys.stderr)
        return 1
    return 0


if __name__ == '__main__':
    raise SystemExit(main())
