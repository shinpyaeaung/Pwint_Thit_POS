"""One Linux host sample. Emit only allowlisted numeric measures and fixed alerts."""
import http.client
import json
import os
from pathlib import Path
import shutil
import subprocess
import sys
import time


def probe(port, live):
    conn = http.client.HTTPConnection('127.0.0.1', port, timeout=4)
    try:
        conn.request('GET', '/api/v1/health' + ('/live' if live else ''))
        res = conn.getresponse()
        data = json.loads(res.read(4096))
        return (res.status == 200 and isinstance(data, dict) and data.get('status') == 'ok'
                and (live or data.get('database') == 'connected'))
    except (OSError, ValueError, http.client.HTTPException):
        return False
    finally:
        conn.close()


def events(lines):
    counts = dict(requests=0, errors=0, auth_failures=0, otp_unavailable=0, panics=0)
    for line in lines:
        try:
            item = json.loads(line)
        except ValueError:
            continue
        if not isinstance(item, dict):
            continue
        if item.get('msg') == 'request panic':
            counts['panics'] += 1
        if item.get('msg') != 'http request' or type(item.get('status')) is not int:
            continue
        route, status = item.get('route'), item['status']
        if route in ('/api/v1/health', '/api/v1/health/live'):
            continue
        counts['requests'] += 1
        counts['errors'] += status >= 500
        if route in ('/api/v1/auth/request-otp', '/api/v1/auth/resend-otp', '/api/v1/auth/verify-otp'):
            counts['auth_failures'] += 400 <= status < 500
            counts['otp_unavailable'] += status >= 500
    return counts


def host(path):
    def ticks():
        fields = list(map(int, Path('/proc/stat').read_text().splitlines()[0].split()[1:9]))
        return sum(fields), fields[3]+fields[4]
    start, idle = ticks()
    time.sleep(1)
    end, rest = ticks()
    memory = dict(line.split(':', 1) for line in Path('/proc/meminfo').read_text().splitlines())
    total, free = (int(memory[key].split()[0]) for key in ('MemTotal', 'MemAvailable'))
    disk = shutil.disk_usage(path)
    return dict(cpu=round(100*(1-(rest-idle)/max(1,end-start))), ram=round(100*(1-free/total)),
                disk=round(100*(1-disk.free/disk.total)))


def sample(port, container, state, disk):
    metrics = dict(live=probe(port, True), ready=probe(port, False))
    alerts = []
    if not metrics['live']:
        alerts.append('api_down')
    if not metrics['ready']:
        alerts.append('not_ready')
    try:
        metrics.update(host(disk))
        for key, limit in [('cpu',90), ('ram',90), ('disk',80)]:
            if metrics[key] >= limit:
                alerts.append(key+'_high')
    except (OSError, ValueError, KeyError, IndexError):
        alerts.append('resource_probe_failed')
    try:
        data = subprocess.check_output(['docker','logs','--since','5m','--tail','50000',container],
                                       stderr=subprocess.STDOUT,timeout=12)
        lines = data.splitlines()
        if len(lines) >= 50000:
            alerts.append('log_window_truncated')
        metrics.update(events(lines))
        if metrics['panics'] or metrics['errors'] >= 3:
            alerts.append('api_errors')
        if metrics['otp_unavailable']:
            alerts.append('otp_unavailable')
        if metrics['auth_failures'] >= 10:
            alerts.append('otp_failures')
        if not any(b'"msg":"http request"' in line for line in lines):
            alerts.append('request_logs_missing')
    except (OSError, subprocess.SubprocessError):
        alerts.append('log_probe_failed')
    if (state/'failed').exists():
        alerts.append('backup_failed')
    for marker, limit in [('local',1200), ('offsite',1500)]:
        try:
            age = int(time.time())-int((state/marker).read_text().strip())
            metrics[marker+'_age_s'] = age
            if not 0 <= age < limit:
                alerts.append(marker+'_stale')
        except (ValueError, OSError):
            alerts.append(marker+'_unverified')
    return dict(timestamp=int(time.time()), metrics=metrics, alerts=alerts)


if __name__ == '__main__':
    try:
        result = sample(int(os.environ['WEB_PORT']), os.environ['API_CONTAINER'],
                        Path(os.environ['BACKUP_STATE']), os.environ['DATA_DISK'])
    except Exception:
        result = dict(timestamp=int(time.time()), alerts=['monitor_failed'])
    print(json.dumps(result, separators=(',',':')))
    sys.exit(int(bool(result['alerts'])))
