"""Publish built assets; caller must serialize this operation across release tags."""

import argparse
import json
from pathlib import Path
import re
import subprocess
import sys
import tempfile


class ReleaseError(ValueError):
    pass


def version(tag):
    """Return numeric stable precedence and whether this tag is a preview."""
    if not isinstance(tag, str):
        raise ReleaseError('Release tag must be a string.')
    match = re.fullmatch(r'v(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)\.(0|[1-9][0-9]*)'
                         r'(?:-([0-9A-Za-z-]+(?:\.[0-9A-Za-z-]+)*))?', tag)
    if not match:
        raise ReleaseError('Expected a release tag such as v1.2.3 or v1.2.3-rc.1.')
    preview = match[4]
    if preview and any(part.isdigit() and len(part) > 1 and part[0] == '0'
                       for part in preview.split('.')):
        raise ReleaseError('Numeric prerelease identifiers must not have leading zeroes.')
    return tuple(int(match[index]) for index in (1, 2, 3)), preview is not None


def release_record(value):
    if (not isinstance(value, dict) or not isinstance(value.get('tag_name'), str)
            or type(value.get('draft')) is not bool
            or type(value.get('prerelease')) is not bool):
        raise ReleaseError('GitHub returned an invalid release record.')
    return value


def decode_json(text):
    try:
        return json.loads(text)
    except json.JSONDecodeError as error:
        raise ReleaseError('GitHub returned invalid JSON; publication stopped.') from error


def current_latest(repository):
    endpoint = f'repos/{repository}/releases'
    result = subprocess.run(['gh', 'api', endpoint + '/latest', '--include'],
                            capture_output=True, text=True, check=False)
    # --include exposes the HTTP status, so a network/auth failure cannot be
    # confused with an absent latest release by matching an error message.
    response = re.fullmatch(r'HTTP/\S+ ([0-9]{3})[^\n]*\n.*?\n\n(.*)',
                            result.stdout.replace('\r\n', '\n'), re.DOTALL)
    if response is None:
        raise ReleaseError('Latest lookup did not return an HTTP response; publication stopped.')
    status = int(response[1])
    if status == 200 and result.returncode == 0:
        latest = release_record(decode_json(response[2]))
        if latest['draft'] or latest['prerelease']:
            raise ReleaseError('Latest release is not a published stable release.')
        numeric, preview = version(latest['tag_name'])
        if preview:
            raise ReleaseError('Latest release has a prerelease tag.')
        return numeric
    if status != 404:
        raise ReleaseError(f'Latest lookup failed (HTTP {status}); publication stopped.')

    # A 404 can also hide an inaccessible repository. Require a successful
    # paginated listing with no published stable releases before bootstrapping.
    result = subprocess.run(['gh', 'api', endpoint, '--paginate', '--slurp'],
                            capture_output=True, text=True, check=False)
    if result.returncode:
        raise ReleaseError('Could not verify absence of stable releases; publication stopped.')
    pages = decode_json(result.stdout)
    if not isinstance(pages, list) or not pages or any(not isinstance(page, list) for page in pages):
        raise ReleaseError('GitHub returned an invalid release listing.')
    for page in pages:
        for item in page:
            item = release_record(item)
            if not item['draft'] and not item['prerelease']:
                raise ReleaseError('Latest is missing despite a published stable release; publication stopped.')
    return None


def tag_source(repository, tag):
    """Return (commit, annotation) for a tag; annotation is None if lightweight."""
    def api(endpoint):
        result = subprocess.run(['gh', 'api', f'repos/{repository}/{endpoint}'],
                                capture_output=True, text=True, check=False)
        if result.returncode:
            raise ReleaseError(f'Could not read {endpoint}; publication stopped.')
        value = decode_json(result.stdout)
        if not isinstance(value, dict) or not isinstance(value.get('object'), dict):
            raise ReleaseError(f'GitHub returned an invalid record for {endpoint}.')
        return value

    def sha(target):
        if not isinstance(target.get('sha'), str) or not re.fullmatch(r'[0-9a-f]{40}', target['sha']):
            raise ReleaseError(f'GitHub returned an invalid object for {tag}.')
        return target['sha']

    # Read the tag from GitHub: actions/checkout may turn an annotated tag
    # into a lightweight one in the runner's clone.
    target = api(f'git/ref/tags/{tag}')['object']
    if target.get('type') == 'commit':
        return sha(target), None
    if target.get('type') != 'tag':
        raise ReleaseError(f'{tag} does not name a commit; publication stopped.')
    annotation = api(f'git/tags/{sha(target)}')
    commit = annotation['object']
    if commit.get('type') != 'commit' or not isinstance(annotation.get('message'), str):
        raise ReleaseError(f'{tag} does not annotate a commit; publication stopped.')
    return sha(commit), annotation['message'].strip()


def read_notes(tag, notes_root):
    """Return the prepared notes body without its H1, or None for a prerelease without notes.

    A stable release must have `<notes_root>/release-<tag>/release-notes.md`.
    """
    path = Path(notes_root) / f'release-{tag}' / 'release-notes.md'
    if not path.is_file():
        if version(tag)[1]:
            return None
        raise ReleaseError(f'{path.as_posix()} is missing; a stable release publishes prepared notes.')
    lines = path.read_text(encoding='utf-8').replace('\r\n', '\n').strip().split('\n')
    # GitHub shows the release title; drop the file's own H1.
    if lines and lines[0].startswith('# '):
        lines = lines[1:]
    body = '\n'.join(lines).strip()
    if not body:
        raise ReleaseError(f'{path.as_posix()} is empty.')
    return body


def with_source(body, tag, commit, annotation, run_url):
    """Append the source and verification section to prepared notes."""
    if annotation is None:
        raise ReleaseError(f'{tag} is not an annotated tag; prepared notes need its annotation.')
    built = f'Built from `{commit}` (tag `{tag}`)'
    built += f' by release workflow run {run_url}.' if run_url else '.'
    # The fence must be longer than any backtick run in the annotation.
    fence = '`' * max(3, 1 + max((len(run) for run in re.findall(r'`+', annotation)), default=0))
    source = ['## Source and verification', '', built, '',
              'Tag annotation:', '', fence + 'text', annotation, fence]
    return body + '\n\n' + '\n'.join(source) + '\n'


def check_repository(repository):
    if not re.fullmatch(r'[A-Za-z0-9_.-]+/[A-Za-z0-9_.-]+', repository):
        raise ReleaseError('Expected an explicit OWNER/REPO repository.')


def publish(repository, tag, assets, notes=None):
    numeric, preview = version(tag)
    check_repository(repository)
    if not assets:
        raise ReleaseError('No release assets were found.')
    if notes is None and not preview:
        raise ReleaseError('A stable release needs prepared notes.')
    latest = None if preview else current_latest(repository)
    advance = not preview and (latest is None or numeric > latest)
    with tempfile.TemporaryDirectory() as workspace:
        if notes is None:
            source = ['--generate-notes']
        else:
            notes_file = Path(workspace) / 'notes.md'
            notes_file.write_text(notes, encoding='utf-8', newline='\n')
            source = ['--notes-file', str(notes_file)]
        command = ['gh', 'release', 'create', tag, *(str(asset) for asset in assets),
                   '--repo', repository, '--verify-tag', *source,
                   '--latest=true' if advance else '--latest=false']
        if preview:
            command.append('--prerelease')
        subprocess.run(command, check=True)


def main(argv=None):
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument('--repository', required=True)
    parser.add_argument('--version', required=True)
    parser.add_argument('--assets', type=Path, default=Path('dist'))
    parser.add_argument('--notes-root', type=Path, default=Path('.scratch'),
                        help='directory holding release-<tag>/release-notes.md')
    parser.add_argument('--commit', help='commit the workflow built (GITHUB_SHA)')
    parser.add_argument('--run-url', help='workflow run URL for the source section')
    arguments = parser.parse_args(argv)
    try:
        tag = arguments.version
        version(tag)
        check_repository(arguments.repository)
        # Missing notes fail here, before any GitHub API call.
        notes = read_notes(tag, arguments.notes_root)
        commit, annotation = tag_source(arguments.repository, tag)
        if arguments.commit and arguments.commit != commit:
            raise ReleaseError(f'{tag} names {commit}, not the built commit {arguments.commit}.')
        if notes is not None:
            notes = with_source(notes, tag, commit, annotation, arguments.run_url)
        publish(arguments.repository, tag,
                sorted(path for path in arguments.assets.glob('*') if path.is_file()), notes)
    except (ReleaseError, subprocess.CalledProcessError, OSError) as error:
        print(f'Release failed: {error}', file=sys.stderr)
        return 1
    return 0


if __name__ == '__main__':
    sys.exit(main())
