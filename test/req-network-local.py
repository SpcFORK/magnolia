#!/usr/bin/env python3
"""Exercise real loopback req responses and read failures on four targets."""
import http.server
import pathlib
import subprocess
import sys
import tempfile
import threading

class Handler(http.server.BaseHTTPRequestHandler):
    def do_GET(self):
        if self.path.startswith('/redirect'):
            self.send_response(302); self.send_header('Location', '/missing'); self.end_headers()
        elif self.path.startswith('/truncated'):
            self.send_response(200); self.send_header('Content-Length', '10'); self.end_headers(); self.wfile.write(b'x'); self.wfile.flush(); self.close_connection = True
        else:
            self.send_response(404); self.end_headers(); self.wfile.write(b'missing')
    def log_message(self, *_):
        pass

if len(sys.argv) != 2:
    raise SystemExit('usage: python3 test/req-network-local.py MAGNOLIA')
cli_arg = sys.argv[1]
if not cli_arg:
    raise SystemExit('MAGNOLIA path must not be empty')
cli_path = pathlib.Path(cli_arg).resolve()
if not cli_path.exists() or not cli_path.is_file():
    raise SystemExit(f'MAGNOLIA path must be an existing file: {cli_path}')
cli = str(cli_path)
server = http.server.ThreadingHTTPServer(('127.0.0.1', 0), Handler)
thread = threading.Thread(target=server.serve_forever, daemon=True); thread.start()
try:
    with tempfile.TemporaryDirectory() as temp:
        root = pathlib.Path(temp)
        entry = root / 'req.oak'
        base = 'http://127.0.0.1:%d' % server.server_port
        entry.write_text("""a := req({url:'%s/redirect'})
b := req({url:'%s/missing'})
c := req({url:'%s/truncated?token=private'})
print(string([a.type = :resp, a.resp.status = 302, b.type = :resp, b.resp.status = 404, c.type = :error, c.phase = :read, !import('str').contains?(c.error, 'private')]) + '\\n')
""" % (base,base,base))
        expected = '[true, true, true, true, true, true, true]\n'
        def run(args):
            result = subprocess.run(args, text=True, capture_output=True, timeout=120)
            if result.returncode != 0: raise AssertionError((args, result.returncode, result.stderr, result.stdout))
            return result.stdout
        for mode in ('-n', '-b'):
            output = run([cli, '--no-hints', mode, str(entry)])
            assert output == expected, (mode, output)
        js, go = root / 'req.js', root / 'req.go'
        run([cli, '--no-hints', 'build', '--web', '--entry', str(entry), '--output', str(js)])
        assert run(['node', str(js)]) == expected
        run([cli, '--no-hints', 'build', '--go', '--entry', str(entry), '--output', str(go)])
        assert run(['go', 'run', str(go)]) == expected
        print('req-network-local-ok')
finally:
    server.shutdown(); server.server_close(); thread.join()
