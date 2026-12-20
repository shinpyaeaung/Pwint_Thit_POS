"""Local synthetic stack. Never loads a POS environment file or connects to Compose."""
import base64
import hashlib
import http.client
import json
import os
from pathlib import Path
import re
import secrets
import socket
import subprocess as sp
import tempfile
import time
import uuid

ROOT = Path(__file__).resolve().parents[2]
ORIGIN = 'http://127.0.0.1:5173'


def port():
    with socket.socket() as sock:
        sock.bind(('127.0.0.1', 0))
        return sock.getsockname()[1]


def wait_until(check, label, timeout=20):
    end = time.monotonic() + timeout
    while time.monotonic() < end:
        try:
            if check():
                return
        except (ConnectionError, sp.CalledProcessError):
            pass
        time.sleep(.15)
    raise RuntimeError('deadline waiting for ' + label)


def fixture_id(n):
    return f'00000000-0000-0000-0000-{n:012d}'


def order():
    return dict(request_id=str(uuid.uuid4()), account_id=fixture_id(999),
                warehouse_id=fixture_id(12), pricing_mode='RETAIL', payment_method='CASH',
                tender_mmk='40000', items=[dict(product_id=fixture_id(20), unit_code='BOTTLE',
                units_per_pack='1', quantity='1', unit_price_mmk='40000', discount_mmk='0')])


class Stack:
    def __init__(self):
        self.db = self.api = None
        self.tokens = []
        self.temp = tempfile.TemporaryDirectory()
        self.path = Path(self.temp.name)
        self.api_port = port()

    def __enter__(self):
        try:
            self.setup()
            return self
        except BaseException:
            self.__exit__()
            raise

    def __exit__(self, *args):
        try:
            self.stop_api()
        finally:
            if self.db:
                sp.run(['docker', 'rm', '-fv', self.db], check=True, stdout=sp.DEVNULL)
            self.temp.cleanup()

    def setup(self):
        sp.run(['go', 'build', '-o', self.temp.name + '/', './cmd/api', './cmd/migrate'],
               cwd=ROOT / 'backend', check=True)
        password = secrets.token_hex(24)
        db_port = port()
        cid = sp.check_output(['docker', 'run', '-d', '--label', 'pwint.synthetic=true',
              '-p', f'127.0.0.1:{db_port}:5432', '-e', 'POSTGRES_PASSWORD',
              'postgres:17-alpine', '-c', 'shared_preload_libraries=pg_stat_statements'],
              text=True, env={**os.environ, 'POSTGRES_PASSWORD': password}).strip()
        if not re.fullmatch('[a-f0-9]{64}', cid):
            raise RuntimeError('unexpected container ID')
        self.db = cid
        self.env = dict(APP_ENV='test', HTTP_ADDR=f'127.0.0.1:{self.api_port}',
                        DATABASE_URL=f'postgres://postgres:{password}@127.0.0.1:{db_port}/postgres?sslmode=disable',
                        ALLOWED_ORIGINS=ORIGIN, LOG_LEVEL='error')
        self.ready_db()
        self.run('migrate', str(ROOT / 'database/migrations'))
        self.sql((ROOT / 'database/tests/fixture.sql').read_text() + """
        INSERT INTO app.product_units(product_id,unit_code,units_per_pack,retail_price_mmk,wholesale_price_mmk)
        VALUES ('00000000-0000-0000-0000-000000000020','BOTTLE',1,40000,35000);
        UPDATE app.batches SET finalized_at=now();
        CREATE EXTENSION pg_stat_statements;
        """)
        self.add_session(fixture_id(1))
        self.start_api()

    def run(self, name, *args):
        child = sp.Popen([str(self.path / name), *args], cwd=self.path, env=self.env,
                         stdout=sp.DEVNULL, stderr=sp.DEVNULL)
        if name == 'api':
            self.api = child
        elif child.wait() != 0:
            raise RuntimeError('isolated migration failed')

    def ready_db(self):
        wait_until(lambda: self.sql('SELECT 1') == '1', 'isolated PostgreSQL')

    def start_api(self):
        self.run('api')
        wait_until(lambda: self.request('/health')[0] == 200, 'API startup')

    def stop_api(self, crash=False):
        if self.api and self.api.poll() is None:
            self.api.kill() if crash else self.api.terminate()
            try:
                result = self.api.wait(timeout=15)
            except sp.TimeoutExpired:
                self.api.kill()
                self.api.wait()
                raise
            if not crash and result != 0:
                raise RuntimeError('API did not shut down gracefully')

    def sql(self, statement, database="postgres"):
        cmd = ['docker', 'exec', '-i', self.db, 'psql', '-h', '127.0.0.1', '-U', 'postgres',
               '-XAtq', '-v', 'ON_ERROR_STOP=1']
        cmd.extend(["-d", database])
        # Run only inside this process's new container. The password stays there.
        cmd[4:] = ['sh', '-c', 'PGPASSWORD="$POSTGRES_PASSWORD" exec "$@"', 'fixture', *cmd[4:]]
        result = sp.run(cmd, input=statement, capture_output=True, text=True, timeout=40)
        if result.returncode:
            raise sp.CalledProcessError(result.returncode, 'fixture SQL', stderr=result.stderr.splitlines()[:1])
        return result.stdout.strip()

    def add_session(self, actor):
        token = base64.urlsafe_b64encode(secrets.token_bytes(32)).decode().rstrip('=')
        digest = hashlib.sha256(token.encode()).hexdigest()
        self.sql(f"""INSERT INTO app.user_sessions(user_id,token_hash,expires_at)
                    VALUES('{uuid.UUID(actor)}',decode('{digest}','hex'),now()+interval '1 hour')""")
        self.tokens.append(token)

    def request(self, path, data=None, user=0, timeout=19):
        conn = http.client.HTTPConnection('127.0.0.1', self.api_port, timeout=timeout)
        try:
            headers = {'Origin': getattr(self, 'origin', ORIGIN), 'X-Pwint-Thit-Request': '1', 'Content-Type': 'application/json',
                       'Cookie': 'pwint_session=' + self.tokens[user]}
            conn.request('GET' if data is None else 'POST', '/api/v1' + path,
                         None if data is None else json.dumps(data), headers)
            response = conn.getresponse()
            return response.status, response.read()
        finally:
            conn.close()

    def expect(self, path, data=None, status=200, user=0):
        code, body = self.request(path, data, user)
        if code != status:
            raise RuntimeError(f'{path} expected {status}, received {code}')
        return json.loads(body)

    def verify(self, database="postgres"):
        for name in ('verify-integrity.sql', 'verify-cost-layers.sql'):
            text = (ROOT / 'scripts' / name).read_text()
            rows = self.sql(text, database).splitlines()
            if not rows or len(rows) != text.count('AS violations') or any(not r.endswith('|0') for r in rows):
                raise RuntimeError('integrity failed: ' + name)
            print(name, len(rows), 'checks passed')
