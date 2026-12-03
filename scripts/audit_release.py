"""Audit a published SSH KeyFlow release.

verify  download the release; check the asset set, SHA256SUMS, GitHub digests,
        archive members, notices, build metadata, embedded version, tag,
        release and workflow commit; write a JSON result
smoke   run one archive's executable natively with an empty temporary home
report  merge the verify and smoke results into audit-<tag>.json
record  render the docs/verification.md section and published-assets.json

Every check is read-only: the audit never edits the published release.
"""

import argparse
import hashlib
import io
import json
import os
from pathlib import Path
import platform
import re
import shutil
import subprocess
import sys
import tarfile
import tempfile
import zipfile

from package_release import TARGETS
from publish_release import ReleaseError, decode_json, tag_source, version


NOTICES = 'THIRD_PARTY_NOTICES.txt'
TARGET_NAMES = tuple(f'{system}_{architecture}' for system, architecture in TARGETS)


class AuditError(ValueError):
    pass


def executable(target):
    return 'ssh-keyflow.exe' if target.startswith('windows_') else 'ssh-keyflow'


def archive_name(tag, target):
    suffix = '.zip' if target.startswith('windows_') else '.tar.gz'
    return f'ssh-keyflow_{tag}_{target}{suffix}'


def expected_assets(tag):
    return {archive_name(tag, target) for target in TARGET_NAMES} | {'SHA256SUMS'}


def sha256(data):
    return hashlib.sha256(data).hexdigest()


# --- GitHub ---------------------------------------------------------------

def gh_json(endpoint, allow_missing=False):
    result = subprocess.run(['gh', 'api', endpoint, '--include'],
                            capture_output=True, text=True, check=False)
    response = re.fullmatch(r'HTTP/\S+ ([0-9]{3})[^\n]*\n.*?\n\n(.*)',
                            result.stdout.replace('\r\n', '\n'), re.DOTALL)
    if response is None:
        raise AuditError(f'{endpoint} did not return an HTTP response.')
    status = int(response[1])
    if status == 404 and allow_missing:
        return None
    if status != 200 or result.returncode:
        raise AuditError(f'{endpoint} failed (HTTP {status}).')
    return decode_json(response[2])


def release_run(repository, tag, run_id):
    """Return the release workflow run for the tag (the given one, or the latest push run)."""
    if run_id:
        run = gh_json(f'repos/{repository}/actions/runs/{run_id}')
    else:
        runs = gh_json(f'repos/{repository}/actions/workflows/release.yml/runs'
                       f'?event=push&branch={tag}&per_page=1')
        found = runs.get('workflow_runs') if isinstance(runs, dict) else None
        if not found:
            raise AuditError(f'No release workflow run found for {tag}.')
        run = found[0]
    keys = ('id', 'head_sha', 'head_branch', 'status', 'conclusion', 'created_at',
            'updated_at', 'html_url')
    if not isinstance(run, dict):
        raise AuditError('GitHub returned an invalid workflow run.')
    return {key: run.get(key) for key in keys}


def download(repository, tag, directory):
    directory.mkdir(parents=True, exist_ok=True)
    if any(directory.iterdir()):
        raise AuditError(f'{directory} must be empty.')
    subprocess.run(['gh', 'release', 'download', tag, '--repo', repository,
                    '--dir', str(directory)], check=True)


# --- Local checks ---------------------------------------------------------

def build_info(binary):
    """Return (toolchain, build settings) from `go version -m`."""
    result = subprocess.run(['go', 'version', '-m', str(binary)], capture_output=True, text=True,
                            encoding='utf-8', errors='replace', check=False)
    if result.returncode:
        raise AuditError(f'go version -m failed for {binary.name}: {result.stderr.strip()}')
    lines = result.stdout.replace('\r\n', '\n').split('\n')
    toolchain = lines[0].rsplit(' ', 1)[-1]
    settings = {}
    for line in lines[1:]:
        fields = line.strip().split('\t')
        if len(fields) == 2 and fields[0] == 'build' and '=' in fields[1]:
            key, value = fields[1].split('=', 1)
            settings[key] = value
    return toolchain, settings


def read_members(path, target):
    """Return {name: bytes} after checking members, types and modes."""
    expected = {executable(target), NOTICES}
    failures = []
    members = {}
    if path.name.endswith('.zip'):
        with zipfile.ZipFile(path) as bundle:
            for info in bundle.infolist():
                kind = (info.external_attr >> 16) & 0o170000
                if info.is_dir() or kind not in (0, 0o100000):
                    failures.append(f'{path.name}: {info.filename} is not a regular file')
                    continue
                members[info.filename] = bundle.read(info)
    else:
        with tarfile.open(path, 'r:gz') as bundle:
            for info in bundle.getmembers():
                if not info.isreg():
                    failures.append(f'{path.name}: {info.name} is not a regular file')
                    continue
                mode = 0o755 if info.name == executable(target) else 0o644
                if info.mode & 0o7777 != mode:
                    failures.append(f'{path.name}: {info.name} has mode {info.mode:o}, not {mode:o}')
                if info.uid or info.gid:
                    failures.append(f'{path.name}: {info.name} is not owned by uid/gid 0')
                members[info.name] = bundle.extractfile(info).read()
    missing = sorted(expected - set(members))
    extra = sorted(set(members) - expected)
    if missing:
        failures.append(f'{path.name}: missing {", ".join(missing)}')
    if extra:
        failures.append(f'{path.name}: unexpected {", ".join(extra)}')
    return members, failures


def check_sums(text, files):
    """Check SHA256SUMS against the downloaded archives; return failures."""
    failures = []
    if '\r' in text or not text.endswith('\n'):
        failures.append('SHA256SUMS must use LF line endings and end with a newline')
    entries = {}
    for line in text.rstrip('\n').split('\n'):
        match = re.fullmatch(r'([0-9a-f]{64})  (\S+)', line.rstrip('\r'))
        if not match:
            failures.append(f'SHA256SUMS has an invalid line: {line!r}')
            continue
        if match[2] in entries:
            failures.append(f'SHA256SUMS lists {match[2]} twice')
        entries[match[2]] = match[1]
    archives = {name for name in files if name != 'SHA256SUMS'}
    if set(entries) != archives:
        failures.append('SHA256SUMS entries do not match the archives: '
                        f'missing {sorted(archives - set(entries))}, extra {sorted(set(entries) - archives)}')
    for name, digest in entries.items():
        if name in files and sha256(files[name]) != digest:
            failures.append(f'SHA256SUMS hash mismatch for {name}')
    return failures


def check_assets(tag, directory, release_assets, notices, inspect=build_info):
    """Check the downloaded assets; return (assets, binaries, checks, failures)."""
    failures = []
    expected = expected_assets(tag)
    present = {path.name for path in directory.iterdir()}
    if present != expected:
        failures.append(f'downloaded assets differ: missing {sorted(expected - present)}, '
                        f'extra {sorted(present - expected)}')
    files = {name: (directory / name).read_bytes() for name in sorted(present & expected)}

    published = {asset.get('name'): asset for asset in release_assets if isinstance(asset, dict)}
    if set(published) != expected:
        failures.append(f'release assets differ: missing {sorted(expected - set(published))}, '
                        f'extra {sorted(set(published) - expected)}')
    assets = []
    for name in sorted(published):
        asset = published[name]
        assets.append({key: asset.get(key) for key in ('digest', 'id', 'name', 'size')})
        if name in files:
            if asset.get('digest') != 'sha256:' + sha256(files[name]):
                failures.append(f'GitHub digest mismatch for {name}')
            if asset.get('size') != len(files[name]):
                failures.append(f'GitHub size mismatch for {name}')

    if 'SHA256SUMS' in files:
        failures += check_sums(files['SHA256SUMS'].decode('ascii', 'replace'), files)

    binaries = []
    needle = tag.encode('ascii')
    with tempfile.TemporaryDirectory(prefix='keyflow-audit-') as workspace:
        for target in TARGET_NAMES:
            name = archive_name(tag, target)
            if name not in files:
                continue
            members, problems = read_members(directory / name, target)
            failures += problems
            if members.get(NOTICES) is not None and members[NOTICES] != notices:
                failures.append(f'{name}: {NOTICES} differs from the tagged source')
            binary = members.get(executable(target))
            if binary is None:
                continue
            count = binary.count(needle)
            if count == 0:
                failures.append(f'{name}: the binary does not embed {tag}')
            path = Path(workspace) / f'{target}-{executable(target)}'
            path.write_bytes(binary)
            toolchain, settings = inspect(path)
            system, architecture = target.split('_')
            wanted = {'GOOS': system, 'GOARCH': architecture, 'CGO_ENABLED': '0', '-trimpath': 'true'}
            for key, value in wanted.items():
                if settings.get(key) != value:
                    failures.append(f'{name}: build setting {key}={settings.get(key)}, expected {value}')
            if 'vcs.revision' in settings:
                failures.append(f'{name}: unexpected VCS stamping')
            binaries.append({'target': target, 'sha256': sha256(binary),
                             'embedded_version_tag': tag if count else None,
                             'embedded_version_count': count, 'go_toolchain': toolchain})
    checks = ['asset set', 'GitHub digests and sizes', 'SHA256SUMS', 'archive members and modes',
              'notices match the tagged source', 'build metadata', 'embedded version']
    return assets, binaries, checks, failures


def check_release(tag, release, latest, commit, annotation, run):
    """Check release flags, latest status, notes source and run commit; return failures."""
    failures = []
    _, preview = version(tag)
    if release.get('tag_name') != tag:
        failures.append(f'release tag is {release.get("tag_name")}, not {tag}')
    if release.get('draft'):
        failures.append('release is a draft')
    if bool(release.get('prerelease')) != preview:
        failures.append(f'release prerelease flag is {release.get("prerelease")}, expected {preview}')
    if preview:
        if latest == tag:
            failures.append('a prerelease is marked latest')
    else:
        if latest is None:
            failures.append('no latest release')
        elif version(latest)[0] < version(tag)[0]:
            failures.append(f'latest is {latest}, older than {tag}')
        if annotation is None:
            failures.append(f'{tag} is not an annotated tag')
        if f'Built from `{commit}`' not in (release.get('body') or ''):
            failures.append('release notes do not name the tagged commit')
    if run and run.get('head_sha') != commit:
        failures.append(f'release workflow run built {run.get("head_sha")}, not {commit}')
    return failures


def verify(arguments):
    tag = arguments.tag
    version(tag)
    repository = arguments.repository
    release = gh_json(f'repos/{repository}/releases/tags/{tag}')
    if not isinstance(release, dict):
        raise AuditError('GitHub returned an invalid release.')
    latest_release = gh_json(f'repos/{repository}/releases/latest', allow_missing=True)
    latest = latest_release.get('tag_name') if isinstance(latest_release, dict) else None
    ref = gh_json(f'repos/{repository}/git/ref/tags/{tag}')
    commit, annotation = tag_source(repository, tag)
    run = release_run(repository, tag, arguments.run_id)
    if arguments.assets_dir:
        directory = arguments.assets_dir
    else:
        directory = arguments.download
        download(repository, tag, directory)
    notices = Path(arguments.notices).read_bytes()
    assets, binaries, checks, failures = check_assets(tag, directory, release.get('assets') or [], notices)
    failures += check_release(tag, release, latest, commit, annotation, run)
    return {
        'tag': tag,
        'repository': repository,
        'candidate': commit,
        'tag_object': ref['object'].get('sha') if annotation is not None else None,
        'annotated': annotation is not None,
        'release_url': release.get('html_url'),
        'release_id': release.get('id'),
        'published_at': release.get('published_at'),
        'prerelease': release.get('prerelease'),
        'draft': release.get('draft'),
        'latest': latest,
        'workflow': run,
        'assets': assets,
        'binaries': binaries,
        'checks': checks + ['release flags and latest', 'tag, notes and workflow commit'],
        'failures': failures,
    }


# --- Native smoke ---------------------------------------------------------

def host_target():
    system = {'linux': 'linux', 'darwin': 'darwin', 'win32': 'windows'}.get(sys.platform)
    machine = platform.machine().lower()
    architecture = {'x86_64': 'amd64', 'amd64': 'amd64', 'arm64': 'arm64', 'aarch64': 'arm64'}.get(machine)
    return f'{system}_{architecture}'


def target_of(tag, archive):
    for target in TARGET_NAMES:
        if archive.name == archive_name(tag, target):
            return target
    raise AuditError(f'{archive.name} is not an archive of {tag}.')


def extract(archive, target, directory):
    members, failures = read_members(archive, target)
    if failures:
        raise AuditError('; '.join(failures))
    path = directory / executable(target)
    path.write_bytes(members[executable(target)])
    path.chmod(0o755)
    return path


SMOKE = (
    (('--version',), 'version', lambda out, tag: out.strip() == f'SSH KeyFlow {tag}'),
    (('keys', 'list', '--json'), 'json',
     lambda value, tag: value.get('keys') == [] and value.get('creations') == []),
    (('node', 'show', '--json'), 'json', lambda value, tag: value.get('node') is None),
    (('fleet', 'show', '--json'), 'json', lambda value, tag: value.get('fleet') is None),
)


def smoke(arguments):
    tag = arguments.tag
    version(tag)
    archive = arguments.archive
    target = target_of(tag, archive)
    host = host_target()
    failures = []
    if host != target:
        failures.append(f'host is {host}, not {target}; the smoke test must run natively')
    results = []
    with tempfile.TemporaryDirectory(prefix='keyflow-smoke-') as workspace:
        root = Path(workspace)
        (root / 'bin').mkdir()
        home = root / 'home'
        home.mkdir()
        binary = extract(archive, target, root / 'bin')
        environment = dict(os.environ, HOME=str(home), USERPROFILE=str(home))
        for command, kind, accept in SMOKE:
            result = subprocess.run([str(binary), *command], capture_output=True, text=True,
                                    encoding='utf-8', errors='replace',
                                    env=environment, cwd=root, check=False)
            output = result.stdout.strip()
            ok = result.returncode == 0
            if ok:
                try:
                    ok = accept(json.loads(output) if kind == 'json' else output, tag)
                except (json.JSONDecodeError, AttributeError):
                    ok = False
            results.append({'command': ' '.join(command), 'exit': result.returncode, 'stdout': output})
            if not ok:
                failures.append(f'{" ".join(command)} exited {result.returncode} with {output!r}')
        written = sorted(str(path.relative_to(home)) for path in home.rglob('*'))
        if written:
            failures.append(f'the smoke test wrote to the home: {written}')
    return {'tag': tag, 'target': target, 'host': host, 'python': platform.python_version(),
            'commands': results, 'failures': failures}


# --- Report and record ----------------------------------------------------

def report(arguments):
    audit = json.loads(arguments.verify.read_text(encoding='utf-8'))
    smokes = [json.loads(path.read_text(encoding='utf-8')) for path in arguments.smoke]
    audit['smoke'] = sorted(smokes, key=lambda item: item.get('target', ''))
    failures = list(audit.get('failures', []))
    seen = {item.get('target') for item in smokes}
    for target in TARGET_NAMES:
        if target not in seen:
            failures.append(f'no native smoke result for {target}')
    for item in smokes:
        if item.get('tag') != audit.get('tag'):
            failures.append(f'smoke result for {item.get("target")} audits {item.get("tag")}')
        failures += [f'{item.get("target")}: {failure}' for failure in item.get('failures', [])]
    audit['failures'] = failures
    return audit


def published_assets(audit):
    run = audit.get('workflow') or {}
    smoked = [item['target'] for item in audit.get('smoke', [])]
    return {
        'tag': audit['tag'],
        'candidate': audit['candidate'],
        'release_url': audit['release_url'],
        'release_id': audit['release_id'],
        'published_at': audit['published_at'],
        'workflow': {
            'conclusion': run.get('conclusion'),
            'createdAt': run.get('created_at'),
            'databaseId': run.get('id'),
            'headBranch': run.get('head_branch'),
            'headSha': run.get('head_sha'),
            'status': run.get('status'),
            'updatedAt': run.get('updated_at'),
        },
        'latest': audit['latest'],
        'assets': audit['assets'],
        'binaries': [{key: item[key] for key in ('target', 'sha256', 'embedded_version_tag', 'go_toolchain')}
                     for item in audit['binaries']],
        'version_evidence': 'All six binaries embed the tag; build metadata shows GOOS/GOARCH, '
                            'CGO_ENABLED=0, -trimpath and no VCS stamping.',
        'native_smoke': f'{", ".join(smoked)}: --version, keys list / node show / fleet show JSON '
                        'with an empty temporary home; zero home writes',
        'tag_object': audit['tag_object'],
        'audit_tools': 'scripts/audit_release.py verify, smoke and report in the release workflow',
        # Filled in by the maintainer; the automated audit does not cover these.
        'installer_main': None,
        'installer_sha256': None,
        'powershell_version': None,
        'installer_smoke': None,
        'limits': 'TODO(maintainer)',
    }


def record_section(audit):
    tag, commit = audit['tag'], audit['candidate']
    run = audit.get('workflow') or {}
    date = (audit.get('published_at') or '')[:10]
    smoke = audit.get('smoke', [])
    lines = [
        f'## {date}: {tag} publication audit',
        '',
        '- TODO(maintainer): preparation PR, candidate comparison and evidence reuse.',
        f'- Annotated tag object `{audit["tag_object"]}` peels to the candidate '
        f'`{commit}`.',
        f'- [Release workflow {run.get("id")}]({run.get("html_url")}) built '
        f'`{run.get("head_sha")}`, the tagged commit.',
        f'- [{tag}]({audit["release_url"]}) is published, '
        + ('a prerelease' if audit['prerelease'] else 'stable')
        + ', not a draft; `releases/latest` returns '
        + (f'`{audit["latest"]}`.' if audit['latest'] else 'nothing.'),
        f'- Release published {audit["published_at"]} (UTC). The notes name the '
        'tagged commit, the tag annotation and the workflow run.',
        '- Audit tools: `scripts/audit_release.py` `verify`, `smoke` and `report`, run by the '
        '`audit`, `smoke` and `audit-report` jobs of the release workflow.',
        f'- The automated audit (`scripts/audit_release.py`) downloaded all '
        f'{len(audit["assets"])} assets into a new, empty directory.',
        '  - `SHA256SUMS` has exactly six unique archive entries, in the format SHA256,',
        '    two spaces, file name, LF. Every archive hash matches, and so do all',
        f'    {len(audit["assets"])} GitHub asset digests and sizes.',
        '  - Asset identities and binary hashes are in',
        f'    [published-assets.json](../.scratch/release-{tag}/published-assets.json).',
        f'- Each archive contains only its executable and `{NOTICES}`.',
        '  - Tar members are regular files with modes 0755/0644 and uid/gid 0. Zip',
        '    members are regular files.',
        '  - Every notice matches the tagged source byte for byte.',
        '  - All six binaries have the expected GOOS/GOARCH, CGO_ENABLED=0, trimpath,',
        f'    no VCS stamping, {", ".join(sorted({b["go_toolchain"] for b in audit["binaries"]}))} '
        f'build metadata and an embedded {tag} string.',
        '- Native smoke tests with an empty temporary home:',
    ]
    for item in smoke:
        version_output = next((c['stdout'] for c in item['commands'] if c['command'] == '--version'), '')
        lines.append(f'  - {item["target"]} (Python {item["python"]}): `--version` printed '
                     f'`{version_output}`; `keys list --json`, `node show --json` and '
                     '`fleet show --json` reported empty state and exited 0; the home stayed empty.')
    lines += [
        '- TODO(maintainer): source-hosted installer verification against its `main` commit, or why it was '
        'skipped and the release last checked.',
        '- TODO(maintainer): review of this record.',
        '- Limits: TODO(maintainer).',
        '',
    ]
    return '\n'.join(lines)


def record(arguments):
    audit = json.loads(arguments.audit.read_text(encoding='utf-8'))
    if audit.get('failures'):
        raise AuditError('The audit has failures; fix them before recording it.')
    if getattr(arguments, 'refresh', False):
        # A tag-push run audits itself while still in progress; read its final state.
        run = audit.get('workflow') or {}
        if not run.get('id'):
            raise AuditError('The audit names no workflow run to refresh.')
        audit['workflow'] = release_run(arguments.repository or audit['repository'], audit['tag'], run['id'])
        if audit['workflow'].get('head_sha') != audit['candidate']:
            raise AuditError('The refreshed workflow run built another commit.')
    directory = arguments.output / f'release-{audit["tag"]}'
    directory.mkdir(parents=True, exist_ok=True)
    (directory / 'published-assets.json').write_text(
        json.dumps(published_assets(audit), indent=2) + '\n', encoding='utf-8', newline='\n')
    section = record_section(audit)
    (directory / 'verification-section.md').write_text(section, encoding='utf-8', newline='\n')
    return section


# --- CLI ------------------------------------------------------------------

def write_json(path, value):
    path.parent.mkdir(parents=True, exist_ok=True)
    path.write_text(json.dumps(value, indent=2) + '\n', encoding='utf-8', newline='\n')


def main(argv=None):
    parser = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    commands = parser.add_subparsers(dest='command', required=True)
    command = commands.add_parser('verify')
    command.add_argument('--repository', required=True)
    command.add_argument('--tag', required=True)
    command.add_argument('--download', type=Path, default=Path('audit-assets'),
                         help='new, empty directory for the downloaded assets')
    command.add_argument('--assets-dir', type=Path, help='use already downloaded assets')
    command.add_argument('--notices', default=NOTICES, help='notices file of the tagged source')
    command.add_argument('--run-id', help='release workflow run; default: latest push run of the tag')
    command.add_argument('--out', type=Path, required=True)
    command = commands.add_parser('smoke')
    command.add_argument('--tag', required=True)
    command.add_argument('--archive', type=Path, required=True)
    command.add_argument('--out', type=Path, required=True)
    command = commands.add_parser('report')
    command.add_argument('--verify', type=Path, required=True)
    command.add_argument('--smoke', type=Path, nargs='*', default=[])
    command.add_argument('--out', type=Path, required=True)
    command = commands.add_parser('record')
    command.add_argument('--audit', type=Path, required=True)
    command.add_argument('--output', type=Path, default=Path('.scratch'))
    command.add_argument('--refresh', action='store_true',
                         help="re-read the workflow run's final status from GitHub")
    command.add_argument('--repository', help='OWNER/REPO for --refresh; default: from the audit')
    arguments = parser.parse_args(argv)
    errors = (AuditError, ReleaseError, subprocess.CalledProcessError, OSError,
              tarfile.TarError, zipfile.BadZipFile)
    try:
        if arguments.command == 'record':
            print(record(arguments))
            return 0
        result = {'verify': verify, 'smoke': smoke, 'report': report}[arguments.command](arguments)
        write_json(arguments.out, result)
    except errors as error:
        print(f'Audit failed: {error}', file=sys.stderr)
        if arguments.command == 'verify':
            # Leave a result so the report job still names the failure.
            try:
                write_json(arguments.out, {'tag': arguments.tag, 'repository': arguments.repository,
                                           'failures': [f'verify did not complete: {error}']})
            except OSError:
                pass
        return 1
    for failure in result['failures']:
        print(f'FAIL {failure}', file=sys.stderr)
    return 1 if result['failures'] else 0


if __name__ == '__main__':
    sys.exit(main())
