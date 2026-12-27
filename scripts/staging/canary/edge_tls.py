"""Test the site's advertised HTTPS record with strict certificate verification."""
import base64
import functools
import subprocess as sp

HOST = 'staging.pwintthitdistribution.shop'


@functools.lru_cache(maxsize=1)
def advertised_config():
    wire = sp.check_output(['dig','+tcp','+tries=1','+time=4','@1.1.1.1',
                            HOST,'TYPE65','+short'], text=True).split()
    record = bytes.fromhex(''.join(wire[2:]))
    if record[:3] != bytes([0,1,0]) or len(record) != int(wire[1]):
        raise ValueError('unexpected HTTPS record')
    rest = record[3:]
    while rest:
        key, size = int.from_bytes(rest[:2],'big'), int.from_bytes(rest[2:4],'big')
        if key == 5:
            return base64.b64encode(rest[4:4+size]).decode()
        rest = rest[4+size:]
    raise ValueError('No advertised ECH configuration')


def request(path='/', method='GET', headers=(), encrypted=True):
    args = ['openssl','s_client','-quiet','-connect',HOST+':443','-servername',HOST,
            '-verify_hostname',HOST,'-verify_return_error','-alpn','http/1.1']
    if encrypted:
        args += ['-ech_config_list',advertised_config()]
    message = '\r\n'.join([method+' '+path+' HTTP/1.1','Host: '+HOST,'Connection: close',
                           'Content-Length: 0',*headers,'',''])
    p = sp.run(args,input=message,text=True,capture_output=True,timeout=12)
    if p.returncode or not p.stdout.startswith('HTTP/1.1 '):
        raise RuntimeError('verified TLS exchange failed: '+p.stderr[-240:])
    return p.stdout


if __name__ == '__main__':
    for encrypted in (False,True):
        try:
            print('ECH',encrypted,request(encrypted=encrypted).splitlines()[0])
        except RuntimeError as e:
            print(e)
