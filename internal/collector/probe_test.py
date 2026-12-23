"""Run with python -I -B -S internal/collector/probe_test.py. No driver required."""
import io
import json
import sys
import types
import unittest
import runpy
from contextlib import redirect_stdout
from pathlib import Path
from unittest.mock import patch

sys.modules.setdefault('pwd', types.SimpleNamespace())
probe = runpy.run_path(str(Path(__file__).with_name('probe.py')))['main'].__globals__


class TestProbe(unittest.TestCase):
    def setUp(self):
        self.fake = patch.dict(probe, power_sensor=lambda: (lambda: {}, types.SimpleNamespace(set=lambda: None)))
        self.fake.start()
        self.addCleanup(self.fake.stop)

    def test_dcmi(self):
        parse = probe['parse_dcmi']
        sample = "Instantaneous power reading:  931 Watts\nMaximum during sampling period: 1100 Watts\nPower reading state is: active\n"
        self.assertEqual(parse(sample), 931)
        self.assertEqual(parse(sample.replace("active", "activated")), 931)
        self.assertIsNone(parse(sample.replace("active", "deactivated")))
        for a, b in [('active', 'not active'), ('931', '0'), ('931', '65535'),
                     ('Watts', 'mW'), ('Instantaneous', 'Average')]:
            self.assertIsNone(parse(sample.replace(a, b)))

    def test_dcmi_command(self):
        os = probe['os']
        sample = b'Instantaneous power reading: 512 Watts\nPower reading state is: activated\n'
        with patch.object(os.path, 'exists', return_value=True), patch.object(os, 'access', return_value=False), \
                patch.object(probe['subprocess'], 'check_output') as cmd:
            self.assertEqual(probe['dcmi'](), (None, 'permission'))
            cmd.assert_not_called()
        with patch.object(os.path, 'exists', return_value=True), patch.object(os, 'access', return_value=True), \
                patch.object(probe['subprocess'], 'check_output', return_value=sample) as cmd:
            self.assertEqual(probe['dcmi'](), (512, ''))
            self.assertEqual(cmd.call_args[0][0], ['/usr/bin/ipmitool', '-I', 'open', 'dcmi', 'power', 'reading'])
            self.assertEqual(cmd.call_args[1]['timeout'], 3)

    def test_meter(self):
        meter = probe['linux_meter']
        with patch.object(probe['glob'], 'glob', return_value=['node']), patch.dict(
                probe, read=lambda p: 'power_meter' if p.endswith('name') else '432500000'):
            self.assertEqual(meter('no_tool'), dict(source='acpi', watts=432.5, reason='no_tool'))
        with patch.object(probe['glob'], 'glob', return_value=['a','b']), patch.dict(probe, read=lambda _: 'power_meter'):
            self.assertEqual(meter('no_device'), dict(reason='ambiguous'))
        with patch.object(probe['glob'], 'glob', return_value=['node']), patch.dict(probe, read=lambda _: 'cpu'):
            self.assertEqual(meter('permission'), dict(reason='permission'))

    def test_gpu_power(self):
        self.assertIsNone(probe['gpu_watts']('N/A'))
        self.assertIsNone(probe['gpu_watts']('NaN'))
        self.assertIsNone(probe['nvml_watts'](object(), None))
        with patch.object(probe['subprocess'], 'check_output', side_effect=[
                b'', b'0, A, A100, 10, 1000, 40000, 72.42\n1, B, A100, 10, 2000, 40000, N/A\n']):
            rows = list(probe['smi']())
            self.assertEqual(rows[0][-2], 72.4)
            self.assertIsNone(rows[1][-2])

    def test_measurement(self):
        # Simulate the whole time window without a GPU or a real clock.
        def usage(cpu):
            return types.SimpleNamespace(ru_utime=cpu, ru_stime=0, ru_maxrss=12345)
        resource = types.SimpleNamespace(RUSAGE_SELF=0, RUSAGE_CHILDREN=1)
        series = iter(map(usage, [1, 0, 1, 1.002, .001, 1, 1.2, .1]))
        resource.getrusage = lambda _: next(series)
        times = iter([0, 3, 300])
        with patch.dict(sys.modules, resource=resource), patch.dict(
                probe, time=types.SimpleNamespace(monotonic=lambda: next(times))):
            report = probe['measure']()
            first = report(2.995)
            last = report(299.995)
        self.assertFalse(first['done'])
        self.assertTrue(last['done'])
        self.assertEqual(last['peakKiB'], 12345)
        self.assertEqual(last['meanMs'], 5)
        self.assertEqual(last['cpuPct'], .1)

    def test_freeze(self):
        heartbeat = iter([b'?', b'?', b''])
        report_calls = []

        def report(t):
            report_calls.append(t)
            return {'done': True, 'seconds': 301}

        output = io.StringIO()
        with patch.dict(probe, measure=lambda: report, nvml=lambda: lambda: [],
                        cpu=lambda: (100, 20), ram=lambda: 22, read=lambda _: '300 12',
                        select=types.SimpleNamespace(select=lambda *a: ([1], [], [])),
                        os=types.SimpleNamespace(read=lambda *_: next(heartbeat))):
            with redirect_stdout(output):
                probe['main']()
        first, second = map(json.loads, output.getvalue().splitlines())
        self.assertTrue(first['probe']['done'])
        self.assertNotIn('probe', second)
        self.assertEqual(len(report_calls), 1)

    def test_smi(self):
        with patch.object(probe['subprocess'], 'check_output', side_effect=[
                b'GPU-A, 42\nGPU-A, 101\n',
                b'0, GPU-A, NVIDIA A100, 80, 24000, 81920\n1, GPU-B, NVIDIA A100, 0, 0, 81920\n']):
            rows = list(probe['smi']())
            self.assertEqual(rows[0][-1], [42, 101])
            self.assertEqual(rows[1][-1], [])
        with patch.object(probe['subprocess'], 'check_output', side_effect=[
                b'GPU-A, 42\n', b'0, GPU-B, NVIDIA A100, 10, 51, 81920\n']):
            with self.assertRaises(ValueError):
                list(probe['smi']())

    def test_heartbeat(self):
        def nvml():
            def sample():
                raise RuntimeError('unsupported')
            return sample

        ticks = iter([(100, 10), (200, 35)])
        output = io.StringIO()
        with patch.dict(probe, nvml=nvml, smi=lambda: [(0, 'GPU', 14, 400, 1024, 120, [])],
                        cpu=lambda: next(ticks), ram=lambda: 22, read=lambda _: '300 12',
                        select=types.SimpleNamespace(select=lambda *a: ([1], [], [])),
                        os=types.SimpleNamespace(read=lambda *_: next(heartbeat))):
            heartbeat = iter([b'?', b''])
            with redirect_stdout(output):
                probe['main']()
        frame = json.loads(output.getvalue())
        self.assertEqual(frame['cpu'], 75)
        self.assertEqual(frame['source'], 'smi')
        self.assertEqual(frame['gpus'][0]['usedMiB'], 400)


if __name__ == '__main__':
    unittest.main()
