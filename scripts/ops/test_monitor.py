import json
from pathlib import Path
import tempfile
import time
import unittest
from unittest.mock import patch
import monitor


class Monitoring(unittest.TestCase):
    def test_linux_sample(self):
        sample = ['cpu 100 0 0 200 0 0 0 0', 'cpu 170 0 0 230 0 0 0 0',
                  'MemTotal:  10000 kB\nMemAvailable:  1200 kB']
        with patch.object(Path, 'read_text', side_effect=sample), patch.object(time, 'sleep'):
            metrics = monitor.host('/')
        self.assertEqual((metrics['cpu'], metrics['ram']), (70, 88))

    def test_pressure_failure_and_redaction(self):
        with tempfile.TemporaryDirectory() as directory:
            state = Path(directory)
            (state/'local').write_text(str(int(time.time())-1300))
            (state/'failed').touch()
            def line(status):
                return json.dumps(dict(msg='http request', route='/api/v1/auth/verify-otp',
                                       status=status, private='must-not-escape'), separators=(',',':'))
            rows = [line(401)]*10 + [line(503)]*3 + ['malformed']
            with patch.object(monitor,'probe',return_value=False), \
                 patch.object(monitor,'host',return_value=dict(cpu=91,ram=92,disk=81)), \
                 patch.object(monitor.subprocess,'check_output',return_value='\n'.join(rows).encode()):
                result = monitor.sample(0,'lab',state,'/')
            self.assertEqual(set(result['alerts']), {'api_down','not_ready','api_errors','otp_failures',
                'otp_unavailable','backup_failed','local_stale','offsite_unverified','cpu_high','ram_high','disk_high'})
            self.assertNotIn('must-not-escape',json.dumps(result))

    def test_probe_errors(self):
        with tempfile.TemporaryDirectory() as directory, patch.object(monitor,'probe',return_value=True), \
             patch.object(monitor,'host',side_effect=OSError), \
             patch.object(monitor.subprocess,'check_output',side_effect=OSError):
            result = monitor.sample(0,'lab',Path(directory),'/')
            self.assertEqual(set(result['alerts']), {'resource_probe_failed','log_probe_failed',
                                                    'local_unverified','offsite_unverified'})


if __name__ == '__main__':
    unittest.main()
