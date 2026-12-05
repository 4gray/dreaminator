#!/usr/bin/env python3
"""Exercise the release guard against real lightweight and annotated Git tags."""
from pathlib import Path
import subprocess
import tempfile
import unittest

SCRIPT = Path(__file__).with_name('check_release_tag.sh').resolve()


class ReleaseTagTest(unittest.TestCase):
    def setUp(self):
        self.tmp = tempfile.TemporaryDirectory()
        self.addCleanup(self.tmp.cleanup)
        self.root = Path(self.tmp.name)
        self.git('init', '-q')
        self.git('config', 'user.name', 'Release guard test')
        self.git('config', 'user.email', 'test@example.invalid')
        self.git('config', 'commit.gpgsign', 'false')
        self.git('config', 'tag.gpgsign', 'false')
        (self.root / 'Makefile').write_text('VERSION ?= 0.12.2\n')
        notes = self.root / 'docs/releases/v0.12.2.md'
        notes.parent.mkdir(parents=True)
        notes.write_text('Release notes\n')
        self.git('add', '.')
        self.git('commit', '-qm', 'Release source')
        self.sha = self.git('rev-parse', 'HEAD')

    def git(self, *args):
        return subprocess.check_output(['git', *args], cwd=self.root, text=True).strip()

    def check(self):
        return subprocess.run(['sh', str(SCRIPT), 'v0.12.2', self.sha], cwd=self.root,
                              text=True, capture_output=True)

    def test_missing_tag_cannot_publish_from_a_branch(self):
        result = self.check()
        self.assertNotEqual(result.returncode, 0)
        self.assertIn('must already exist', result.stderr)

    def test_lightweight_tag_at_build_commit(self):
        self.git('tag', 'v0.12.2')
        self.assertEqual(self.check().returncode, 0)

    def test_annotated_tag_at_build_commit(self):
        self.git('tag', '-a', 'v0.12.2', '-m', 'Release')
        self.assertEqual(self.check().returncode, 0)

    def test_existing_tag_at_another_commit_cannot_publish(self):
        self.git('tag', 'v0.12.2')
        self.git('commit', '--allow-empty', '-qm', 'Later changes on main')
        self.sha = self.git('rev-parse', 'HEAD')
        result = self.check()
        self.assertNotEqual(result.returncode, 0)
        self.assertIn('but the build is from', result.stderr)


if __name__ == '__main__':
    unittest.main()
