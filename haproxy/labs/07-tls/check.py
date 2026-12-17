"""Run three loopback HTTPS probes using ephemeral identities."""
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from pathlib import Path
from contextlib import ExitStack
import socket, ssl, subprocess, sys, tempfile, threading, time

class Origin(BaseHTTPRequestHandler):
    def do_GET(self):
        self.send_response(200)
        self.end_headers()
        self.wfile.write(b'TLS' if isinstance(self.connection, ssl.SSLSocket) else b'plain')
    def log_message(self, *args):
        pass

def identity(folder, name):
    subprocess.run(['openssl','req','-x509','-newkey','ec','-pkeyopt','ec_paramgen_curve:P-256',
                    '-noenc','-days','1','-subj','/CN=localhost','-addext','subjectAltName=DNS:localhost',
                    '-keyout',name+'.key','-out',name+'.crt'], cwd=folder, check=True, stderr=subprocess.PIPE)
    cert=(folder/(name+'.crt')).read_text()
    (folder/(name+'.pem')).write_text(cert+(folder/(name+'.key')).read_text())
    return ssl.PEM_cert_to_DER_cert(cert)

def probe(port, ctx, names):
    with socket.create_connection(('127.0.0.1',port),timeout=2) as raw:
        with ctx.wrap_socket(raw,server_hostname='localhost') as client:
            name=names[client.getpeercert(binary_form=True)]
            client.sendall(b'GET / HTTP/1.0\r\nHost: localhost\r\nConnection: close\r\n\r\n')
            data=client.makefile('rb').read()
            if b' 200 ' not in data.splitlines()[0]:
                return name, data.splitlines()[0].decode()
            return name,data.partition(b'\r\n\r\n')[2].decode()

def main():
    root=Path(sys.argv[1]) if len(sys.argv)>1 else Path(__file__).resolve().parent
    cfg=(root/'haproxy.cfg').read_text()
    with tempfile.TemporaryDirectory() as tmp, ExitStack() as stack:
        folder=Path(tmp)
        names={identity(folder,n):n for n in ('edge','origin')}
        ctx=ssl.SSLContext(ssl.PROTOCOL_TLS_CLIENT)
        for cert in names:
            ctx.load_verify_locations(cadata=cert)
        for label in ['HTTP','HTTPS']:
            app=stack.enter_context(ThreadingHTTPServer(('127.0.0.1',0),Origin))
            if label=='HTTPS':
                tls=ssl.SSLContext(ssl.PROTOCOL_TLS_SERVER)
                tls.load_cert_chain(folder/'origin.pem')
                app.socket=tls.wrap_socket(app.socket,server_side=True)
            threading.Thread(target=app.serve_forever,daemon=True).start()
            stack.callback(app.shutdown)
            cfg=cfg.replace('@'+label+'@',str(app.server_port))
        tests={'TERM':('edge','plain'),'PASS':('origin','TLS'),'RE':('edge','TLS')}
        ports={}
        with ExitStack() as reserved:
            for label in tests:
                s=reserved.enter_context(socket.socket())
                s.bind(('127.0.0.1',0))
                ports[label]=s.getsockname()[1]
                cfg=cfg.replace('@'+label+'@',str(ports[label]))
            (folder/'local.cfg').write_text(cfg)
            subprocess.run(['haproxy','-c','-f','local.cfg'],cwd=folder,check=True)
        proc=subprocess.Popen(['haproxy','-db','-f','local.cfg'],cwd=folder)
        stack.callback(proc.wait)
        stack.callback(proc.terminate)
        errors=0
        for label,expected in tests.items():
            try:
                for attempt in range(60):
                    try:
                        got=probe(ports[label],ctx,names)
                        break
                    except ConnectionRefusedError:
                        if attempt==59 or proc.poll() is not None: raise
                        time.sleep(.05)
            except (OSError,IndexError,KeyError) as e:
                got='HTTPS probe failed: '+str(e)
            errors+=got!=expected
            print('PASS' if got==expected else 'FAIL',label,'expected',expected,'got',got)
        section=cfg.split('listen reencrypt')[-1].split('listen ')[0]
        line=next((' '.join(line.split('#')[0].split()) for line in section.splitlines()
                   if line.strip().startswith('server app ')),'')
        verified=all(k in line+' ' for k in
                     ['verify required ','ca-file origin.crt ','verifyhost localhost '])
        print('PASS' if verified else 'FAIL','explicit origin trust and hostname expected True got',verified)
        if errors or not verified: return 1
        print('PASS Lab 07')
        return 0

if __name__=='__main__':
    try:
        sys.exit(main())
    except (OSError,subprocess.CalledProcessError) as e:
        print('STOP',e,getattr(e,'stderr',''), 'Check openssl 3.x, haproxy -vv (+OPENSSL) and config syntax.')
        sys.exit(1)
