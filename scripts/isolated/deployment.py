"""Run only with the dedicated pwint-lab-{backend,frontend}:phase7 image tags."""
import hashlib
import json
import os
import secrets
import shutil
import subprocess as sp
import sys
import time

from stack import ROOT, Stack, order, port
sys.path.insert(0, str(ROOT/'scripts/ops'))
from monitor import sample

COMPOSE = ['docker-compose'] if shutil.which('docker-compose') else ['docker', 'compose']


def run(stage):
    project = 'pwint-lab-' + secrets.token_hex(8)
    release = project
    client = Stack()
    client.api_port = port()
    env = {k: os.environ[k] for k in ('PATH','HOME','DOCKER_HOST','DOCKER_CONTEXT') if k in os.environ}
    env.update(POS_ENV=stage, WEB_PORT=str(client.api_port), PUBLIC_HOST=stage+'.example.invalid',
               RELEASE=release, RESEND_FROM_EMAIL='pos@example.invalid')
    for key in ['POSTGRES_PASSWORD','MIGRATION_PASSWORD','RUNTIME_PASSWORD','OTP_HMAC_SECRET','RESEND_API_KEY']:
        env[key] = secrets.token_hex(32)
    cmd = COMPOSE+['--env-file','/dev/null','-p',project,'-f',str(ROOT/'compose.production.yaml')]

    def compose(*args, data=None, deny=False):
        result = sp.run(cmd+list(args), input=data, capture_output=True, text=True, env=env, timeout=180)
        if deny:
            if not result.returncode or 'permission denied' not in result.stderr:
                raise RuntimeError('expected privilege denial')
        elif result.returncode:
            # Never emit resolved Compose configuration or environment values.
            raise RuntimeError(args[0]+' failed: '+redact(result.stderr[-500:]))
        return result.stdout.strip()

    def redact(text):
        for key, val in env.items():
            if 'PASSWORD' in key or key in ('OTP_HMAC_SECRET','RESEND_API_KEY'):
                text = text.replace(val, '[redacted]')
        return text

    def sql(text, user='pwint_migrate', deny=False):
        return compose('exec','-T','-u','postgres','postgres','psql','-XAtq','-v','ON_ERROR_STOP=1',
                       '-U',user,'-d','pwint_'+stage, data=text, deny=deny)

    tags = []
    try:
        for name in ['backend','frontend']:
            tag = 'pwint-'+name+':'+release
            sp.run(['docker','tag','pwint-'+name+':'+os.environ['LAB_RELEASE'] if 'LAB_RELEASE' in os.environ else 'pwint-lab-'+name+':phase7',tag],check=True)
            tags.append(tag)
        compose('config','-q')
        compose('up','-d','--no-build','--pull','never','--wait','--wait-timeout','100')
        for name in ['backend','frontend','postgres']:
            cid = compose('ps','-q',name)
            ports = json.loads(sp.check_output(['docker','inspect','-f','{{json .NetworkSettings.Ports}}',cid]))
            bindings = [b for values in ports.values() if values for b in values]
            if name == 'frontend':
                if bindings != [{'HostIp':'127.0.0.1','HostPort':env['WEB_PORT']}]:
                    raise RuntimeError('unexpected frontend exposure')
            elif bindings:
                raise RuntimeError('unexpected published port')
            if name != 'postgres' and compose('exec','-T',name,'id','-u') == '0':
                raise RuntimeError('root application process')
        compose('exec','-T','frontend','nginx','-t')
        if sql('SELECT current_user,count(*) FROM public.schema_migrations') != 'pwint_owner|55':
            raise RuntimeError('migration ownership or count')
        for statement in ['CREATE TABLE app.denied(n int)', 'CREATE ROLE denied', 'CREATE DATABASE denied',
                          'UPDATE public.schema_migrations SET checksum=checksum WHERE false',
                          'DELETE FROM app.audit_logs WHERE false']:
            sql(statement, 'pwint_api', True)
        print(stage, 'PASS network, users, nginx, migrations and five privilege denials', flush=True)
        token = secrets.token_urlsafe(32)
        digest = hashlib.sha256(token.encode()).hexdigest()
        sql((ROOT/'database/tests/fixture.sql').read_text()+f"""
        INSERT INTO app.product_units(product_id,unit_code,units_per_pack,retail_price_mmk,wholesale_price_mmk)
        VALUES ('00000000-0000-0000-0000-000000000020','BOTTLE',1,40000,35000);
        UPDATE app.batches SET finalized_at=now();
        INSERT INTO app.user_sessions(user_id,token_hash,expires_at)
        SELECT id,decode('{digest}','hex'),now()+interval '1 hour' FROM app.users WHERE username='owner';""")
        client.tokens.append(token)
        client.origin = 'https://'+env['PUBLIC_HOST']
        client.expect('/health')
        client.expect('/auth/login', {}, 404)
        client.expect('/auth/me')
        body = order()
        body['quote_hash'] = client.expect('/pos/quote', body)['quote_hash']
        invoice = client.expect('/pos/checkout', body, 201)
        from stack import wait_until
        api_id = compose('ps','-q','backend')
        def check_monitor(expected):
            for marker in ('local','offsite'):
                (client.path/marker).write_text(str(int(time.time())))
            result = sample(client.api_port, api_id, client.path, '/')
            alerts = set(result['alerts']) - {'resource_probe_failed','cpu_high','ram_high','disk_high'}
            if alerts != expected:
                raise RuntimeError('unexpected application alerts '+str(alerts))
        check_monitor(set())
        compose('stop','postgres')
        check_monitor({'not_ready'})
        compose('start','postgres')
        wait_until(lambda:client.request('/health')[0]==200, 'readiness')
        check_monitor(set())
        print(stage,'PASS healthy, database outage and recovery monitor')
        if client.expect('/pos/checkout',body,201)['id'] != invoice['id']:
            raise RuntimeError('checkout mismatch')
        for name in ('verify-integrity.sql','verify-cost-layers.sql'):
            check = (ROOT/'scripts'/name).read_text()
            rows = sql(check,'pwint_api').splitlines()
            if len(rows) != check.count('AS violations') or any(not r.endswith('|0') for r in rows):
                raise RuntimeError(name)
        print(stage, 'PASS health, password disabled, session, checkout, restart, replay and integrity')
        if stage == 'production':
            key = str(client.path/'test.agekey')
            sp.run(['age-keygen','-o',key],check=True,stderr=sp.DEVNULL)
            archive = ['bash',str(ROOT/'scripts/ops/archive.sh')]
            settings = dict(env, DB_CONTAINER=compose('ps','-q','postgres'), DB_NAME='pwint_production',
                            DB_OWNER='pwint_migrate', BACKUP_DIR=str(client.path),
                            AGE_RECIPIENT=sp.check_output(['age-keygen','-y',key],text=True).strip())
            settings.update(BACKUP_STATE=str(client.path))
            scheduled = ['bash',str(ROOT/'scripts/ops/scheduled-backup.sh')]
            if sp.run(scheduled,env=dict(settings,AGE_RECIPIENT='invalid'),capture_output=True).returncode == 0:
                raise RuntimeError('invalid recipient accepted')
            check_monitor({'backup_failed'})
            folder = sp.check_output(scheduled,env=settings,text=True).strip()
            check_monitor(set())
            settings.update(RECOVERY_DB='restore_lab',AGE_IDENTITY=key)
            sp.run(archive+['restore',folder],env=settings,check=True,stdout=sp.DEVNULL)
            recovery = ['exec','-T','-u','postgres','postgres','psql','-XAtq','-v','ON_ERROR_STOP=1',
                        '-d','restore_lab','-U']
            compose(*recovery,'pwint_migrate',data=(ROOT/'docker/grants.sql').read_text())
            result = compose(*recovery,'pwint_api',data="""SELECT count(*),
                (SELECT count(*) FROM app.user_sessions) FROM app.sales WHERE status='POSTED'""")
            if result != '1|0':
                raise RuntimeError('role-separated recovery failed')
            print('PASS encrypted round trip with deployment roles')
    except Exception:
        for line in compose('logs','--tail','6','migrate','grants','backend','frontend').splitlines():
            if any(word in line.lower() for word in ('error','fail','fatal','emerg')):
                print(redact(line[:250]))
        raise
    finally:
        compose('down','-v')
        for tag in tags:
            sp.run(['docker','image','rm',tag],check=True,stdout=sp.DEVNULL)
        client.temp.cleanup()


if __name__ == '__main__':
    for stage in ['staging','production']:
        run(stage)
