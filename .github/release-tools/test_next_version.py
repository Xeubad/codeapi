from pathlib import Path
import subprocess
import sys
import unittest

SCRIPT = Path(__file__).with_name('next_version.py')


def run_cli(*args):
    return subprocess.run([sys.executable, '-B', str(SCRIPT), *args],
                          capture_output=True, text=True)


class NextVersionTests(unittest.TestCase):
    def test_candidates(self):
        cases = [
            ('0.2.28', 'none patch minor major', 'major 1.0.0 需确认'),
            ('v2.9.18', 'major none patch', 'major 3.0.0 需确认'),
            ('v0.2.28-custom.7', 'none', 'none 0.2.28 不发版'),
            ('0.2.28-custom.12', 'patch', 'patch 0.2.29'),
            ('1.2.9', 'patch none patch', 'patch 1.2.10'),
            ('1.9.8', 'minor patch none', 'minor 1.10.0'),
        ]
        for base, levels, expected in cases:
            with self.subTest(base=base, levels=levels):
                result = run_cli('--base', base, *levels.split())
                self.assertEqual(result.returncode, 0, result.stderr)
                self.assertEqual(result.stdout.strip(), expected)

    def assert_rejected(self, *args):
        result = run_cli(*args)
        self.assertEqual(result.returncode, 2)
        self.assertIn('error:', result.stderr)
        self.assertEqual(result.stdout, '')

    def test_invalid_base(self):
        for base in ('', '1.2', '1.2.3.4', '01.2.3', 'v1.-2.3', '１.2.3',
                     '1.2.3-rc.1', '1.2.3-custom.', '1.2.3-custom.1x', '1.2.3\n'):
            with self.subTest(base=base):
                self.assert_rejected('--base', base, 'patch')

    def test_invalid_arguments(self):
        self.assert_rejected('patch')
        self.assert_rejected('--base', '1.2.3')
        self.assert_rejected('--base', '1.2.3', 'major', 'fix')
        self.assert_rejected('--base', '1.2.3', '--base', '2.0.0', 'patch')
        self.assert_rejected('--ba', '1.2.3', 'patch')


if __name__ == '__main__':
    unittest.main()
