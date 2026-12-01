import hashlib
import io
import json
from pathlib import Path
import shutil
import subprocess
import tarfile
import tempfile
import unittest
from unittest.mock import patch
import zipfile

import audit_release


TAG = 'v1.2.0'
COMMIT = 'a' * 40
NOTICES = b'Third-party notices\n'


def fake_build_info(path):
    target = path.name.split('-', 1)[0]
    system, architecture = target.split('_')
    return 'go1.26.0', {'GOOS': system, 'GOARCH': architecture, 'CGO_ENABLED': '0', '-trimpath': 'true'}


def binary_for(target, tag=TAG):
    return b'\x7fELF fake ' + target.encode() + b' main.version=' + tag.encode() + b' end'


def tar_bytes(entries):
    buffer = io.BytesIO()
    with tarfile.open(fileobj=buffer, mode='w:gz') as bundle:
        for name, data, mode in entries:
            info = tarfile.TarInfo(name)
            info.size = len(data)
            info.mode = mode
            bundle.addfile(info, io.BytesIO(data))
    return buffer.getvalue()


def zip_bytes(entries):
    buffer = io.BytesIO()
    with zipfile.ZipFile(buffer, 'w') as bundle:
        for name, data, _ in entries:
            bundle.writestr(name, data)
    return buffer.getvalue()


def write_release(directory, tag=TAG, binaries=None, members=None):
    """Write a valid release (six archives and SHA256SUMS); return GitHub asset records."""
    binaries = binaries or {}
    members = members or {}
    for target in audit_release.TARGET_NAMES:
        executable = audit_release.executable(target)
        entries = members.get(target, [(executable, binaries.get(target, binary_for(target, tag)), 0o755),
                                       (audit_release.NOTICES, NOTICES, 0o644)])
        data = zip_bytes(entries) if target.startswith('windows_') else tar_bytes(entries)
        (directory / audit_release.archive_name(tag, target)).write_bytes(data)
    write_sums(directory)
    return github_assets(directory)


def write_sums(directory):
    lines = ''.join(f'{hashlib.sha256(path.read_bytes()).hexdigest()}  {path.name}\n'
                    for path in sorted(directory.iterdir()) if path.name != 'SHA256SUMS')
    (directory / 'SHA256SUMS').write_bytes(lines.encode('ascii'))


def github_assets(directory):
    return [{'name': path.name, 'id': index, 'size': path.stat().st_size,
             'digest': 'sha256:' + hashlib.sha256(path.read_bytes()).hexdigest()}
            for index, path in enumerate(sorted(directory.iterdir()))]


class AssetTests(unittest.TestCase):
    def setUp(self):
        self.directory = Path(tempfile.mkdtemp())
        self.addCleanup(shutil.rmtree, self.directory)

    def check(self, release_assets):
        return audit_release.check_assets(TAG, self.directory, release_assets, NOTICES, fake_build_info)

    def test_valid_release_passes(self):
        assets, binaries, checks, failures = self.check(write_release(self.directory))
        self.assertEqual(failures, [])
        self.assertEqual(len(assets), 7)
        self.assertEqual([item['target'] for item in binaries], list(audit_release.TARGET_NAMES))
        self.assertTrue(all(item['embedded_version_tag'] == TAG for item in binaries))

    def test_tampered_archive_hash_fails(self):
        release = write_release(self.directory)
        archive = self.directory / audit_release.archive_name(TAG, 'linux_amd64')
        archive.write_bytes(archive.read_bytes() + b'tampered')
        failures = self.check(release)[3]
        self.assertTrue(any('SHA256SUMS hash mismatch' in failure for failure in failures))
        self.assertTrue(any('GitHub digest mismatch' in failure for failure in failures))

    def test_extra_asset_fails(self):
        release = write_release(self.directory)
        (self.directory / 'extra.txt').write_bytes(b'extra')
        release += github_assets(self.directory)[-1:]
        failures = self.check(release)[3]
        self.assertTrue(any('downloaded assets differ' in failure for failure in failures))

    def test_extra_release_asset_fails(self):
        release = write_release(self.directory) + [{'name': 'extra.txt', 'id': 9, 'size': 1, 'digest': 'sha256:00'}]
        failures = self.check(release)[3]
        self.assertTrue(any('release assets differ' in failure for failure in failures))

    def test_wrong_embedded_version_fails(self):
        release = write_release(self.directory, binaries={'darwin_arm64': binary_for('darwin_arm64', 'v1.1.9')})
        failures = self.check(release)[3]
        self.assertTrue(any('does not embed v1.2.0' in failure for failure in failures))

    def test_missing_member_fails(self):
        target = 'linux_arm64'
        release = write_release(self.directory, members={
            target: [(audit_release.executable(target), binary_for(target), 0o755)]})
        failures = self.check(release)[3]
        self.assertTrue(any('missing THIRD_PARTY_NOTICES.txt' in failure for failure in failures))

    def test_wrong_mode_and_changed_notices_fail(self):
        target = 'linux_amd64'
        release = write_release(self.directory, members={
            target: [(audit_release.executable(target), binary_for(target), 0o644),
                     (audit_release.NOTICES, b'changed\n', 0o644)]})
        failures = self.check(release)[3]
        self.assertTrue(any('has mode 644, not 755' in failure for failure in failures))
        self.assertTrue(any('differs from the tagged source' in failure for failure in failures))

    def test_wrong_build_settings_fail(self):
        release = write_release(self.directory)

        def stamped(path):
            toolchain, settings = fake_build_info(path)
            return toolchain, dict(settings, CGO_ENABLED='1', **{'vcs.revision': COMMIT})

        failures = audit_release.check_assets(TAG, self.directory, release, NOTICES, stamped)[3]
        self.assertTrue(any('CGO_ENABLED=1' in failure for failure in failures))
        self.assertTrue(any('VCS stamping' in failure for failure in failures))

    def test_crlf_sums_fail(self):
        release = write_release(self.directory)
        sums = self.directory / 'SHA256SUMS'
        sums.write_bytes(sums.read_bytes().replace(b'\n', b'\r\n'))
        release = github_assets(self.directory)
        self.assertTrue(any('LF line endings' in failure for failure in self.check(release)[3]))


class ReleaseTests(unittest.TestCase):
    def release(self, **changes):
        value = {'tag_name': TAG, 'draft': False, 'prerelease': False,
                 'body': f'Notes.\n\nBuilt from `{COMMIT}` (tag `{TAG}`).'}
        value.update(changes)
        return value

    def failures(self, release, latest=TAG, annotation='SSH KeyFlow', run=None, tag=TAG):
        run = run if run is not None else {'head_sha': COMMIT}
        return audit_release.check_release(tag, release, latest, COMMIT, annotation, run)

    def test_published_stable_release_passes(self):
        self.assertEqual(self.failures(self.release()), [])

    def test_maintenance_release_behind_latest_passes(self):
        self.assertEqual(self.failures(self.release(), latest='v1.3.0'), [])

    def test_release_problems_fail(self):
        cases = {
            'draft': (self.release(draft=True), {}),
            'prerelease flag': (self.release(prerelease=True), {}),
            'older than': (self.release(), {'latest': 'v1.1.0'}),
            'annotated': (self.release(), {'annotation': None}),
            'notes do not name': (self.release(body='Generated notes'), {}),
            'workflow run built': (self.release(), {'run': {'head_sha': 'b' * 40}}),
        }
        for expected, (release, options) in cases.items():
            with self.subTest(expected=expected):
                self.assertTrue(any(expected in failure for failure in self.failures(release, **options)))

    def test_prerelease_must_not_be_latest(self):
        tag = 'v1.3.0-rc.1'
        release = self.release(tag_name=tag, prerelease=True, body='')
        self.assertEqual(self.failures(release, latest=TAG, annotation=None, tag=tag), [])
        self.assertTrue(self.failures(release, latest=tag, annotation=None, tag=tag))


class SmokeTests(unittest.TestCase):
    def setUp(self):
        self.directory = Path(tempfile.mkdtemp())
        self.addCleanup(shutil.rmtree, self.directory)
        write_release(self.directory)
        self.target = 'linux_amd64'
        self.archive = self.directory / audit_release.archive_name(TAG, self.target)

    def smoke(self, outputs, write_home=False):
        def run(command, **kwargs):
            if write_home:
                (Path(kwargs['env']['HOME']) / 'state.json').write_text('{}')
            return subprocess.CompletedProcess(command, 0, outputs[tuple(command[1:])], '')

        arguments = type('Arguments', (), {'tag': TAG, 'archive': self.archive})
        with patch.object(audit_release.subprocess, 'run', side_effect=run), \
                patch.object(audit_release, 'host_target', return_value=self.target):
            return audit_release.smoke(arguments)

    OUTPUTS = {
        ('--version',): f'SSH KeyFlow {TAG}\n',
        ('keys', 'list', '--json'): '{"creations":[],"keys":[]}\n',
        ('node', 'show', '--json'): '{"node":null,"is_admin":false}\n',
        ('fleet', 'show', '--json'): '{"fleet":null}\n',
    }

    def test_clean_run_passes(self):
        result = self.smoke(self.OUTPUTS)
        self.assertEqual(result['failures'], [])
        self.assertEqual(result['target'], self.target)

    def test_wrong_version_and_home_writes_fail(self):
        outputs = {**self.OUTPUTS, ('--version',): 'SSH KeyFlow v1.1.9\n'}
        failures = self.smoke(outputs, write_home=True)['failures']
        self.assertTrue(any('--version' in failure for failure in failures))
        self.assertTrue(any('wrote to the home' in failure for failure in failures))

    def test_emulated_host_fails(self):
        arguments = type('Arguments', (), {'tag': TAG, 'archive': self.archive})
        with patch.object(audit_release.subprocess, 'run',
                          side_effect=lambda command, **kwargs: subprocess.CompletedProcess(
                              command, 0, self.OUTPUTS[tuple(command[1:])], '')), \
                patch.object(audit_release, 'host_target', return_value='darwin_arm64'):
            failures = audit_release.smoke(arguments)['failures']
        self.assertTrue(any('must run natively' in failure for failure in failures))


class ReportAndRecordTests(unittest.TestCase):
    def setUp(self):
        self.directory = Path(tempfile.mkdtemp())
        self.addCleanup(shutil.rmtree, self.directory)

    def audit(self):
        return {
            'tag': TAG, 'repository': 'example/project', 'candidate': COMMIT, 'tag_object': 'b' * 40,
            'annotated': True, 'release_url': f'https://github.com/example/project/releases/tag/{TAG}',
            'release_id': 7, 'published_at': '2026-12-02T10:00:00Z', 'prerelease': False, 'draft': False,
            'latest': TAG,
            'workflow': {'id': 9, 'head_sha': COMMIT, 'head_branch': TAG, 'status': 'completed',
                         'conclusion': 'success', 'created_at': '2026-12-02T09:50:00Z',
                         'updated_at': '2026-12-02T10:05:00Z',
                         'html_url': 'https://github.com/example/project/actions/runs/9'},
            'assets': [{'digest': 'sha256:00', 'id': 1, 'name': 'SHA256SUMS', 'size': 1}],
            'binaries': [{'target': target, 'sha256': '0' * 64, 'embedded_version_tag': TAG,
                          'embedded_version_count': 1, 'go_toolchain': 'go1.26.0'}
                         for target in audit_release.TARGET_NAMES],
            'checks': [], 'failures': [],
        }

    def smoke_file(self, target, failures=()):
        path = self.directory / f'smoke-{target}.json'
        path.write_text(json.dumps({'tag': TAG, 'target': target, 'host': target, 'python': '3.12.13',
                                    'commands': [{'command': '--version', 'exit': 0,
                                                  'stdout': f'SSH KeyFlow {TAG}'}],
                                    'failures': list(failures)}))
        return path

    def report(self, smokes):
        verify = self.directory / 'verify.json'
        verify.write_text(json.dumps(self.audit()))
        arguments = type('Arguments', (), {'verify': verify, 'smoke': smokes})
        return audit_release.report(arguments)

    def test_report_requires_every_target(self):
        smokes = [self.smoke_file(target) for target in audit_release.TARGET_NAMES[:-1]]
        failures = self.report(smokes)['failures']
        self.assertEqual(failures, [f'no native smoke result for {audit_release.TARGET_NAMES[-1]}'])

    def test_report_collects_smoke_failures(self):
        smokes = [self.smoke_file(target, ['boom'] if target == 'windows_arm64' else [])
                  for target in audit_release.TARGET_NAMES]
        self.assertEqual(self.report(smokes)['failures'], ['windows_arm64: boom'])

    def test_record_renders_section_and_assets(self):
        smokes = [self.smoke_file(target) for target in audit_release.TARGET_NAMES]
        audit = self.directory / f'audit-{TAG}.json'
        audit.write_text(json.dumps(self.report(smokes)))
        arguments = type('Arguments', (), {'audit': audit, 'output': self.directory / 'scratch'})
        section = audit_release.record(arguments)
        self.assertTrue(section.startswith(f'## 2026-12-02: {TAG} publication audit\n'))
        self.assertIn(f'[Release workflow 9](https://github.com/example/project/actions/runs/9) built `{COMMIT}`',
                      section)
        self.assertIn('windows_arm64 (Python 3.12.13)', section)
        record = json.loads((self.directory / 'scratch' / f'release-{TAG}' / 'published-assets.json')
                            .read_text(encoding='utf-8'))
        self.assertEqual(record['candidate'], COMMIT)
        self.assertEqual(record['workflow']['databaseId'], 9)
        self.assertEqual(len(record['binaries']), 6)

    def test_record_marks_manual_fields(self):
        audit = self.directory / 'audit.json'
        audit.write_text(json.dumps(dict(self.audit(), smoke=[])))
        arguments = type('Arguments', (), {'audit': audit, 'output': self.directory})
        section = audit_release.record(arguments)
        self.assertIn('- Audit tools: `scripts/audit_release.py`', section)
        record = json.loads((self.directory / f'release-{TAG}' / 'published-assets.json')
                            .read_text(encoding='utf-8'))
        for key in ('installer_main', 'installer_sha256', 'powershell_version', 'installer_smoke'):
            self.assertIsNone(record[key])
        self.assertEqual(record['limits'], 'TODO(maintainer)')

    def test_record_refresh_reads_final_run(self):
        audit = self.directory / 'audit.json'
        running = dict(self.audit()['workflow'], status='in_progress', conclusion=None)
        audit.write_text(json.dumps(dict(self.audit(), workflow=running, smoke=[])))
        final = dict(running, status='completed', conclusion='success')
        arguments = type('Arguments', (), {'audit': audit, 'output': self.directory,
                                           'refresh': True, 'repository': None})
        with patch.object(audit_release, 'release_run', return_value=final) as lookup:
            audit_release.record(arguments)
        lookup.assert_called_once_with('example/project', TAG, 9)
        record = json.loads((self.directory / f'release-{TAG}' / 'published-assets.json')
                            .read_text(encoding='utf-8'))
        self.assertEqual(record['workflow']['conclusion'], 'success')

    def test_record_refresh_refuses_other_commit(self):
        audit = self.directory / 'audit.json'
        audit.write_text(json.dumps(dict(self.audit(), smoke=[])))
        arguments = type('Arguments', (), {'audit': audit, 'output': self.directory,
                                           'refresh': True, 'repository': None})
        other = dict(self.audit()['workflow'], head_sha='c' * 40)
        with patch.object(audit_release, 'release_run', return_value=other), \
                self.assertRaises(audit_release.AuditError):
            audit_release.record(arguments)

    def test_verify_error_still_writes_a_result(self):
        out = self.directory / 'audit' / 'verify.json'
        arguments = ['verify', '--repository', 'example/project', '--tag', TAG,
                     '--assets-dir', str(self.directory / 'missing'), '--out', str(out)]
        with patch.object(audit_release, 'gh_json', side_effect=audit_release.AuditError('HTTP 502')), \
                patch('sys.stderr'):
            self.assertEqual(audit_release.main(arguments), 1)
        result = json.loads(out.read_text(encoding='utf-8'))
        self.assertEqual(result['tag'], TAG)
        self.assertEqual(result['failures'], ['verify did not complete: HTTP 502'])

    def test_record_refuses_failed_audit(self):
        audit = self.directory / 'audit.json'
        audit.write_text(json.dumps(dict(self.audit(), failures=['boom'])))
        arguments = type('Arguments', (), {'audit': audit, 'output': self.directory})
        with self.assertRaises(audit_release.AuditError):
            audit_release.record(arguments)


if __name__ == '__main__':
    unittest.main()
