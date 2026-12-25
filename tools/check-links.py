#!/usr/bin/env python3
"""Every .md file named in a skill or an agent file exists. Usage: check-links.py (from anywhere). Exit 1 on a dead link.

Checked: a path that holds references/ or assets/, a markdown link to a local .md, and, inside references/, a bare
`name.md` in backticks. A path is looked up from the file's folder, its skill, and every skill named in backticks in
the same paragraph (`backend-standard` `references/echo-v5.md`)."""
import pathlib, re, sys

root = pathlib.Path(__file__).resolve().parent.parent
skills = {p.name: p for p in (root / 'skills').iterdir() if p.is_dir()}
# files of the user's project that the skills talk about, not files of this plugin
project = re.compile(r'^(AGENTS|CLAUDE|README|SKILL|CHANGELOG|CONTRIBUTING|DESIGN|design-system|NN-.*|\d\d-.*|plan-.*|progress.*|vN)\.md$')
dead = []
for f in sorted([*root.glob('skills/**/*.md'), *root.glob('agents-src/*.md'), *root.glob('agent-refs/*.md')]):
    rel = f.relative_to(root)
    skill = skills.get(rel.parts[1]) if rel.parts[0] == 'skills' else None
    line = 1
    for para in re.split(r'(\n\s*\n)', f.read_text(encoding='utf-8')):
        named = [skills[n] for n in re.findall(r'`?([a-z][a-z0-9-]+)`?', para) if n in skills]
        refs = {(m.start(), m.group(1)) for m in re.finditer(r'(?<![\w/<>*.-])((?:[\w.-]+/)*(?:references|assets)/[\w./-]+\.md)\b', para)}
        refs |= {(m.start(), m.group(1)) for m in re.finditer(r'\]\((?!https?:)([^)#\s]+\.md)', para)}
        if 'references' in rel.parts:
            refs |= {(m.start(), m.group(1)) for m in re.finditer(r'`((?:\.\./)?(?:[\w-]+/)?[\w-]+(?:\.[\w-]+)*\.md)`', para)}
        for pos, ref in sorted(refs):
            if project.match(ref.split('/')[-1]):
                continue
            bases = [f.parent, root, root / 'skills'] + ([skill, skill / 'references'] if skill else []) + named + [n / 'references' for n in named]
            if not any((b / ref).exists() for b in bases):
                dead.append(f'{rel}:{line + para[:pos].count(chr(10))}: {ref}')
        line += para.count('\n')
print('\n'.join(dead) if dead else 'OK: every .md link resolves')
sys.exit(bool(dead))
