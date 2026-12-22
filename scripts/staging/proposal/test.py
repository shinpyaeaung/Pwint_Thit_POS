"""Local design test only. No POS, persistent credentials, mounts or published ports."""
import io
import os
from pathlib import Path
import secrets
import subprocess as sp
import tarfile
from tempfile import TemporaryDirectory

ROOT = Path(__file__).resolve().parent
IMAGE = 'sha256:04a3275f25d766cff8926d2e57b2ff34a783d6b12a702dc98bb82226d2d9a508'
DOCKER = ['docker', '--context', 'colima']
if sp.check_output(DOCKER + ['image', 'inspect', IMAGE, '--format',
                             '{{.Architecture}} {{.Config.User}} {{if index .Config "Volumes"}}volumes{{else}}none{{end}}'],
                   text=True).strip() != 'arm64 101 none':
    raise SystemExit('Unexpected test image')

with TemporaryDirectory() as folder:
    work = Path(folder)
    sp.run(['go', 'build', '-trimpath', '-o', work/'probe', ROOT/'probe.go'],
           env=dict(os.environ, GOARCH='arm64', GOOS='linux', CGO_ENABLED='0'), check=True)
    sp.run(['openssl', 'req', '-newkey', 'rsa:2048', '-x509', '-nodes', '-days', '1',
            '-subj', '/CN=offline fixture', '-addext', 'subjectAltName=DNS:staging.pwintthitdistribution.shop',
            '-keyout', work/'lab.key', '-out', work/'lab.crt'], stderr=sp.DEVNULL, check=True)
    password = secrets.token_urlsafe(32).encode()
    hashed = sp.check_output(['htpasswd', '-niB', '-C', '10', 'tester'], input=password+b'\n')
    archive = io.BytesIO()
    with tarfile.open(fileobj=archive, mode='w') as tar:
        for name, content in [('gate.conf', (ROOT/'gate.conf').read_bytes()), ('users', hashed),
                              ('secret', password), ('lab.key', (work/'lab.key').read_bytes()),
                              ('lab.crt', (work/'lab.crt').read_bytes()), ('probe', (work/'probe').read_bytes())]:
            info = tarfile.TarInfo(name)
            info.size = len(content)
            info.mode = 0o700 if name == 'probe' else 0o600
            tar.addfile(info, io.BytesIO(content))
    sp.run(DOCKER + ['run', '--rm', '--pull=never', '-i', '--network=none', '--read-only',
                     '--cap-drop=ALL', '--security-opt=no-new-privileges', '--memory=96m',
                     '--cpus=0.5', '--pids-limit=40', '--log-driver=none',
                     '--tmpfs=/tmp:rw,exec,nosuid,nodev,size=32m,mode=1777', '--entrypoint=/bin/sh',
                     IMAGE, '-ec', 'cd /tmp && tar xf - && nginx -v && nginx -t -p /tmp/ -c /tmp/gate.conf && exec ./probe'],
           input=archive.getvalue(), check=True)
