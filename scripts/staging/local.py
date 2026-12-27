"""Manage only the isolated staging Mac lab. No default project or env fallback."""
import json
import os
from pathlib import Path
import subprocess as sp
import sys
from urllib.parse import urlsplit

ROOT = Path(__file__).resolve().parents[2]
LAB = Path.home()/'.local/share/pwint-staging'
PROJECT = 'pwint-thit-tunnel-staging'
CONTEXT = 'colima-pwint-staging'
HOST = 'staging.pwintthitdistribution.shop'
ENV = dict(HOME=str(Path.home()), PATH=os.environ['PATH'], DOCKER_CONTEXT=CONTEXT,
           COMPOSE_DISABLE_ENV_FILE='1')
CMD = ['docker-compose', '--project-directory', str(LAB/'shared'), '--env-file',
       str(LAB/'local.env'), '-p', PROJECT, '-f', str(ROOT/'compose.production.yaml'),
       '-f', str(ROOT/'scripts/staging/local.yaml')]


def require(ok, message):
    if not ok:
        raise SystemExit(message)


def compose(*args, data=None):
    return sp.check_output(CMD+list(args), env=ENV, text=True, input=data).strip()


def check():
    require(sp.check_output(['docker','info','--format','{{.Name}}'],env=ENV,text=True).strip()==CONTEXT,
            'Wrong Docker engine')
    require((LAB/'local.env').stat().st_mode & 0o077 == 0, 'Unsafe settings permissions')
    cfg = json.loads(compose('config','--format','json'))
    services = cfg['services']
    require(cfg['name']==PROJECT and set(services)=={'postgres','migrate','grants','backend','frontend','mailbox','gateway'},'Unexpected project')
    for group in ['networks','volumes']:
        for key,item in cfg[group].items():
            require(not item.get('external') and item['name']==PROJECT+'_'+key,'Shared resource')
    require(set(cfg['volumes'])=={'data'}, 'Unexpected volume')
    for key in ['data','app','mail','entrance']:
        require(cfg['networks'][key]['internal'], 'Expected internal network')
    for name,service in services.items():
        require(not service.get('container_name') and not service.get('network_mode'), 'Unexpected override')
        ports = service.get('ports',[])
        if name=='gateway':
            require(len(ports)==1 and ports[0]['host_ip']=='127.0.0.1' and
                    str(ports[0]['published'])=='18088' and ports[0]['target']==8443,'Wrong binding')
        else:
            require(not ports,'Unexpected publication')
        for mount in service.get('volumes',[]):
            if mount['type']=='volume':
                require(name=='postgres' and mount['source']=='data','Unexpected data mount')
            else:
                require(mount['type']=='bind' and mount.get('read_only') and
                        (LAB/'shared') in Path(mount['source']).resolve(strict=True).parents, 'Unsafe bind')
        if name in ('backend','frontend','migrate'):
            expected = 'frontend' if name=='frontend' else 'backend'
            require(service['image']=='pwint-'+expected+':staging-e4efe2b','Wrong application tag')
        if name in ('migrate','backend'):
            url = urlsplit(service['environment']['DATABASE_URL'])
            require((url.hostname,url.port,url.path)==('postgres',5432,'/pwint_staging'),'Wrong DB')
    gate=services['gateway']
    require(set(gate['networks'])=={'entrance','web'} and
            set(services['frontend']['networks'])=={'app','entrance'} and
            gate['image']==services['frontend']['image'] and gate['read_only'] and
            gate['volumes'][0]['target']=='/gate', 'Unexpected gateway')
    require((LAB/'shared/gateway/nginx.conf').read_bytes()==
            (ROOT/'scripts/staging/gateway.conf').read_bytes(), 'Unexpected gateway configuration')
    env=services['backend']['environment']
    require(env['APP_ENV']=='staging' and env['ALLOWED_ORIGINS']=='https://'+HOST and
            env['RESEND_BASE_URL']=='https://api.resend.com' and
            set(services['backend']['networks'])=={'data','app','web'},'Unexpected backend')
    require(services['postgres']['environment']['POSTGRES_DB']=='pwint_staging','Wrong database')


if __name__=='__main__':
    actions={'start':['up','-d','--no-build','--pull','never','--wait','--wait-timeout','120'],
             'status':['ps','-a'], 'stop':['stop'], 'check':[]}
    require(len(sys.argv)==2 and sys.argv[1] in actions,'Expected check, start, status or stop')
    if sys.argv[1]=='stop':
        require(sp.check_output(['docker','info','--format','{{.Name}}'],env=ENV,text=True).strip()==CONTEXT,
                'Wrong Docker engine')
        print(compose('stop'))
        sys.exit(0)
    check()
    print('PASS staging engine, project, mounts, network, binding, DB, images and Resend path',flush=True)
    if actions[sys.argv[1]]:
        print(compose(*actions[sys.argv[1]]))
