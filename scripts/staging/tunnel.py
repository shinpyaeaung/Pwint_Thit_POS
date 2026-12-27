"""Prepare and verify the private ingress file. Never start or publish a tunnel."""
import json
import os
import subprocess as sp
from uuid import UUID
from local import HOST, LAB, require

runtime = LAB/'tunnel-runtime'
credentials = runtime/'pwint-pos-staging.json'
config = runtime/'config.yml'
ca = LAB/'shared/ca.crt'
for path in (LAB, runtime, credentials):
    require(not path.is_symlink() and path.stat().st_uid == os.getuid()
            and path.stat().st_mode & 0o077 == 0, 'Unsafe private path')
require(ca.is_file() and not ca.is_symlink(), 'Missing local CA')
identity = str(UUID(json.loads(credentials.read_text())['TunnelID']))
contents = f"""tunnel: {identity}
credentials-file: {json.dumps(str(credentials))}
metrics: 127.0.0.1:20241
ingress:
  - hostname: {HOST}
    service: https://127.0.0.1:18088
    originRequest:
      originServerName: {HOST}
      caPool: {json.dumps(str(ca))}
      noTLSVerify: false
  - service: http_status:404
"""
os.umask(0o077)
if not config.exists():
    with config.open('x') as f:
        f.write(contents)
require(not config.is_symlink() and config.stat().st_mode & 0o077 == 0
        and config.read_text() == contents, 'Unexpected ingress config or permissions')
cmd = ['cloudflared', 'tunnel', '--config', str(config), 'ingress']
env = dict(PATH=os.environ['PATH'], HOME=str(runtime))
sp.run(cmd+['validate'], check=True, env=env)
for host in [HOST, 'pwintthitdistribution.shop', 'www.'+HOST, 'localhost', HOST+'.invalid']:
    for path in ['/', '/api/v1/auth/me']:
        result = sp.check_output(cmd+['rule','https://'+host+path], env=env, text=True,
                                 stderr=sp.STDOUT)
        expected = 'https://127.0.0.1:18088' if host == HOST else 'http_status:404'
        require(expected in result, 'Unexpected ingress match')
print('PASS exact HTTPS origin and catch-all 404 for ten rule checks')
