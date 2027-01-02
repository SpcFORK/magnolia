#!/usr/bin/env python3
"""Verify the default native transport with a local HTTP fixture, not the internet."""
import http.server
import os
import pathlib
import subprocess
import sys
import tempfile
import threading

class Handler(http.server.BaseHTTPRequestHandler):
    def do_GET(self):
        payload = b'<title>Local</title><p>Fetched locally</p>'
        self.send_response(200)
        self.send_header('content-type', 'text/html; charset=utf-8')
        self.send_header('content-length', str(len(payload)))
        self.end_headers()
        self.wfile.write(payload)
    def log_message(self, *_):
        pass

if len(sys.argv) != 2:
    raise SystemExit('usage: python3 test/browser-network-local.py MAGNOLIA')
cli_path = pathlib.Path(sys.argv[1]).expanduser().resolve()
if not cli_path.is_file():
    raise SystemExit(f'invalid MAGNOLIA path (not a file): {cli_path}')
if not os.access(cli_path, os.X_OK):
    raise SystemExit(f'invalid MAGNOLIA path (not executable): {cli_path}')
cli = str(cli_path)
server = http.server.ThreadingHTTPServer(('127.0.0.1', 0), Handler)
thread = threading.Thread(target=server.serve_forever, daemon=True)
thread.start()
try:
    with tempfile.TemporaryDirectory() as temp:
        entry = pathlib.Path(temp) / 'browser.oak'
        entry.write_text("b := import('web-browser').create({})\nr := b.navigate('http://127.0.0.1:%d/')\ns := b.snapshot()\nprint(string([r.value.type, s.title, s.lines]))\n" % server.server_port)
        for mode in ('-n', '-b'):
            result = subprocess.run([cli, '--no-hints', mode, str(entry)], text=True, capture_output=True, timeout=30)
            assert result.returncode == 0, (mode, result.stderr, result.stdout)
            assert result.stdout == "[:ok, 'Local', ['Fetched locally']]", (mode, result.stdout)
        print('browser-network-local-ok')
finally:
    server.shutdown()
    server.server_close()
    thread.join()
