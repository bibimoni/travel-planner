"""Sinh sơ đồ quan hệ toàn bộ dạng draw.io, có bố cục, từ schema.dbml.

    python3 eerd/mapping/drawio.py             # ghi eerd/mapping/drawio/all.drawio

Bố cục: mỗi trang EERD là một vùng (trang 1–4 hàng trên, 5–8 hàng dưới), bảng xếp lưới trong vùng.
Khóa ngoại nối bảng con với bảng cha. Mỗi bảng gồm 2 ô: tiêu đề và một bảng HTML kiểu Mermaid (kiểu | tên | khóa), để XML gọn.
Khóa ngoại trong cùng trang: nét liền; sang trang khác: nét đứt màu xám.
"""
import math

from schema_model import HERE, fk_cols, pages, refs, tables

TABLE_W, HEADER_H, ROW_H = 250, 28, 20
COL_GAP, ROW_GAP = 90, 50          # khoảng cách giữa các bảng trong vùng (chừa chỗ cho đường nối)
PAD, TITLE_H = 30, 40              # lề trong vùng, chiều cao tiêu đề vùng
CLUSTER_GAP = 160
PAGE_ROWS = [[1, 2, 3, 4], [5, 6, 7, 8]]
FILL = {1: '#dae8fc', 2: '#d5e8d4', 3: '#fff2cc', 4: '#f8cecc', 5: '#e1d5e7', 6: '#ffe6cc', 7: '#f5f5f5', 8: '#d0e0e3'}
STROKE = {1: '#6c8ebf', 2: '#82b366', 3: '#d6b656', 4: '#b85450', 5: '#9673a6', 6: '#d79b00', 7: '#666666', 8: '#5b8a95'}

cells = []


def attr(v):
    # Thoát tối thiểu cho thuộc tính XML (giữ '>' nguyên để XML gọn hơn).
    return '"' + v.replace('&', '&amp;').replace('<', '&lt;').replace('"', '&quot;').replace('\n', '&#10;') + '"'


def vertex(id_, value, style, x, y, w, h, parent='1'):
    cells.append(f'<mxCell id={attr(id_)} value={attr(value)} style={attr(style)} vertex="1" parent={attr(parent)}>'
                 f'<mxGeometry x="{x}" y="{y}" width="{w}" height="{h}" as="geometry"/></mxCell>')


def table_h(t):
    return HEADER_H + ROW_H * len(tables[t]['cols'])


# 1) Kích thước lưới của từng vùng.
layout = {}   # page -> dict(tables, ncols, col_x, row_y, w, h)
for p in pages:
    own = [t for t, d in tables.items() if d['page'] == p]
    ncols = 4 if len(own) > 9 else 3 if len(own) > 4 else 2
    rows = [own[i:i + ncols] for i in range(0, len(own), ncols)]
    row_y, y = [], TITLE_H
    for r in rows:
        row_y.append(y)
        y += max(table_h(t) for t in r) + ROW_GAP
    w = PAD * 2 + ncols * TABLE_W + (ncols - 1) * COL_GAP
    layout[p] = dict(rows=rows, row_y=row_y, w=w, h=y - ROW_GAP + PAD)

# 2) Đặt vùng, bảng và dòng.
pos = {}      # table -> (x, y)
y0 = 0
for band in PAGE_ROWS:
    x0 = 0
    band_h = max(layout[p]['h'] for p in band)
    for p in band:
        L = layout[p]
        vertex(f'c{p}', f'Trang {p}. {pages[p]}',
               f'rounded=1;arcSize=2;dashed=1;fillColor=none;strokeColor={STROKE[p]};strokeWidth=2;'
               f'verticalAlign=top;align=left;spacingLeft=12;spacingTop=6;fontSize=18;fontStyle=1;',
               x0, y0, L['w'], band_h)
        for ri, row in enumerate(L['rows']):
            for ci, t in enumerate(row):
                pos[t] = (x0 + PAD + ci * (TABLE_W + COL_GAP), y0 + L['row_y'][ri])
        x0 += L['w'] + CLUSTER_GAP
    y0 += band_h + CLUSTER_GAP

tid = {t: f't{i}' for i, t in enumerate(tables)}   # id ngắn cho XML gọn
for t, d in tables.items():
    p = d['page']
    x, y = pos[t]
    # Kiểu bảng như Mermaid erDiagram: tiêu đề tím nhạt, mỗi cột một dòng "kiểu | tên | khóa".
    vertex(tid[t], t, f'swimlane;startSize={HEADER_H};collapsible=0;fontStyle=1;fillColor=#ECECFF;strokeColor=#9370DB;swimlaneFillColor=#fff;',
           x, y, TABLE_W, table_h(t))
    rows = []
    for col, typ in d['cols']:
        keys = [k for k, on in (('PK', col in d['pk']), ('FK', col in fk_cols.get(t, ())),
                                ('UK', col in d['unique'] and col not in d['pk'])) if on]
        rows.append(f'<tr><td>{typ}<td>{col}<td>{",".join(keys)}')  # HTML cho phép bỏ thẻ đóng td/tr
    html = ('<table border="1" cellpadding="2" style="border-collapse:collapse;width:100%;height:100%;border-color:#9370DB">'
            + ''.join(rows) + '</table>')
    vertex(f'{tid[t]}c', html, 'text;html=1;overflow=fill;fontSize=11;', 0, HEADER_H, TABLE_W, ROW_H * len(d['cols']), parent=tid[t])

# 3) Khóa ngoại.
for n, (child, cc, parent, pc, kind) in enumerate(refs):
    same = tables[child]['page'] == tables[parent]['page']
    style = (f'edgeStyle=orthogonalEdgeStyle;endArrow=ERmandOne;startArrow={"ERzeroToOne" if kind == "-" else "ERmany"};'
             + ('' if same else 'strokeColor=#B3B3B3;dashed=1;'))
    cells.append(f'<mxCell id="e{n}" style={attr(style)} edge="1" parent="1" '
                 f'source="{tid[child]}" target="{tid[parent]}"><mxGeometry relative="1" as="geometry"/></mxCell>')

xml = ('<mxfile><diagram id="quan-he-toan-bo" name="Quan hệ 0. Toàn bộ"><mxGraphModel grid="1" gridSize="10" '
       'page="0" math="0" shadow="0"><root><mxCell id="0"/><mxCell id="1" parent="0"/>'
       + ''.join(cells) + '</root></mxGraphModel></diagram></mxfile>\n')
out = HERE / 'drawio'
out.mkdir(exist_ok=True)
(out / 'all.drawio').write_text(xml, encoding='utf-8')
print(f'all.drawio: {len(tables)} bảng, {len(refs)} khóa ngoại, {len(cells)} ô, {len(xml) // 1024} KB')
