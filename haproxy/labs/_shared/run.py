import csv, http.client, os, re, shutil, socket, subprocess, sys, tempfile, threading, time
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from pathlib import Path

def require(ok, message):
    if not ok:
        raise ValueError(message)

def check(label, expected, got):
    print('PASS' if expected == got else 'FAIL', label, 'expected', expected, 'got', got)
    require(expected == got, 'Review this step in README.md and try again.')

def backend(color):
    class Handler(BaseHTTPRequestHandler):
        def do_GET(self):
            if self.path == '/ready':
                self.send_response(self.server.health)
                self.send_header('Content-Length','0')
                self.end_headers()
                return
            if self.path == '/hold' and color == 'blue':
                self.server.started.set()
                self.server.release.wait(4)
            self.send_response(500 if self.path=='/smoke' and self.server.broken else 200)
            self.end_headers()
            self.wfile.write(color.encode())
        def log_message(self,*args): pass
    server = ThreadingHTTPServer(('127.0.0.1',0),Handler)
    server.health = 200
    server.broken = False
    server.started = threading.Event()
    server.release = threading.Event()
    threading.Thread(target=server.serve_forever,daemon=True).start()
    return server

def cli(cmd):
    with socket.socket(socket.AF_UNIX if isinstance(addr,str) else socket.AF_INET) as s:
        s.settimeout(2)
        s.connect(addr)
        s.sendall((cmd+'\n').encode())
        s.shutdown(socket.SHUT_WR)
        return s.makefile().read().strip()

def stats():
    rows=csv.DictReader(cli('show stat').lstrip('# ').splitlines())
    return {r['svname']:(r['status'],r['weight']) for r in rows if r['pxname']=='api' and r['svname']!='BACKEND'}

def wait_for(test):
    for _ in range(60):
        result=test()
        if result: return
        time.sleep(.05)

def main(n):
    root=Path(sys.argv[0]).resolve().parent
    if n: root=Path(sys.argv[1]).resolve() if len(sys.argv)>1 else root
    else:
        require(len(sys.argv)==1,'Run python3 check.py with no arguments.')
        require(sys.prefix!=sys.base_prefix,'Activate .venv or run docker compose run --rm lab.')
        print('Python',sys.version.split()[0])
        require(sys.version_info >= (3,10),'Install Python 3.10+ and recreate .venv.')
    require(shutil.which('haproxy'),'Install HAProxy 3.0+ and add its sbin directory to PATH.')
    version=subprocess.check_output(['haproxy','-v'],text=True).splitlines()[0]
    if not n: print(version)
    require(int(version.split()[2].split('.')[0])>=3,'Install HAProxy 3.0+ or use Compose.')
    template=Path(sys.argv[0]).resolve().parent if n in (5,6,9) else root
    if n==0:
        require(shutil.which('openssl'),'Install OpenSSL 3.x and add its bin directory to PATH for Lab 07.')
        sslver=subprocess.check_output(['openssl','version'],text=True).strip()
        print(sslver)
        require(sslver.startswith('OpenSSL 3.'),'Use OpenSSL 3.x for Lab 07. On macOS see README.md.')
        require('+OPENSSL' in subprocess.check_output(['haproxy','-vv'],text=True),'Install a TLS-enabled HAProxy build for Lab 07.')
    cfg=(template/'haproxy.cfg').read_text()
    blue,green=backend('blue'),backend('green')
    with socket.socket() as probe:
        probe.bind(('127.0.0.1',0))
        port=probe.getsockname()[1]
    def get(path='/'):
        conn=http.client.HTTPConnection('127.0.0.1',port,timeout=6)
        conn.request('GET',path)
        response=conn.getresponse()
        data=response.read().decode()
        conn.close()
        return data if response.status==200 else str(response.status)
    def sample(count=6): return [get() for _ in range(count)]
    for key,value in [('PORT',port),('BLUE',blue.server_port),('GREEN',green.server_port)]:
        cfg=cfg.replace('@'+key+'@',str(value))
    with tempfile.TemporaryDirectory(dir='/tmp') as folder:
        old=os.getcwd()
        os.chdir(folder)
        global addr
        try:
            with socket.socket(socket.AF_UNIX): pass
            addr=folder+'/admin.sock'
            endpoint=addr+' mode 600'
        except PermissionError:
            with socket.socket() as tmp:
                tmp.bind(('127.0.0.1',0))
                addr=tmp.getsockname()
            endpoint='%s:%d'%addr
            print('Unix sockets unavailable. Using temporary loopback TCP.')
        Path('local.cfg').write_text(cfg.replace('@SOCK@',endpoint))
        subprocess.run(['haproxy','-c','-f','local.cfg'],check=True)
        proc=subprocess.Popen(['haproxy','-db','-f','local.cfg'])
        try:
            def ready():
                try: return 'Version:' in cli('show info')
                except OSError: return False
            wait_for(lambda: ready() or proc.poll()!=None)
            require(proc.poll()==None and ready(),'Keep the provided stats socket and bind settings.')
            if os.getenv('LIVE')=='1':
                print('HTTP http://127.0.0.1:'+str(port),'socket',addr,flush=True)
                proc.wait()
                return
            if n==0:
                check('HTTP GET /','blue',get())
                check('Runtime API',True,'Version:' in cli('show info'))
            if n==1:
                for path in ['/','/preview/job','/preview/','/previewish','/jobs']:
                    check(path,'green' if path.startswith('/preview/') else 'blue',get(path))
            if n==2:
                hits=sample(8)
                print('Requests',hits)
                check('counts',[4,4],[hits.count(x) for x in ['blue','green']])
                check('alternating',True,all(a!=b for a,b in zip(hits,hits[1:])))
            if n==3:
                check('healthy',['blue','green'],sorted(set(sample())))
                for code,down in [(503,True),(200,False),(302,True),(200,False)]:
                    green.health=code
                    wait_for(lambda: stats()['green'][0]==('DOWN' if down else 'UP'))
                    check('GET /ready returns '+str(code),'DOWN' if down else 'UP',stats()['green'][0])
                    check('traffic',['blue'] if down else ['blue','green'],sorted(set(sample())))
            if n==4:
                check('initial',['blue']*6,sample())
                for file,color in [('promote.txt','green'),('rollback.txt','blue')]:
                    commands=[s.strip() for s in (root/file).read_text().splitlines() if s.strip() and not s.startswith('#')]
                    for cmd in commands:
                        require(re.fullmatch(r'set weight api/(blue|green) (0|100)',cmd),'Use one set weight command per line with 0 or 100.')
                        check(cmd,'',cli(cmd))
                        require(any(int(w)>0 and st.startswith('UP') for st,w in stats().values()),'FAIL expected an active server after every step, got '+str(stats()))
                    state=stats()
                    print(file,state)
                    check('weights blue/green',['100','0'] if color=='blue' else ['0','100'],[state[c][1] for c in ('blue','green')])
                    check('new requests',[color]*6,sample())
            if n in (5,6,9):
                from practice import grade
                grade(n,root,blue,green,get)
            print('PASS Lab %02d'%n)
        finally:
            if proc.poll() is None: proc.terminate()
            proc.wait()
            os.chdir(old)

def run(n):
    try: main(n)
    except (Exception,KeyboardInterrupt) as e:
        print('STOP',e)
        if not n: print('Check PATH, loopback and temporary directory permissions. See Lab 00 for the Compose fallback.')
        sys.exit(1)
