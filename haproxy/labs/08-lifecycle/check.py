"""Run only on a private development machine. Temporary loopback admin listener."""
import http.client
import socket
import subprocess
import sys
import tempfile
import threading
import time
from http.server import BaseHTTPRequestHandler, HTTPServer
from pathlib import Path


def origin(name):
    class Handler(BaseHTTPRequestHandler):
        def do_GET(self):
            self.send_response(200)
            self.end_headers()
            self.wfile.write(name.encode())

        def log_message(self, *args):
            pass

    server = HTTPServer(('127.0.0.1', 0), Handler)
    threading.Thread(target=server.serve_forever, daemon=True).start()
    return server.server_port


def exercise(folder, config, processes):
    state = folder / 'servers.state'
    cfg = folder / 'live.cfg'
    with socket.socket() as web, socket.socket() as admin:
        for s in (web, admin):
            s.bind(('127.0.0.1', 0))
        port, control = web.getsockname()[1], admin.getsockname()[1]
        values = dict(PORT=port, ADMIN=control, STATE=state,
                      BLUE=origin('blue'), GREEN=origin('green'))
        for key, value in values.items():
            config = config.replace('@' + key + '@', str(value))
        cfg.write_text(config)

    def cli(command):
        with socket.create_connection(('127.0.0.1', control), 2) as conn:
            conn.sendall((command + '\n').encode())
            conn.shutdown(socket.SHUT_WR)
            with conn.makefile() as stream:
                return stream.read().strip()

    def start(old=None):
        args = ['haproxy', '-f', str(cfg)]
        subprocess.run(args + ['-c', '-q'], check=True)
        proc = subprocess.Popen(args + ['-db'] + (['-sf', str(old.pid)] if old else []))
        processes.append(proc)
        if old:
            old.wait(timeout=5)
        for _ in range(100):
            if proc.poll() is not None:
                break
            try:
                if 'Version:' in cli('show info'):
                    return proc
            except OSError:
                pass
            time.sleep(.03)
        raise RuntimeError('Check the supplied bind and stats socket settings.')

    def test(label, expected):
        results = []
        for _ in range(4):
            conn = http.client.HTTPConnection('127.0.0.1', port, timeout=2)
            conn.request('GET', '/')
            results.append(conn.getresponse().read().decode())
            conn.close()
        ok = results == [expected] * 4
        print('PASS' if ok else 'FAIL', label, 'expected', expected, 'x4 got', results)
        return ok

    current = start()
    passed = [test('cold start', 'blue')]
    for cmd in ['set weight api/green 100', 'set weight api/blue 0']:
        error = cli(cmd)
        if error:
            raise RuntimeError(error)
    passed.append(test('runtime switch', 'green'))
    state.write_text(cli('show servers state') + '\n')
    current = start(current)
    passed.append(test('graceful reload with snapshot', 'green'))
    current.terminate()
    current.wait(timeout=5)
    current = start()
    passed.append(test('restart with snapshot', 'green'))
    current.terminate()
    current.wait(timeout=5)
    state.unlink()
    start()
    passed.append(test('restart without snapshot', 'blue'))
    if not all(passed):
        raise ValueError('Check both snapshot directives and their scopes.')


if __name__ == '__main__':
    root = Path(sys.argv[1]) if len(sys.argv) > 1 else Path(__file__).resolve().parent
    children = []
    try:
        with tempfile.TemporaryDirectory() as tmp:
            try:
                exercise(Path(tmp), (root / 'haproxy.cfg').read_text(), children)
            finally:
                for proc in children:
                    if proc.poll() is None:
                        proc.terminate()
                        proc.wait(timeout=5)
    except Exception as error:
        sys.exit('STOP ' + str(error))
    print('PASS Lab 08')
