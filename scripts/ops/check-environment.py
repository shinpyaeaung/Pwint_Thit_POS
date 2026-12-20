"""Check literal deployment env files without displaying resolved settings."""
from pathlib import Path
import re
import sys


def check(path):
    path = Path(path)
    if not path.is_file() or path.is_symlink() or path.stat().st_mode & 0o077:
        raise SystemExit('Use a private, regular environment file with mode 0600')
    values = {}
    for line in path.read_text().splitlines():
        if not line or line.startswith('#'):
            continue
        key, sep, value = line.partition('=')
        if key in values or not sep or not re.fullmatch(r'[a-zA-Z0-9_.@-]+', value):
            raise SystemExit('Use unique, nonempty literal assignments only')
        values[key] = value
    secrets = ['POSTGRES_PASSWORD', 'MIGRATION_PASSWORD', 'RUNTIME_PASSWORD', 'OTP_HMAC_SECRET']
    required = secrets + ['RESEND_API_KEY', 'RESEND_FROM_EMAIL', 'PUBLIC_HOST', 'WEB_PORT', 'POS_ENV', 'RELEASE']
    if set(values) != set(required) or values['POS_ENV'] not in ('production', 'staging'):
        raise SystemExit('Invalid deployment environment or fields')
    if any(not re.fullmatch('[0-9a-fA-F]{64}', values[k]) for k in secrets):
        raise SystemExit('Generate independent 32-byte hexadecimal secrets')
    if len({values[k] for k in secrets}) != len(secrets):
        raise SystemExit('Credentials must differ')
    if not re.fullmatch(r'[a-z0-9][a-z0-9.-]+\.[a-z]{2,}', values['PUBLIC_HOST']):
        raise SystemExit('Use a DNS host without scheme or port')
    if not re.fullmatch(r'[^@]+@[^@]+\.[a-zA-Z]+', values['RESEND_FROM_EMAIL']) or values['RESEND_FROM_EMAIL'].lower().endswith('@resend.dev'):
        raise SystemExit('Use a verified sender domain')
    if not values['WEB_PORT'].isdigit() or not 1024 <= int(values['WEB_PORT']) <= 65535:
        raise SystemExit('Choose an unprivileged loopback port')
    return values


if __name__ == '__main__':
    if len(sys.argv) not in (2, 3):
        raise SystemExit('Provide one deployment env file or a staging and production pair')
    settings = [check(path) for path in sys.argv[1:]]
    if len(settings) == 2:
        a, b = settings
        keys = [k for k in a if k.endswith('PASSWORD') or k in ('RESEND_API_KEY', 'OTP_HMAC_SECRET')]
        if any(a[k] == b[k] for k in ('POS_ENV', 'PUBLIC_HOST', 'WEB_PORT')) or {a[k] for k in keys} & {b[k] for k in keys}:
            raise SystemExit('Deployment environments overlap')
    print('PASS deployment file structure and supplied isolation checks')
