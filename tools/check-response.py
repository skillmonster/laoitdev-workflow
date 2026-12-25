#!/usr/bin/env python3
"""One response standard per API: name it, and find what belongs to the other one or to none.

Usage: check-response.py <repo> [classic|coded|external] [backend repo]

The standard is the argument, else the `Response:` line of the nearest AGENTS.md at or above the repo, else
what the code shows (internal/errors/codes.go is coded). Prints "Response: classic | coded | external" and one
line per problem. external is an API that somebody else designed: its Go code is not checked, and its codes may
have any form.
Go repo: the code is the standard that was asked for; no answer is written by hand (a body with "message" or
"code", fiber.NewError, echo.NewHTTPError, a bare 4xx or 5xx status) outside internal/utils and tests. On
classic only changed files are read, because an old project may be full of them. A line that is not an answer
of this API (a payload for another service) ends with `// response: <reason>`.
Frontend or Flutter repo: the keys under common.errors are 7 digits on coded and words on classic, every
language has the same ones, no text falls back to error.message on coded and, when a backend repo is given,
every business code of its registry has a translation.
Exit 0 clean, 1 problem found, 2 usage.
"""
import json
import os
import re
import subprocess
import sys

STANDARDS = ('classic', 'coded', 'external')
SKIP = {'node_modules', 'vendor', '.git', 'dist', 'build', '.next', '.output', '.dart_tool', 'coverage'}
HAND = re.compile(
    r'"(message|code)"\s*:'
    r'|\b(fiber\.NewError|echo\.NewHTTPError)\('
    r'|\breturn\b.*\b(fiber|echo)\.Err[A-Z]'
    r'|\.(SendStatus|NoContent)\((?:[45]\d\d|(?:fiber|http)\.Status(?:Bad|Un|Forb|NotFound|Conf|Too|Inter|Gone|Req|Serv))'
)
KEY = re.compile(r'''['"]common\.errors\.([^'"$`{]+)['"]\s*:''')
REGISTER = re.compile(r'register\("(\d{7})"')


def files(root, *ext):
    for d, dirs, names in os.walk(root):
        dirs[:] = sorted(x for x in dirs if x not in SKIP)
        for n in sorted(names):
            if n.endswith(ext):
                yield os.path.relpath(os.path.join(d, n), root)


def read(root, rel):
    with open(os.path.join(root, rel), encoding='utf-8', errors='replace') as f:
        return f.read()


def declared(repo):
    d = os.path.abspath(repo)
    while True:
        if os.path.isfile(os.path.join(d, 'AGENTS.md')):
            m = re.search(r'(?m)^Response:[ \t]*(\S+)', read(d, 'AGENTS.md'))
            return m.group(1) if m else None
        if os.path.dirname(d) == d:
            return None
        d = os.path.dirname(d)


def changed(repo):
    """Changed and new files, or None without git."""
    def git(*a):
        return subprocess.run(['git', '-C', repo, '-c', 'core.quotepath=off', *a], capture_output=True, text=True)
    if git('rev-parse', '--git-dir').returncode:
        return None
    out = git('diff', '--relative', '--name-only', '--diff-filter=d', 'HEAD', '--').stdout
    return set((out + git('ls-files', '--others', '--exclude-standard').stdout).splitlines())


def registry(repo):
    """The numbers of codes.go and codes_<subject>.go."""
    return {n for f in files(repo, '.go') if re.search(r'internal/errors/codes(_\w+)?\.go$', f) and not f.endswith('_test.go')
            for n in REGISTER.findall(read(repo, f))}


def check_go(repo, standard):
    only = changed(repo) if standard == 'classic' else None
    for f in files(repo, '.go'):
        if f.endswith('_test.go') or 'internal/utils/' in f or (only is not None and f not in only):
            continue
        for i, line in enumerate(read(repo, f).splitlines(), 1):
            if HAND.search(line) and not line.lstrip().startswith('//') and not re.search(r'// response: \S', line):
                yield f'{f}:{i}: an answer written by hand: use utils.FlatSuccess* or a typed error: {line.strip()}'


def error_keys(repo):
    """{translation file: keys under common.errors}, from JSON (nested or flat) and from Dart maps."""
    out = {}
    for f in files(repo, '.json', '.dart'):
        text = read(repo, f)
        if 'errors' not in text:
            continue
        keys = set(KEY.findall(text))
        if f.endswith('.json'):
            try:
                node = json.loads(text)
                node = node.get('common', {}).get('errors', {}) if isinstance(node, dict) else {}
                keys |= set(node) if isinstance(node, dict) else set()
            except (ValueError, AttributeError):
                pass
        if keys:
            out[f] = keys
    # another language beside it that has none at all
    for f in [f for f in out if f.endswith('.json')]:
        folder = os.path.dirname(f)
        for n in os.listdir(os.path.join(repo, folder)):
            if n.endswith('.json'):
                out.setdefault(os.path.join(folder, n), set())
    return out


def check_client(repo, standard, backend):
    found = error_keys(repo)
    everything = set().union(*found.values()) if found else set()
    for f, keys in sorted(found.items()):
        for k in sorted(keys):
            if standard != 'external' and bool(re.fullmatch(r'\d{7}', k)) != (standard == 'coded'):
                yield f'{f}: common.errors.{k} is not a {standard} code'
        for k in sorted(everything - keys):
            yield f'{f}: common.errors.{k} is missing (another language has it)'
    if standard == 'coded':
        for f in files(repo, '.ts', '.tsx', '.dart'):
            for i, line in enumerate(read(repo, f).splitlines(), 1):
                if re.search(r'(defaultValue:|\?\?|\|\|).*\b(error|err|e|failure)\.message\b', line):
                    yield f'{f}:{i}: falls back to message, which is a name on coded; use detail: {line.strip()}'
        if backend:
            business = {n for n in registry(backend) if n[0] in '45' and n[:3] != '422' and n[5:] != '00'}
            for n in sorted(business - everything):
                yield f'common.errors.{n} has no translation (registered in the backend)'


def main(argv):
    if (not 2 <= len(argv) <= 4 or not os.path.isdir(argv[1]) or (len(argv) > 2 and argv[2] not in STANDARDS)
            or (len(argv) == 4 and not os.path.isdir(argv[3]))):
        print(__doc__.split('\n\n')[1], file=sys.stderr)
        return 2
    repo, backend = argv[1], argv[3] if len(argv) == 4 else None
    is_go = os.path.isfile(os.path.join(repo, 'go.mod')) or os.path.isdir(os.path.join(repo, 'internal/errors'))
    asked = argv[2] if len(argv) > 2 else declared(repo)
    if asked not in (None, *STANDARDS):
        print(f'AGENTS.md says "Response: {asked}": it must be classic, coded or external')
        return 1
    shown = None
    if is_go or backend:
        shown = 'coded' if registry(repo if is_go else backend) else 'classic'
    standard = asked or shown or 'classic'
    print(f'Response: {standard}')
    problems = []
    if shown and shown != standard and not (standard == 'external' and shown == 'classic'):
        problems.append(f'the backend is {shown} (internal/errors), but {standard} is asked for: one API has one standard')
    if not is_go:
        problems += check_client(repo, standard, backend)
    elif standard != 'external':
        problems += check_go(repo, standard)
    print('\n'.join(problems) if problems else 'OK: one response standard')
    return 1 if problems else 0


if __name__ == '__main__':
    sys.exit(main(sys.argv))
