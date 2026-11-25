"""Đọc schema.dbml thành pages, tables, refs, fk_cols. Dùng chung cho mermaid.py và drawio.py."""
import pathlib
import re

HERE = pathlib.Path(__file__).resolve().parent
src = (HERE / 'schema.dbml').read_text(encoding='utf-8')

pages = {}        # page no -> title
tables = {}       # name -> dict(page, cols=[(name, type, flags)], pk=set())
refs = []         # (child_table, child_cols, parent_table, parent_cols, kind)  kind: '>' many-to-one, '-' one-to-one

page = None
cur = None
in_block = None
for raw in src.splitlines():
    line = raw.strip()
    m = re.match(r'// ─+ Trang (\d+): (.+?) ─+', line)
    if m:
        page = int(m.group(1))
        pages[page] = m.group(2)
        continue
    m = re.match(r'Table (\w+)', line)
    if m:
        cur = m.group(1)
        tables[cur] = dict(page=page, cols=[], pk=set(), unique=set())
        continue
    if cur is None:
        m = re.match(r'Ref: (\w+)\.\(([^)]+)\) ([<>-]) (\w+)\.\(([^)]+)\)', line)
        if m:
            cc = [c.strip() for c in m.group(2).split(',')]
            pc = [c.strip() for c in m.group(5).split(',')]
            refs.append((m.group(1), cc, m.group(4), pc, m.group(3)))
        continue
    if line == '}':
        if in_block:
            in_block = None
        else:
            cur = None
        continue
    if line in ('indexes {', 'checks {'):
        in_block = line.split()[0]
        continue
    if in_block == 'indexes':
        m = re.match(r'\(([^)]+)\) \[pk\]', line)
        if m:
            tables[cur]['pk'] |= {c.strip() for c in m.group(1).split(',')}
        continue
    if in_block or not line or line.startswith('//'):
        continue
    m = re.match(r'(\w+) ([\w(),]+)(?: \[(.*)\])?$', line)
    if not m:
        continue
    name, typ, settings = m.group(1), m.group(2), m.group(3) or ''
    if re.search(r'\bpk\b', settings):
        tables[cur]['pk'].add(name)
    if re.search(r'\bunique\b', settings):
        tables[cur]['unique'].add(name)
    r = re.search(r'ref: ([>-]) (\w+)\.(\w+)', settings)
    if r:
        refs.append((cur, [name], r.group(2), [r.group(3)], r.group(1)))
    tables[cur]['cols'].append((name, typ))

fk_cols = {}
for child, cc, parent, pc, kind in refs:
    fk_cols.setdefault(child, set()).update(cc)

