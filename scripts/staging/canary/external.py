"""Public, anonymous measurements only. No user-supplied host, credentials or headers."""
import json
import re
import subprocess
import time

API = 'https://api.globalping.io/v1/measurements'


def call(url, *args):
    return json.loads(subprocess.check_output(['curl','-q','-fsS','--max-time','10',url,*args]))


def measure(path, expected, countries=('SG','US')):
    data = dict(type='http',target='staging.pwintthitdistribution.shop',
                locations=[dict(country=c) for c in countries],limit=len(countries),
                measurementOptions=dict(protocol='HTTPS', request=dict(method='GET',path=path)))
    response = call(API,'-H','Content-Type: application/json','--data',json.dumps(data))
    key = response['id']
    if not re.fullmatch('[a-zA-Z0-9_-]+',key):
        raise ValueError('unexpected response')
    for _ in range(7):
        time.sleep(2)
        result = call(API+'/'+key)
        if result['status'] != 'finished':
            continue
        if len(result['results']) != len(countries):
            raise RuntimeError('missing samples')
        codes = []
        for sample in result['results']:
            a = sample['result']
            code = a.get('statusCode')
            if a['status'] != 'finished' or not a.get('tls',{}).get('authorized'):
                raise RuntimeError('probe transport or TLS verification failed')
            headers = {k.lower():str(v).lower() for k,v in a['headers'].items()}
            body = a.get('rawBody','')
            cache = headers.get('cache-control','')
            cf = headers.get('cf-cache-status','')
            print(sample['probe']['country'],path,code,'cache',cache,'edge',cf or 'absent')
            if 'age' in headers or cf not in ('','bypass','dynamic') or 'connection verified' in body.lower():
                raise RuntimeError('unexpected cache or content')
            if expected == 401:
                if (code != 401 or 'no-store' not in cache or 'private' not in cache or
                    'basic' not in headers.get('www-authenticate','') or not headers.get('x-test-request')):
                    raise RuntimeError('missing protected noncacheable challenge')
            else:
                # Classify only Cloudflare-generated error bodies after origin shutdown.
                if (code not in ((502,530) if expected == 'draining' else (530,)) or
                    'x-test-request' in headers or 'www-authenticate' in headers or
                    'cf-ray' not in headers or body.strip() != 'error code: '+('1033' if code==530 else '502')):
                    raise RuntimeError('unexpected shutdown response')
                safe_dynamic_error = (
                    code == 530 and cf == 'dynamic' and 'age' not in headers and
                    body.strip() == 'error code: 1033'
                )
                if ('no-store' not in cache or 'private' not in cache) and not safe_dynamic_error:
                    raise RuntimeError('unexpected edge error cache policy')
            codes.append(code)
        return codes
    raise RuntimeError('measurement incomplete')


def disconnected():
    start = time.monotonic()
    while time.monotonic()-start < 200:
        codes = measure('/', 'draining')
        if all(code==530 for code in codes):
            print('PASS disconnected 1033 after', round(time.monotonic()-start), 'seconds')
            return
        time.sleep(18)
    raise RuntimeError('shutdown did not settle')
