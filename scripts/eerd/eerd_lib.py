"""Shared builder for the HarmoTrek EERD pages (draw.io).

Each page module calls the helpers below with CENTER coordinates (x, y) in
draw.io units, then `build.py` collects every page into eerd/eerd.drawio.

Notation (matches the legend in eerd/*.png):
    entity(...)              strong entity        weak=True  -> weak entity (double border)
                                                  ghost=True -> copy drawn on another page (grey dashed)
    rel(...)                 relationship         ident=True -> identifying relationship (double diamond)
    attr(...)                attribute            kind: normal | key | partial | multi | derived
    spec(...)                specialization circle  'd' disjoint, 'o' overlapping, 'U' category (union)
    line(a, b, ...)          connector            total=True -> double line (total participation)
                                                  card='N'   -> cardinality label next to `b`
                                                  card_a='1' -> cardinality label next to `a`
                                                  subset=True -> '∪' mark, opening toward `b` (the superclass side)
"""
import math
import xml.etree.ElementTree as ET

FONT = 'fontFamily=Helvetica;'
ENTITY = ('whiteSpace=wrap;html=1;align=center;fontStyle=1;fillColor=#ffe6cc;strokeColor=#d79b00;'
          + FONT)
WEAK = ENTITY + 'shape=ext;margin=4;double=1;'
GHOST = ('whiteSpace=wrap;html=1;align=center;fontStyle=1;fillColor=#f5f5f5;strokeColor=#666666;'
         'dashed=1;fontColor=#666666;' + FONT)
REL = ('shape=rhombus;perimeter=rhombusPerimeter;whiteSpace=wrap;html=1;align=center;'
       'fillColor=#d5e8d4;strokeColor=#82b366;' + FONT)
IDREL = REL + 'double=1;'
ATTR = ('ellipse;whiteSpace=wrap;html=1;align=center;fillColor=#dae8fc;strokeColor=#6c8ebf;' + FONT)
ATTR_KIND = {
    'normal': ATTR,
    'key': ATTR + 'fontStyle=4;',
    'partial': ATTR,  # value gets a dashed underline (html)
    'multi': ATTR + 'shape=doubleEllipse;margin=3;',
    'derived': ATTR + 'dashed=1;',
}
SPEC = ('ellipse;whiteSpace=wrap;html=1;aspect=fixed;fillColor=#ffffff;strokeColor=#000000;'
        'fontStyle=1;' + FONT)
EDGE = 'endArrow=none;startArrow=none;html=1;rounded=0;strokeColor=#000000;'
EDGE_TOTAL = 'shape=link;width=4;' + EDGE
LABEL = ('edgeLabel;html=1;align=center;verticalAlign=middle;resizable=0;points=[];fontStyle=1;'
         'labelBackgroundColor=none;' + FONT)
SUBSET = ('text;html=1;align=center;verticalAlign=middle;resizable=0;strokeColor=none;fillColor=none;'
          + FONT)
NOTE = ('shape=note;whiteSpace=wrap;html=1;size=14;align=left;verticalAlign=top;spacingLeft=8;'
        'spacingTop=4;fillColor=#fff2cc;strokeColor=#d6b656;' + FONT)
TITLE = ('text;html=1;align=left;verticalAlign=middle;strokeColor=none;fillColor=none;fontStyle=1;'
         + FONT)
TEXT = 'text;html=1;align=left;verticalAlign=middle;strokeColor=none;fillColor=none;whiteSpace=wrap;' + FONT


def esc(s):
    return (s.replace('&', '&amp;').replace('<', '&lt;').replace('>', '&gt;'))


class Page:
    def __init__(self, page_id, name, width=2400, height=1700):
        self.id, self.name, self.w, self.h = page_id, name, width, height
        self.cells = []          # (attrs dict, geometry dict, children list)
        self.geo = {}            # id -> (cx, cy, w, h)
        self._n = 0

    # ---------------------------------------------------------------- vertices
    def _vertex(self, cid, value, style, cx, cy, w, h, parent='1'):
        if cid in self.geo:
            raise ValueError(f'{self.name}: duplicate id {cid}')
        self.geo[cid] = (cx, cy, w, h)
        self.cells.append(({'id': cid, 'value': value, 'style': style, 'vertex': '1', 'parent': parent},
                           {'x': cx - w / 2, 'y': cy - h / 2, 'width': w, 'height': h}, None))
        return cid

    def entity(self, cid, label, x, y, w=180, h=56, weak=False, ghost=False, size=14):
        style = (GHOST if ghost else WEAK if weak else ENTITY) + f'fontSize={size};'
        return self._vertex(cid, esc(label), style, x, y, w, h)

    def rel(self, cid, label, x, y, w=120, h=64, ident=False, size=13):
        return self._vertex(cid, esc(label), (IDREL if ident else REL) + f'fontSize={size};', x, y, w, h)

    def attr(self, cid, label, x, y, kind='normal', w=None, h=32, size=12):
        if w is None:
            w = max(70, 8 * len(label) + 28)
        value = esc(label)
        if kind == 'partial':
            value = f'<span style="border-bottom:1px dashed #000;">{value}</span>'
        return self._vertex(cid, value, ATTR_KIND[kind] + f'fontSize={size};', x, y, w, h)

    def spec(self, cid, kind, x, y, d=36):
        return self._vertex(cid, kind, SPEC + 'fontSize=14;', x, y, d, d)

    def note(self, cid, lines, x, y, w, h, title='Ràng buộc', size=12):
        body = '<br>'.join(esc(l) for l in lines)
        value = (f'<b>{esc(title)}</b><br>' if title else '') + body
        self.cells.append(({'id': cid, 'value': value, 'style': NOTE + f'fontSize={size};',
                            'vertex': '1', 'parent': '1'},
                           {'x': x, 'y': y, 'width': w, 'height': h}, None))

    def title(self, text, x=20, y=20, size=22, w=1200):
        self.cells.append(({'id': 'title', 'value': esc(text), 'style': TITLE + f'fontSize={size};',
                            'vertex': '1', 'parent': '1'},
                           {'x': x, 'y': y, 'width': w, 'height': 40}, None))

    def text(self, cid, value, x, y, w, h, size=12):
        """Free text, top-left (x, y). `value` may contain html."""
        self.cells.append(({'id': cid, 'value': value, 'style': TEXT + f'fontSize={size};',
                            'vertex': '1', 'parent': '1'},
                           {'x': x, 'y': y, 'width': w, 'height': h}, None))

    # ------------------------------------------------------------------- edges
    def line(self, a, b, total=False, card=None, card_a=None, subset=False, points=None,
             label=None, label_pos=0.0, size=14):
        for c in (a, b):
            if c not in self.geo:
                raise ValueError(f'{self.name}: unknown cell {c} in line({a}, {b})')
        self._n += 1
        eid = f'e{self._n}'
        children = []
        if card:
            children.append((card, 0.75))
        if card_a:
            children.append((card_a, -0.75))
        if label:
            children.append((label, label_pos))
        self.cells.append(({'id': eid, 'value': '', 'style': EDGE_TOTAL if total else EDGE, 'edge': '1',
                            'parent': '1', 'source': a, 'target': b},
                           {'relative': '1', 'points': points or []},
                           [(f'{eid}l{i}', v, pos, size) for i, (v, pos) in enumerate(children)]))
        if subset:
            self._subset_mark(eid, a, b, points)
        return eid

    def _subset_mark(self, eid, a, b, points):
        # place the mark on the segment that touches b (the superclass / circle), opening toward b
        ax, ay = (points[-1] if points else self.geo[a][:2])
        bx, by = self.geo[b][:2]
        mx, my = (ax + bx) / 2, (ay + by) / 2
        rot = math.degrees(math.atan2(bx - ax, -(by - ay)))
        self.cells.append(({'id': f'{eid}u', 'value': '∪',
                            'style': SUBSET + f'fontSize=18;rotation={rot:.1f};',
                            'vertex': '1', 'parent': '1'},
                           {'x': mx - 12, 'y': my - 14, 'width': 24, 'height': 28}, None))

    # ------------------------------------------------------------------ legend
    def legend(self, x, y):
        """Ký hiệu block, top-left at (x, y); ~470 x 880."""
        self.text('lg_t', '<b>Ký hiệu</b>', x, y, 200, 24, size=16)
        rows = [
            ('ent', 'Thực thể mạnh'), ('weak', 'Thực thể yếu'),
            ('ghost', 'Thực thể có thuộc tính vẽ ở trang khác (bản sao)'),
            ('rel', 'Mối quan hệ'), ('idrel', 'Mối quan hệ xác định (của thực thể yếu)'),
            ('key', 'Thuộc tính khóa'), ('partial', 'Khóa riêng phần của thực thể yếu'),
            ('multi', 'Thuộc tính đa trị'), ('derived', 'Thuộc tính dẫn xuất'),
            ('d', 'Chuyên biệt hóa rời nhau (disjoint)'), ('o', 'Chuyên biệt hóa chồng lấp (overlapping)'),
            ('U', 'Kiểu hợp (category)'),
        ]
        cx = x + 95
        yy = y + 70
        for k, desc in rows:
            p = f'lg_{k}'
            if k == 'ent':
                self.entity(p, 'THỰC THỂ', cx, yy)
            elif k == 'weak':
                self.entity(p, 'THỰC THỂ YẾU', cx, yy, weak=True)
            elif k == 'ghost':
                self.entity(p, 'THỰC THỂ', cx, yy, ghost=True)
            elif k == 'rel':
                self.rel(p, 'quan hệ', cx, yy)
            elif k == 'idrel':
                self.rel(p, 'quan hệ', cx, yy, ident=True)
            elif k == 'key':
                self.attr(p, 'khóa', cx, yy, 'key', w=110)
            elif k == 'partial':
                self.attr(p, 'khóa_riêng', cx, yy, 'partial', w=110)
            elif k == 'multi':
                self.attr(p, 'đa trị', cx, yy, 'multi', w=110)
            elif k == 'derived':
                self.attr(p, 'dẫn xuất', cx, yy, 'derived', w=110)
            else:
                self.spec(p, k, cx, yy)
            self.text(p + '_d', esc(desc), x + 200, yy - 14, 290, 28)
            yy += 60
        # partial / total lines
        for k, total, desc in (('lp', False, 'Tham gia một phần (partial)'),
                               ('lt', True, 'Tham gia toàn phần (total)')):
            self._n += 1
            self.cells.append(({'id': f'lg_{k}', 'value': '', 'style': EDGE_TOTAL if total else EDGE,
                                'edge': '1', 'parent': '1'},
                               {'relative': '1', 'src': (x + 20, yy), 'tgt': (x + 170, yy)}, []))
            self.text(f'lg_{k}_d', esc(desc), x + 200, yy - 14, 290, 28)
            yy += 46
        self.cells.append(({'id': 'lg_u', 'value': '∪', 'style': SUBSET + 'fontSize=18;',
                            'vertex': '1', 'parent': '1'},
                           {'x': cx - 12, 'y': yy - 14, 'width': 24, 'height': 28}, None))
        self.text('lg_u_d', 'Hướng lớp con ⊂ lớp cha (miệng mở về lớp cha)', x + 200, yy - 14, 290, 28)
        yy += 46
        self.text('lg_card', '1, N, M: lượng số (cardinality) ghi sát thực thể tương ứng',
                  x, yy - 14, 470, 28)

    # --------------------------------------------------------------------- xml
    def to_xml(self):
        d = ET.Element('diagram', id=self.id, name=self.name)
        m = ET.SubElement(d, 'mxGraphModel', dx='1600', dy='900', grid='1', gridSize='10', guides='1',
                          tooltips='1', connect='1', arrows='1', fold='1', page='1', pageScale='1',
                          pageWidth=str(self.w), pageHeight=str(self.h), math='0', shadow='0')
        root = ET.SubElement(m, 'root')
        ET.SubElement(root, 'mxCell', id='0')
        ET.SubElement(root, 'mxCell', id='1', parent='0')
        for attrs, geo, children in self.cells:
            c = ET.SubElement(root, 'mxCell', **attrs)
            if attrs.get('edge'):
                g = ET.SubElement(c, 'mxGeometry', relative='1', **{'as': 'geometry'})
                if 'src' in geo:
                    ET.SubElement(g, 'mxPoint', x=str(geo['src'][0]), y=str(geo['src'][1]),
                                  **{'as': 'sourcePoint'})
                    ET.SubElement(g, 'mxPoint', x=str(geo['tgt'][0]), y=str(geo['tgt'][1]),
                                  **{'as': 'targetPoint'})
                if geo.get('points'):
                    arr = ET.SubElement(g, 'Array', **{'as': 'points'})
                    for px, py in geo['points']:
                        ET.SubElement(arr, 'mxPoint', x=str(px), y=str(py))
                for lid, val, pos, size in children:
                    lc = ET.SubElement(root, 'mxCell', id=lid, value=esc(val),
                                       style=LABEL + f'fontSize={size};', vertex='1', connectable='0',
                                       parent=attrs['id'])
                    lg = ET.SubElement(lc, 'mxGeometry', x=str(pos), relative='1', **{'as': 'geometry'})
                    ET.SubElement(lg, 'mxPoint', x='0', y='-10', **{'as': 'offset'})
            else:
                ET.SubElement(c, 'mxGeometry', **{k: f'{v:g}' if isinstance(v, (int, float)) else v
                                                  for k, v in geo.items()}, **{'as': 'geometry'})
        return d


def write(pages, path):
    mx = ET.Element('mxfile', host='app.diagrams.net', agent='HarmoTrek EERD generator', version='24.7.0')
    for p in pages:
        mx.append(p.to_xml())
    ET.indent(mx)
    with open(path, 'w', encoding='utf-8') as f:
        f.write('<?xml version="1.0" encoding="UTF-8"?>\n' + ET.tostring(mx, encoding='unicode') + '\n')
