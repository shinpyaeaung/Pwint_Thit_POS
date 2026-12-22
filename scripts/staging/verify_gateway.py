"""Offline verification with disposable identities, only when the tester list is empty."""
import base64
import http.client
import json
import os
import re
import socket
import ssl
import subprocess as sp
import sys
import tempfile
import time
from concurrent.futures import ThreadPoolExecutor
from local import LAB, ROOT, HOST, check, compose, require
from tester import USERS, EMPTY, exclusive, issue, save


def browser(who, password, revoked):
    with tempfile.TemporaryDirectory(dir=LAB) as profile:
        env = dict(os.environ, LAB=str(LAB), PLAYWRIGHT_BROWSERS_PATH=str(LAB/'browsers'),
                   TEST_PROFILE=profile, DEBUG='')
        sp.run([sys.executable, LAB/'pwint-nss-lab.py', profile], env=env, check=True)
        sp.run(['pnpm','--dir','frontend','exec','node',ROOT/'scripts/staging/browser.cjs'],
               cwd=ROOT, env=env, input=json.dumps(dict(username=who,password=password,who=who,revoked=revoked)),
               text=True, check=True, timeout=100)


def integrity():
    def query(sql):
        return compose('exec','-T','-u','postgres','postgres','psql','-XAtq',
                       '-v','ON_ERROR_STOP=1','-U','pwint_migrate','-d','pwint_staging',data=sql)
    require(query("""SELECT (SELECT count(*) FROM app.sales WHERE status='POSTED' AND invoice_document IS NOT NULL),
        (SELECT sum(amount_mmk)::bigint FROM app.account_entries WHERE payment_id IS NOT NULL),
        (SELECT sum(available_quantity)::int FROM app.inventory),(SELECT count(*) FROM app.users);""")
        == '1|40000|7|2', 'Unexpected synthetic baseline')
    rows = []
    for name in ['verify-integrity.sql','verify-cost-layers.sql']:
        rows.extend(query((ROOT/'scripts'/name).read_text()).splitlines())
    require(len(rows)==13 and all(r.endswith('|0') for r in rows), 'Integrity check failed')
    print('PASS synthetic baseline, 13 integrity checks')


def matrix():
    ctx = ssl.create_default_context(cafile=str(LAB/'shared/ca.crt'))

    def request(method='GET', path='/', auth=None, host=HOST):
        conn = http.client.HTTPSConnection(HOST, context=ctx, timeout=12)
        conn.sock = ctx.wrap_socket(socket.create_connection(('127.0.0.1',18443),12),
                                    server_hostname=HOST)
        headers = {'Host':host, 'Connection':'close'}
        if auth:
            headers['Authorization'] = 'Basic '+base64.b64encode(auth.encode()).decode()
        try:
            conn.request(method, path, headers=headers)
            r = conn.getresponse()
            r.read()
            require('no-store' in r.getheader('Cache-Control',''), 'Cache policy missing')
            if r.status == 401:
                require(r.getheader('WWW-Authenticate','').startswith('Basic '), 'Missing challenge')
            return r.status
        finally:
            conn.close()

    def counts():
        return compose('exec','-T','gateway','cat','/tmp/status-only').splitlines()

    active, row = issue('current')
    revoked, old = issue('retired')
    save(row+old)
    time.sleep(2)
    require(request(auth='retired:'+revoked)==200, 'Initial access')
    save(row)
    time.sleep(2)
    require(request(auth='current:'+active)==200, 'Warm cache')
    before = len(counts())
    require(request(host='wrong.invalid')==421, 'Wrong Host')
    USERS.unlink()
    try:
        time.sleep(2)
        require(request(auth='current:'+active)==403, 'Missing file did not fail closed')
    finally:
        save(row)
    time.sleep(2)
    families = set()
    for f in (ROOT/'backend/internal').rglob('*.go'):
        if not f.name.endswith('_test.go'):
            families.update(re.findall(r'"/api/v1/[a-z0-9-]+', f.read_text()))
    require(len(families)>=34, 'Unexpected API inventory')
    paths = ['/', '/login', '/pos', '/sales/1', '/assets/index.js','/favicon.ico',
             '/unknown','/api/v1/auth/me','/api/v1/health/live'] + sorted(p[1:] for p in families)
    cases = [('GET',p) for p in paths] + [(m,'/api/v1/auth/request-otp')
             for m in ['HEAD','POST','PUT','PATCH','DELETE','OPTIONS']]
    with ThreadPoolExecutor(5) as pool:
        for credential in [None, 'current:'+revoked, 'retired:'+revoked]:
            statuses = list(pool.map(lambda c: request(*c, auth=credential), cases))
            require(set(statuses)=={401}, 'Unexpected denial statuses '+str(set(statuses)))
            print('PASS', len(cases), 'challenges')
    with ThreadPoolExecutor(24) as pool:
        burst = list(pool.map(lambda _: request(), range(64)))
    require(set(burst)=={401,429}, 'Throttle test failed')
    time.sleep(1)
    delta = counts()[before:]
    require(len(delta)==2+3*len(cases)+len(burst) and all(s.endswith(' -') for s in delta),
            'Denied request accounting failed')
    print('PASS',len(families),'families,',burst.count(429),'throttled,',len(delta),'zero upstream')
    time.sleep(8)
    require(request(auth='current:'+active)==200, 'Recovery failed')
    return revoked


def run():
    check()
    with exclusive():
        require(USERS.read_text()==EMPTY, 'Refusing to replace tester file')
        try:
            integrity()
            revoked = matrix()
            for who in ['staff','owner']:
                password, row = issue(who)
                save(row)
                time.sleep(2)
                browser(who, password, revoked)
                time.sleep(8)
            integrity()
        finally:
            save(EMPTY)


if __name__ == '__main__':
    run()
