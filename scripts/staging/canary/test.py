"""One temporary static page. Never use with a running app or add a DNS record here."""
import base64, concurrent.futures, json, os, secrets, shutil, signal
import subprocess as sp
import tempfile, time, uuid
from pathlib import Path
from external import measure, disconnected

lab = Path.home()/'.local/share/pwint-staging'
host = 'staging.pwintthitdistribution.shop'
gate, connector, network = 'pwint-test-page', 'pwint-test-link', 'pwint-test-only'
nginx = 'nginx@sha256:83cc137be6094da4a311e2882a048eb15d463ff06250f4c05dd611d27468bdce'
cf = 'cloudflare/cloudflared@sha256:1984c699f48667554b8249e4f4953bf3d217ec20a9f6974a3770fb79712087e4'
page = '<!doctype html><title>Private test</title><p>Connection verified.</p>'
creds = lab/'tunnel-runtime/pwint-pos-staging.json'
name = 'probe'
password = secrets.token_urlsafe(32)
os.umask(0o077)


def check(ok, label):
    if not ok:
        raise RuntimeError(label)


def docker(*args, data=None):
    return sp.check_output(['docker','--context','colima-pwint-staging',*args],
                           input=data, text=True, timeout=20).strip()


def probe(local, path='/', auth='', method='GET', extra=()):
    cmd = ['curl','-q','--noproxy','*','--max-time','12','-sS','-i','-X',method,
           '-K','-',*extra, 'https://'+host+path]
    config = ''
    if auth:
        value = base64.b64encode((name+':'+auth).encode()).decode()
        config = 'header = "Authorization: Basic '+value+'"\n'
    if local:
        result = docker('exec','-i',gate,*cmd,'--connect-to',host+':443:127.0.0.1:18088',
                        '--cacert','/test/tls.crt','-H','X-Forwarded-Proto: https',data=config)
    else:
        result = sp.check_output(cmd,input=config,text=True,timeout=15)
    headers, _, body = result.partition('\n\n')
    code = int(headers.split()[1])
    fields = {k.lower(): v.strip() for k,v in (l.split(':',1) for l in headers.splitlines()[1:] if ':' in l)}
    return code, fields, body.strip()


def verify(local):
    ids = set()
    def expect(status, **kw):
        code, fields, body = probe(local, **kw)
        check(code == status, f'expected {status}, got {code}')
        check('no-store' in fields.get('cache-control','') and 'private' in fields['cache-control'], 'cache policy')
        check('age' not in fields and fields.get('cf-cache-status','').upper() in ('','BYPASS','DYNAMIC'), 'cache hit')
        if not local:
            check('cf-ray' in fields,'missing edge evidence')
        check(fields.get('x-test-request') and fields['x-test-request'] not in ids,'replayed response')
        ids.add(fields['x-test-request'])
        check((body == page if code == 200 else page not in body), 'unexpected content')
        if code == 401:
            check('Basic' in fields.get('www-authenticate',''), 'challenge')
        time.sleep(.55)
    expect(401)
    expect(401,auth='invalid')
    expect(200,auth=password)
    expect(200,auth=password)
    expect(401)
    expect(401,path='/assets/test.js')
    expect(401,path='/deep/link')
    expect(401,path='/index.html')
    expect(401,path='/?test=1',extra=('-H','Cookie: synthetic=1'))
    expect(401,auth='invalid',path='/assets/test.js')
    expect(401,path='/api/v1/auth/me',extra=('-H','X-Forwarded-User: test'))
    expect(401,path='/api/v1/health',method='OPTIONS')
    expect(401,path='/api/v1/auth/request-otp',method='POST')
    expect(404,path='/api/v1/auth/me',auth=password)
    if local:
        expect(421,extra=('-H','Host: wrong.invalid'))
    print('PASS', 'local' if local else 'edge', len(ids), 'TLS, denial, cache and static-only checks')
    time.sleep(3)
    def burst(_):
        code, _, body = probe(local)
        check(code in (401,429) and page not in body, 'burst response')
        return code
    with concurrent.futures.ThreadPoolExecutor(12) as pool:
        codes = list(pool.map(burst,range(12)))
    check(set(codes)=={401,429},'throttling')
    print('PASS throttled',codes.count(429),'of 12')
    time.sleep(4)


def run(folder, online):
    web, link = folder/'web', folder/'link'
    web.mkdir()
    link.mkdir()
    (web/'page').mkdir()
    (web/'page/index.html').write_text(page)
    shutil.copyfile(Path(__file__).with_name('nginx.conf'),web/'nginx.conf')
    (web/'users').write_bytes(sp.check_output(['/usr/sbin/htpasswd','-niB','-C','10',name],
                                               input=(password+'\n').encode()))
    sp.run(['openssl','req','-x509','-nodes','-newkey','rsa:2048','-days','1','-subj','/CN='+host,
            '-addext','subjectAltName=DNS:'+host,'-keyout',web/'tls.key','-out',web/'tls.crt'],
           check=True,stderr=sp.DEVNULL)
    shutil.copyfile(web/'tls.crt',link/'tls.crt')
    common = ['run','--rm','-d','--pull=never','--read-only','--cap-drop=ALL',
              '--security-opt=no-new-privileges','--user',f'{os.getuid()}:{os.getgid()}',
              '--tmpfs','/tmp:rw,nosuid,nodev,noexec,size=16m','--memory=128m','--log-driver=none']
    # Docker's VM resolver intermittently times out for the disposable bridge.
    # Pin only this static canary namespace to a public resolver. The connector
    # shares this namespace and inherits the resolver without changing TLS or
    # the POS staging stack.
    docker(*common,'--name',gate,'--dns','1.1.1.1','--network',network,'-v',str(web)+':/test:ro',
           '--entrypoint','nginx',nginx,'-e','stderr','-c','/test/nginx.conf','-g','daemon off;')
    try:
        check(not docker('port',gate),'host binding')
        check(docker('inspect','--format','{{.HostConfig.NetworkMode}}',gate)==network, 'wrong network')
        check('proxy_pass' not in (web/'nginx.conf').read_text(), 'unexpected upstream')
        check(not docker('exec',gate,'sh','-c',
                         "grep -E '00000000:46A8|00000000000000000000000000000000:46A8' /proc/net/tcp* || true"),
              'unexpected wildcard binding')
        check('0100007F:46A8' in docker('exec',gate,'cat','/proc/net/tcp'), 'loopback missing')
        verify(True)
        if not online:
            return
        measure('/',530)
        identity = str(uuid.UUID(json.loads(creds.read_text())['TunnelID']))
        shutil.copyfile(creds,link/'tunnel.json')
        (link/'config.yml').write_text(f"""tunnel: {identity}
credentials-file: /link/tunnel.json
metrics: 127.0.0.1:20241
protocol: http2
ingress:
  - hostname: {host}
    service: https://127.0.0.1:18088
    originRequest:
      originServerName: {host}
      caPool: /link/tls.crt
      noTLSVerify: false
  - service: http_status:404
""")
        args = ['--network','container:'+gate,'-v',str(link)+':/link:ro',cf,
                'tunnel','--config','/link/config.yml']
        docker(*[x for x in common if x!='-d'],*args,'ingress','validate')
        for cycle in range(2):
            watchdog = None
            cid = docker(*common,'--name',connector,*args,'run')
            try:
                # Stop a stranded connector even if the interactive test runner exits.
                watchdog = sp.Popen(['sh','-c','sleep 110 && exec docker --context colima-pwint-staging kill "$1"',
                                     'guard',cid],start_new_session=True,stdout=sp.DEVNULL,stderr=sp.DEVNULL)
                time.sleep(2)
                for _ in range(30):
                    if docker('exec',gate,'curl','-s','--retry','3','--retry-connrefused','--max-time','2','-o','/dev/null','-w','%{http_code}',
                              'http://127.0.0.1:20241/ready') == '200':
                        break
                    time.sleep(1)
                else:
                    raise RuntimeError('connector not ready')
                print('PASS connector ready',cycle+1)
                time.sleep(5)
                for _ in range(8):
                    try:
                        measure('/',401)
                        measure('/api/v1/auth/me',401)
                        measure('/assets/test.js',401)
                        break
                    except RuntimeError:
                        time.sleep(8)
                else:
                    raise RuntimeError('edge did not converge to protected canary')
                if online == 'full':
                    verify(False)
            finally:
                docker('kill',cid)
                if watchdog and watchdog.poll() is None:
                    os.killpg(watchdog.pid, signal.SIGTERM)
                    watchdog.wait()
                print('Connector terminated')
            time.sleep(4)
            check(not docker('ps','-q','--filter','name=^/'+connector+'$'),'connector remained')
            disconnected()
    finally:
        docker('kill',gate)


if __name__ == '__main__':
    import sys
    check(sys.argv[1:] in (['local'],['anonymous'],['full']), 'choose local or canary')
    check(os.getuid()!=0 and docker('info','--format','{{.Name}}')=='colima-pwint-staging'
          and not docker('ps','-q'),'require idle staging daemon')
    def interrupt(*_):
        raise KeyboardInterrupt
    signal.signal(signal.SIGTERM,interrupt)
    signal.signal(signal.SIGHUP,interrupt)
    docker('network','create',network)
    try:
        with tempfile.TemporaryDirectory(dir=lab/'shared') as tmp:
            run(Path(tmp),None if sys.argv[1]=='local' else sys.argv[1])
    finally:
        docker('network','rm',network)
