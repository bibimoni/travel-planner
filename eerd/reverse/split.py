"""Export DDL của database đang chạy rồi sinh 8 tệp DBML (dbdiagram.io) và 8 tệp Mermaid.

    python3 eerd/reverse/split.py      # cần harmotrek-postgres-1 đang chạy và Node.js

Vẽ lại hình trong báo cáo (theme mặc định, bố cục ELK; bản 12 đã bỏ -w nên ghim bản 11):

    cd eerd/reverse && for i in 1 2 3 4 5 6 7 8; do npx --yes -p @mermaid-js/mermaid-cli@11 mmdc \\
        -i trang-$i.mmd -o ../../report/Pictures/db/db-diagram-$i.png -t default -b white -w 2400 -s 4 & done; wait
"""
import pathlib
import re
import subprocess
import sys

HERE = pathlib.Path(__file__).resolve().parent
sys.path.insert(0, str(HERE.parent / 'mapping'))
from schema_model import pages, tables as design  # noqa: E402  (nhóm bảng theo trang)

SKIP = {'schema_migrations'}
EXTRA_PAGE = {'used_refresh_tokens': 1}


def run(*cmd):
    return subprocess.run(cmd, cwd=HERE, check=True, capture_output=True, text=True).stdout


ddl = run('docker', 'exec', 'harmotrek-postgres-1', 'pg_dump', '--schema-only', '--schema=public',
          '--no-owner', '--no-privileges', '-U', 'postgres', 'harmotrek')
# sql2dbml đổi "timestamp with time zone" thành "timestamp", nên viết tắt trước.
(HERE / 'schema.sql').write_text(ddl.replace('timestamp with time zone', 'timestamptz'), encoding='utf-8')
run('npx', '--yes', '-p', '@dbml/cli@11.1.0', 'sql2dbml', 'schema.sql', '--postgres', '-o', 'full.dbml')
full = (HERE / 'full.dbml').read_text(encoding='utf-8')

blocks = {m[2]: (m[1], m[0]) for m in re.finditer(r'^(Table|Enum) "(\w+)" \{.*?^\}', full, re.M | re.S)}
tables = {n: b for n, (kind, b) in blocks.items() if kind == 'Table' and n not in SKIP}
enums = {n: b for n, (kind, b) in blocks.items() if kind == 'Enum'}


def cols(s):
    return re.findall(r'"(\w+)"', s)


def pk_of(block):
    m = re.search(r'\(([^)]*)\) \[pk', block)
    if m:
        return [c.strip(' "') for c in m[1].split(',')]
    return re.findall(r'^  "(\w+)" .*\[pk', block, re.M)


def unique_sets(block):
    out = [set(pk_of(block))]
    out += [{c} for c in re.findall(r'^  "(\w+)" .*\[[^\]]*\bunique\b', block, re.M)]
    return out


# Ref "tên":"cha"."cột" <? "con"."cột" [tùy chọn]
SIDE = r'"(\w+)"\.(\([^)]*\)|"\w+")'
refs = []
for line in re.findall(r'^Ref .*$', full, re.M):
    m = re.match(rf'Ref "\w+":{SIDE} \??<\?? {SIDE}', line)
    if not m:
        sys.exit(f'không đọc được: {line}')
    refs.append((m[3], cols(m[4]), m[1], cols(m[2])))


def side(table, cc):
    return f'{table}.{cc[0]}' if len(cc) == 1 else f'{table}.({", ".join(cc)})'


def page_of(t):
    return EXTRA_PAGE.get(t) or design[t]['page']


missing = [t for t in tables if t not in design and t not in EXTRA_PAGE]
if missing:
    sys.exit(f'bảng chưa được xếp trang: {missing}')

def write_mermaid(p, title, own, others, rels):
    lines = ['---', f'title: Trang {p}. {title}', 'config:', '  layout: elk', '---', 'erDiagram']
    if p in (6, 7):  # hai trang này dễ đọc hơn khi xếp từ trái sang phải
        lines.append('  direction LR')
    for t in own + others:
        pk = pk_of(tables[t])
        fk = {c for r in refs if r[0] == t for c in r[1]}
        uk = {next(iter(u)) for u in unique_sets(tables[t])[1:]}
        lines.append(f'  {t} {{')
        for name, typ in re.findall(r'^  "(\w+)" ("[^"]+"|[^ \n]+)', tables[t], re.M):
            if t in others and name not in pk:
                continue
            keys = [k for k, on in (('PK', name in pk), ('FK', name in fk), ('UK', name in uk and name not in pk)) if on]
            typ = re.sub(r'\W+', '_', typ.replace('public.', '')).strip('_')
            lines.append(f'    {typ} {name} {",".join(keys)}'.rstrip())
        lines.append('  }')
    for child, cc, parent, pc in rels:
        card = '||--o|' if set(cc) in unique_sets(tables[child]) else '||--o{'
        lines.append(f'  {parent} {card} {child} : "{",".join(cc)}"')
    (HERE / f'trang-{p}.mmd').write_text('\n'.join(lines) + '\n', encoding='utf-8')


for p, title in sorted(pages.items()):
    own = [t for t in tables if page_of(t) == p]
    rels = [r for r in refs if r[0] in own]  # chỉ khóa ngoại đi ra, như mermaid.py
    others = sorted({r[2] for r in rels} - set(own))
    body = [tables[t] for t in own]
    for t in others:
        keep = pk_of(tables[t]) + [c for r in rels if r[2] == t for c in r[3]]
        lines = [l for l in tables[t].splitlines() if (m := re.match(r'  "(\w+)" ', l)) and m[1] in keep]
        pk = pk_of(tables[t])
        if len(pk) > 1:
            lines += ['', '  Indexes {', f'    ({", ".join(pk)}) [pk]', '  }']
        body.append('\n'.join([f'Table "{t}" [headercolor: #95a5a6] {{', *lines, '}']))
    used = [e for n, e in enums.items() if any(re.search(rf'^  "\w+" {n}\b', b, re.M) for b in body)]
    links = [f'Ref: {side(c, cc)} {"-" if set(cc) in unique_sets(tables[c]) else ">"} {side(parent, pc)}'
             for c, cc, parent, pc in rels]
    out = [f'// Trang {p}. {title}', *used, *body, '\n'.join(links)]
    (HERE / f'trang-{p}.dbml').write_text('\n\n'.join(out) + '\n', encoding='utf-8')
    write_mermaid(p, title, own, others, rels)
    print(f'trang-{p}.dbml: {len(own)} bảng, {len(others)} bảng ngoài trang, {len(rels)} khóa ngoại')

print(f'tổng: {len(tables)} bảng, {len(refs)} khóa ngoại')
