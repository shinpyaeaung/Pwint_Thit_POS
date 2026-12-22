"""Local-only tester file management. Never accept passwords on the command line."""
import fcntl
import getpass
import warnings
import os
import re
import secrets
import subprocess
import sys
import tempfile
from contextlib import contextmanager
from local import LAB, require

GATE = LAB/'shared/gateway'
USERS = GATE/'users'
EMPTY = '# No testers enabled\n'


@contextmanager
def exclusive():
    with (LAB/'gateway.lock').open('a') as lock:
        fcntl.flock(lock, fcntl.LOCK_EX | fcntl.LOCK_NB)
        for path in [GATE, USERS, GATE/'tls.key']:
            require(not path.is_symlink() and path.stat().st_uid == os.getuid()
                    and path.stat().st_mode & 0o077 == 0, 'Unsafe gateway permissions')
        yield


def save(content):
    with tempfile.NamedTemporaryFile(mode='w', dir=GATE, delete=False) as tmp:
        tmp.write(content or EMPTY)
    os.replace(tmp.name, USERS)


def issue(name, password=None):
    require(re.fullmatch('[a-z][a-z0-9_-]{2,31}', name), 'Invalid tester ID')
    if password is None:
        password = secrets.token_urlsafe(32)
    require(re.fullmatch('[!-~]{32,64}', password) and len(set(password)) >= 16,
            'Use a unique 32–64 character password manager secret')
    line = subprocess.check_output(['/usr/sbin/htpasswd','-niB','-C','10',name],
                                   input=password+'\n', text=True).strip()
    require(line.startswith(name+':$2') and '$10$' in line, 'Expected bcrypt')
    return password, line+'\n'


if __name__ == '__main__':
    require(len(sys.argv)==3 and sys.argv[1] in ('add','revoke'), 'Use add|revoke tester-id')
    _, action, name = sys.argv
    with exclusive():
        rows = USERS.read_text().splitlines(True)
        remaining = [r for r in rows if not r.startswith(name+':')]
        if action == 'revoke':
            require(rows != remaining, 'Unknown tester')
            save(''.join(remaining))
        else:
            require(rows == remaining and sys.stdout.isatty(), 'Existing ID or no private terminal')
            warnings.simplefilter('error', getpass.GetPassWarning)
            password = getpass.getpass('New password manager secret: ')
            require(password == getpass.getpass('Repeat: '), 'Mismatch')
            for line in rows:
                if line.startswith('#'):
                    continue
                existing = line.split(':',1)[0]
                result = subprocess.run(['/usr/sbin/htpasswd','-iv',USERS,existing],
                                        input=password+'\n', text=True, capture_output=True)
                require(result.returncode == 3, 'Reused password or verification failure')
            _, row = issue(name, password)
            save(''.join(rows)+row)
