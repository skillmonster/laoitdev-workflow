#!/usr/bin/env python3
"""Checks tools/check-response.py on small repos: what it must accept and what it must find."""
import os
import subprocess
import sys
import tempfile

TOOL = os.path.join(os.path.dirname(os.path.abspath(__file__)), 'check-response.py')
GO = {'go.mod': 'module x\n'}
CODED = {**GO, 'internal/errors/codes.go': 'var A = register("4090101", "USER_EMAIL_ALREADY_EXISTS", "x")\nvar B = register("4040100", "USER_NOT_FOUND", "x")\n'}
EN, LO = 'messages/en.json', 'messages/lo.json'
bad = total = 0


def write(root, tree):
    for rel, text in tree.items():
        p = os.path.join(root, rel)
        os.makedirs(os.path.dirname(p), exist_ok=True)
        with open(p, 'w') as f:
            f.write(text)


def expect(name, code, text, tree, *args, commit=None):
    """commit: files that are already in git, so they count as old. '@x' in args is a folder of the tree."""
    global bad, total
    total += 1
    with tempfile.TemporaryDirectory() as root:
        if commit is not None:
            write(root, commit)
            for a in (['init', '-q'], ['add', '-A'], ['-c', 'user.name=t', '-c', 'user.email=t@t', 'commit', '-qm', 'x']):
                subprocess.run(['git', '-C', root, *a], check=True)
        write(root, tree)
        repo = os.path.join(root, 'app') if os.path.isdir(os.path.join(root, 'app')) else root
        args = [os.path.join(root, a[1:]) if a.startswith('@') else a for a in args]
        r = subprocess.run([sys.executable, TOOL, repo, *args], capture_output=True, text=True)
        out = r.stdout + r.stderr
        if r.returncode != code or text not in out:
            bad = 1
            print(f'FAIL  check-response: {name} (exit {r.returncode}): {out}')


def handler(line):
    return {'internal/handlers/a.go': f'package h\n{line}\n'}


def errors(*keys):
    return '{"common": {"errors": {%s}}}' % ', '.join(f'"{k}": "x"' for k in keys)


# which standard
expect('nothing said, no registry', 0, 'Response: classic', GO)
expect('nothing said, a registry', 0, 'Response: coded', CODED)
expect('AGENTS.md above the repo', 0, 'Response: coded', {'AGENTS.md': 'Response: coded   # x\n', **{'app/' + k: v for k, v in CODED.items()}})
expect('AGENTS.md says coded, code is classic', 1, 'the backend is classic', {'AGENTS.md': 'Response: coded\n', **GO})
expect('AGENTS.md says classic, code is coded', 1, 'the backend is coded', {'AGENTS.md': 'Response: classic\n', **CODED})
expect('a word that is no standard', 1, 'must be classic, coded or external', {'AGENTS.md': 'Response: numeric\n', **GO})
expect('bad argument', 2, 'Usage', GO, 'numeric')
# answers by hand
for line in ('return c.JSON(fiber.Map{"message": "deleted"})', '\t\t"code": "CONFLICT",', 'return fiber.NewError(409, "x")', 'return echo.NewHTTPError(409, "x")',
             'return echo.ErrForbidden', 'return fiber.ErrNotFound', 'return c.SendStatus(404)', 'return c.NoContent(http.StatusNotFound)',
             'return c.SendStatus(fiber.StatusUnauthorized)'):
    expect(f'by hand: {line}', 1, 'a.go:2', {**CODED, **handler(line)})
for line in ('return utils.FlatSuccessMessage(c, apperr.UserDeleted)', 'return c.NoContent(204)', 'return c.SendStatus(fiber.StatusNoContent)',
             'return c.SendStatus(fiber.StatusNotModified)', '// never fiber.NewError(409, "x")', 'zap.String("message", text)', 'Code string `json:"code"`',
             'body := map[string]any{"message": text} // response: payload of the SMS service'):
    expect(f'not by hand: {line}', 0, 'OK', {**CODED, **handler(line)})
expect('a reason is needed', 1, 'a.go:2', {**CODED, **handler('body := map[string]any{"message": text} // response:')})
expect('the helpers may', 0, 'OK', {**CODED, 'internal/utils/response.go': 'x("message": 1)\n'})
hand = handler('return c.JSON(fiber.Map{"message": "deleted"})')
expect('classic, old file', 0, 'OK', {}, commit={**GO, **hand})
expect('classic, new file', 1, 'a.go:2', hand, commit=GO)
expect('coded, old file', 1, 'a.go:2', {}, commit={**CODED, **hand})
# translations
expect('client, coded', 0, 'OK', {EN: errors('4090101'), LO: errors('4090101')}, 'coded')
expect('client, a classic key', 1, 'common.errors.CONFLICT is not a coded code', {EN: errors('CONFLICT', '4090101')}, 'coded')
expect('client, a coded key', 1, 'common.errors.4090101 is not a classic code', {EN: errors('4090101')}, 'classic')
expect('client, one language short', 1, 'lo.json: common.errors.4090102 is missing', {EN: errors('4090101', '4090102'), LO: errors('4090101')}, 'coded')
expect('client, a language without any', 1, 'lo.json: common.errors.4090101 is missing', {EN: errors('4090101'), LO: '{"common": {}}'}, 'coded')
expect('client, shows message', 1, 'a.tsx:1', {'src/a.tsx': 't(k, { defaultValue: error.message })\n'}, 'coded')
expect('client, classic may show message', 0, 'OK', {'src/a.tsx': 't(k, { defaultValue: error.message })\n'}, 'classic')
expect('Flutter map', 1, 'common.errors.CONFLICT is not a coded code', {'lib/lang/en.dart': "const en = {'common.errors.CONFLICT': 'x'};\n"}, 'coded')
backend = {'api/' + k: v for k, v in CODED.items()}
expect('a business code without a translation', 1, 'common.errors.4090101 has no translation', {**backend, 'app/' + EN: errors('4000301')}, 'coded', '@api')
expect('a standard code needs none', 0, 'OK', {**backend, 'app/' + EN: errors('4090101')}, 'coded', '@api')
expect('classic client of a coded backend', 1, 'the backend is coded', {**backend, 'app/' + EN: errors('CONFLICT')}, 'classic', '@api')
# an API of somebody else
hand = handler('return c.JSON(fiber.Map{"message": "x"})')
expect('external, their Go code is not checked', 0, 'Response: external', {'AGENTS.md': 'Response: external\n', **GO, **hand})
expect('external, but the backend is ours', 1, 'the backend is coded', {'AGENTS.md': 'Response: external\n', **CODED})
expect('external, codes of any form', 0, 'OK', {EN: errors('user_email_taken', '1001', '4091100'), LO: errors('user_email_taken', '1001', '4091100')}, 'external')
expect('external, one language short', 1, 'lo.json: common.errors.1001 is missing', {EN: errors('1001'), LO: errors()}, 'external')
print('check-response failed' if bad else f'OK: check-response ({total} cases)')
sys.exit(bad)
