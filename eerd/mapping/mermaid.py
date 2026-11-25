"""Sinh sơ đồ Mermaid erDiagram từ schema.dbml, mỗi trang EERD một tệp.

    python3 eerd/mapping/mermaid.py            # ghi eerd/mapping/mermaid/trang-N.mmd và all.mmd

Bảng của trang khác mà trang này tham chiếu tới được vẽ dạng rút gọn (chỉ khóa chính).
"""
import pathlib
import re

from schema_model import HERE, fk_cols, pages, refs, tables

def mtype(t):
    return re.sub(r'[^A-Za-z0-9_]', '_', t).strip('_')


def entity(t, full=True):
    d = tables[t]
    out = [f'  {t} {{']
    for name, typ in d['cols']:
        keys = []
        if name in d['pk']:
            keys.append('PK')
        if name in fk_cols.get(t, ()):
            keys.append('FK')
        if name in d['unique'] and name not in d['pk']:
            keys.append('UK')
        if not full and not keys:
            continue
        if not full and 'PK' not in keys:
            continue
        out.append(f'    {mtype(typ)} {name}' + (f' {",".join(keys)}' if keys else ''))
    out.append('  }')
    return out


outdir = HERE / 'mermaid'
outdir.mkdir(exist_ok=True)
for p, title in sorted(pages.items()):
    own = [t for t, d in tables.items() if d['page'] == p]
    rels = [r for r in refs if r[0] in own]  # chỉ khóa ngoại đi ra; khóa ngoại đi vào nằm ở trang của bảng con
    others = sorted({x for r in rels for x in (r[0], r[2]) if x not in own})
    lines = ['---', f'title: Trang {p}. {title}', '---', 'erDiagram']
    for t in own:
        lines += entity(t)
    for t in others:
        lines += entity(t, full=False)
    for child, cc, parent, pc, kind in rels:
        card = '||--o|' if kind == '-' else '||--o{'
        lines.append(f'  {parent} {card} {child} : "{",".join(cc)}"')
    (outdir / f'trang-{p}.mmd').write_text('\n'.join(lines) + '\n', encoding='utf-8')
    print(f'trang-{p}.mmd: {len(own)} bảng, {len(others)} bảng ngoài trang, {len(rels)} khóa ngoại')

# Bản đầy đủ: mọi bảng và mọi khóa ngoại trong một sơ đồ.
lines = ['---', 'title: Lược đồ quan hệ HarmoTrek (toàn bộ)', '---', 'erDiagram']
for t in tables:
    lines += entity(t)
for child, cc, parent, pc, kind in refs:
    card = '||--o|' if kind == '-' else '||--o{'
    lines.append(f'  {parent} {card} {child} : "{",".join(cc)}"')
(outdir / 'all.mmd').write_text('\n'.join(lines) + '\n', encoding='utf-8')
print(f'all.mmd: {len(tables)} bảng, {len(refs)} khóa ngoại')
