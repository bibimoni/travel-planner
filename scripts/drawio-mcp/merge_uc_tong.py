"""Build the single-page 'UC tổng' from 'UC tổng (1/2)' and '(2/2)'.

Usage: merge_uc_tong.py FILE [--write]; then run fan_associations.py on the
page so each association gets its own line.

Three staggered columns inside one boundary. Khách du lịch on the left with
one bus; every other actor on the right with its own bus. UC-05-0007 appears
once: its includers from part 1 sit above it, those from part 2 below it.
"""
import sys, re, copy, math, itertools
import xml.etree.ElementTree as ET

SRC = sys.argv[1]
tree = ET.parse(SRC)
root = tree.getroot()
diagrams = list(root.iter('diagram'))
byname = {d.get('name'): d for d in diagrams}
p1, p2 = byname['UC tổng (1/2)'], byname['UC tổng (2/2)']
assert p1.get('name') == 'UC tổng (1/2)' and p2.get('name') == 'UC tổng (2/2)'


def cells(d):
    return {c.get('id'): c for c in d.iter('mxCell')}


c1, c2 = cells(p1), cells(p2)
ELL = {}
for cs in (c1, c2):
    for c in cs.values():
        if 'ellipse' in (c.get('style') or ''):
            ELL.setdefault(c.get('id'), c)
ELL_STYLE = c1['UC-01-0001'].get('style')
ACT_STYLE = c1['a-kdl'].get('style')
SYS_STYLE = c1['sys'].get('style')
ASSOC = 'endArrow=none;html=1;strokeColor=#344054;rounded=0;'
GEN = 'endArrow=block;endFill=0;endSize=12;html=1;strokeColor=#344054;rounded=0;'
DEP = ('dashed=1;endArrow=open;endFill=0;html=1;strokeColor=#344054;rounded=0;'
       'fontFamily=Arial;fontSize=19;labelBackgroundColor=#FFFFFF;')

# ------------------------------------------------------------------ layout
SX, SY = 400, 40                      # boundary origin
W, H = 320, 100                       # oval size
COLX = {'L': 50, 'M': 570, 'R': 1090}  # relative x of each column
ROW0 = {'L': 60, 'M': 128, 'R': 60}
STEP = 136

LEFT = ['UC-01-0005', 'UC-01-0007', 'UC-01-0008', 'UC-03-0001', 'UC-03-0003',
        'UC-03-0004', 'UC-04-0003', 'UC-05-0003', 'UC-05-0006', 'UC-05-0010',
        'UC-05-0012', 'UC-05-0014', 'UC-05-0015', 'UC-05-0016', 'UC-06-0002',
        'UC-07-0002', 'UC-07-0004', 'UC-07-0005', 'UC-08-0001', 'UC-08-0002',
        'UC-08-0005', 'UC-09-0001', 'UC-09-0003']
MID = ['UC-02-0001', 'UC-02-0002', 'UC-02-0003', 'UC-01-0006', 'UC-05-0013',
       'UC-07-0003', 'UC-05-0001', 'UC-05-0002', 'UC-05-0004', 'UC-05-0005',
       'UC-05-0017', 'UC-05-0018', 'UC-05-0011', 'UC-05-0009', 'UC-05-0008',
       'UC-05-0007', 'UC-06-0001', 'UC-06-0003', 'UC-06-0004', 'UC-07-0001',
       'UC-08-0003', 'UC-09-0004', 'UC-09-0005']
RIGHT = ['UC-01-0001', 'UC-01-0004', 'UC-01-0002', 'UC-01-0003',
         'UC-03-0002', 'UC-03-0005', 'UC-04-0002', 'UC-04-0004', 'UC-04-0001',
         'UC-03-0006', 'UC-03-0007', 'UC-07-0006', 'UC-08-0004', 'UC-08-0006',
         'UC-09-0002', 'UC-10-0001', 'UC-10-0002', 'UC-10-0003', 'UC-10-0004',
         'UC-10-0007', 'UC-10-0008', 'UC-10-0006', 'UC-10-0005']

POS = {}
for col, ids in (('L', LEFT), ('M', MID), ('R', RIGHT)):
    for i, u in enumerate(ids):
        POS[u] = (col, COLX[col], ROW0[col] + STEP * i)
assert len(POS) == len(LEFT) + len(MID) + len(RIGHT), 'duplicate placement'
missing = set(ELL) - set(POS)
assert not missing, missing


def box(u):
    _, x, y = POS[u]
    return SX + x, SY + y, W, H        # absolute


def cy(u):
    return box(u)[1] + H / 2


def ell_x(u, fy, side=1):
    """Absolute x of the oval outline at relative height fy."""
    x, y, w, h = box(u)
    return x + w / 2 + side * w / 2 * math.sqrt(max(0.0, 1 - (2 * fy - 1) ** 2))


def entry_x(fy):
    return round(0.5 + 0.5 * math.sqrt(max(0.0, 1 - (2 * fy - 1) ** 2)), 3)


# ------------------------------------------------------------------ relations
def assoc(cs):
    out = []
    for c in cs.values():
        if c.get('edge') and 'endArrow=none' in (c.get('style') or ''):
            out.append((cs[c.get('source')].get('value'), c.get('target')))
    return out


ASSOCS = sorted(set(assoc(c1) + assoc(c2)))
by_actor = {}
for a, u in ASSOCS:
    by_actor.setdefault(a, []).append(u)

# Sanity: left-column ovals only talk to Khách du lịch, right-column ones never do.
for a, u in ASSOCS:
    col = POS[u][0]
    if a == 'Khách du lịch':
        assert col in 'LM', (a, u)
    else:
        assert col in 'RM', (a, u)

ACTX_L, BUS_L = 220, 360
ACTX_R = 2140
# Bus x, and the oval entry height (fy) where two actors share an oval.
BUS = {'Khách': 2020, 'Google': 2060, 'Phó nhóm': 2020, 'Trưởng nhóm': 2020,
       'Quản trị viên': 2020, 'Siêu quản trị viên': 2020,
       'Quản trị hệ thống': 2020, 'Sentry': 2060}
SHARED_FY = {('Google', 'UC-01-0003'): 0.7, ('Sentry', 'UC-10-0005'): 0.7}
ACTOR_CY = {'Khách du lịch': 1646, 'Khách': 354, 'Google': 602,
            'Phó nhóm': 966, 'Trưởng nhóm': 1714, 'Quản trị viên': 2394,
            'Siêu quản trị viên': 2802, 'Quản trị hệ thống': 3074,
            'Sentry': 3250}
AID = {'Khách du lịch': 'a-kdl', 'Khách': 'a-kh', 'Google': 'a-gg',
       'Phó nhóm': 'a-pn', 'Trưởng nhóm': 'a-tn', 'Quản trị viên': 'a-qtv',
       'Siêu quản trị viên': 'a-sqtv', 'Quản trị hệ thống': 'a-qtht',
       'Sentry': 'a-sentry'}
assert set(by_actor) == set(AID), set(by_actor) ^ set(AID)

SYS_H = max(y for _, _, y in POS.values()) + H + 60
BOTTOM = SY + SYS_H + 60
PAGE_W, PAGE_H = 2430, BOTTOM + 80

# ------------------------------------------------------------------ build
out_root = ET.Element('root')
ET.SubElement(out_root, 'mxCell', id='0')
ET.SubElement(out_root, 'mxCell', id='1', parent='0')
sysc = ET.SubElement(out_root, 'mxCell', id='sys', value='HarmoTrek',
                     style=SYS_STYLE, vertex='1', parent='1')
ET.SubElement(sysc, 'mxGeometry', x=str(SX), y=str(SY), width='1580',
              height=str(SYS_H), **{'as': 'geometry'})

for u in LEFT + MID + RIGHT:
    src = ELL[u]
    c = ET.SubElement(out_root, 'mxCell', id=u, value=src.get('value'),
                      style=ELL_STYLE, vertex='1', parent='sys')
    _, x, y = POS[u]
    ET.SubElement(c, 'mxGeometry', x=str(x), y=str(y), width=str(W),
                  height=str(H), **{'as': 'geometry'})

for a, aid in AID.items():
    x = ACTX_L if a == 'Khách du lịch' else ACTX_R
    c = ET.SubElement(out_root, 'mxCell', id=aid, value=a, style=ACT_STYLE,
                      vertex='1', parent='1')
    ET.SubElement(c, 'mxGeometry', x=str(x), y=str(ACTOR_CY[a] - 40),
                  width='40', height='80', **{'as': 'geometry'})

SEGS = []   # (edge id, [(x, y), ...]) for the crossing check


def edge(eid, src, tgt, style, pts, value='', path=None):
    c = ET.SubElement(out_root, 'mxCell', id=eid, value=value, style=style,
                      edge='1', parent='1', source=src, target=tgt)
    g = ET.SubElement(c, 'mxGeometry', relative='1', **{'as': 'geometry'})
    if pts:
        arr = ET.SubElement(g, 'Array', **{'as': 'points'})
        for x, y in pts:
            ET.SubElement(arr, 'mxPoint', x=str(round(x)), y=str(round(y)))
    if path:
        SEGS.append((eid, src, tgt, path))


n = 0
for a, u in ASSOCS:
    n += 1
    ay = ACTOR_CY[a]
    if a == 'Khách du lịch':
        y = cy(u)
        st = ASSOC + 'exitX=1;exitY=0.5;entryX=0;entryY=0.5;'
        path = [(ACTX_L + 40, ay), (BUS_L, ay), (BUS_L, y), (box(u)[0], y)]
        edge(f'as{n}', AID[a], u, st, [(BUS_L, ay), (BUS_L, y)], path=path)
    else:
        fy = SHARED_FY.get((a, u), 0.5)
        y = box(u)[1] + fy * H
        bx = BUS[a]
        st = ASSOC + f'exitX=0;exitY=0.5;entryX={entry_x(fy)};entryY={fy};'
        path = [(ACTX_R, ay), (bx, ay), (bx, y), (ell_x(u, fy), y)]
        edge(f'as{n}', AID[a], u, st, [(bx, ay), (bx, y)], path=path)

# Actor generalizations, routed outside everything on the right.
pn, tn, kdl = ACTOR_CY['Phó nhóm'], ACTOR_CY['Trưởng nhóm'], ACTOR_CY['Khách du lịch']
edge('gen0', 'a-tn', 'a-pn', GEN + 'exitX=1;exitY=0.5;entryX=1;entryY=0.75;',
     [(2270, tn), (2270, pn + 20)],
     path=[(ACTX_R + 40, tn), (2270, tn), (2270, pn + 20), (ACTX_R + 40, pn + 20)])
edge('gen1', 'a-pn', 'a-kdl', GEN + 'exitX=1;exitY=0.25;entryX=0;entryY=0.5;',
     [(2340, pn - 20), (2340, BOTTOM), (90, BOTTOM), (90, kdl)],
     path=[(ACTX_R + 40, pn - 20), (2340, pn - 20), (2340, BOTTOM), (90, BOTTOM),
           (90, kdl), (ACTX_L, kdl)])

qtv, sqtv = ACTOR_CY['Quản trị viên'], ACTOR_CY['Siêu quản trị viên']
edge('gen2', 'a-sqtv', 'a-qtv', GEN + 'exitX=1;exitY=0.5;entryX=1;entryY=0.5;',
     [(2270, sqtv), (2270, qtv)],
     path=[(ACTX_R + 40, sqtv), (2270, sqtv), (2270, qtv), (ACTX_R + 40, qtv)])

# «extend» / «include» / use-case generalization.
d = 0


def dep(src, tgt, label, style, pts=(), path=None):
    global d
    edge(f'dep{d}', src, tgt, style, list(pts), value=label, path=path)
    d += 1


def stacked(src, tgt, label, up=True):
    """Vertical link between neighbours in one column."""
    sx, sy, _, _ = box(src)
    tx, ty, _, _ = box(tgt)
    if up:
        st = 'exitX=0.5;exitY=0;entryX=0.5;entryY=1;'
        path = [(sx + W / 2, sy), (tx + W / 2, ty + H)]
    else:
        st = 'exitX=0.5;exitY=1;entryX=0.5;entryY=0;'
        path = [(sx + W / 2, sy + H), (tx + W / 2, ty)]
    return st, path


st, path = stacked('UC-01-0004', 'UC-01-0002', '«extend»', up=False)
dep('UC-01-0004', 'UC-01-0002', '«extend»', DEP + st, path=path)
st, path = stacked('UC-01-0003', 'UC-01-0002', '', up=True)
dep('UC-01-0003', 'UC-01-0002', '', GEN + st, path=path)
y1, y2 = cy('UC-04-0001'), cy('UC-05-0002')
dep('UC-04-0001', 'UC-05-0002', '«extend»',
    DEP + 'exitX=0;exitY=0.5;entryX=1;entryY=0.5;',
    path=[(box('UC-04-0001')[0], y1), (box('UC-05-0002')[0] + W, y2)])


def bus_link(src, tgt, label, bx, fy):
    sy = cy(src)
    ty = box(tgt)[1] + fy * H
    st = (DEP + 'horizontal=0;'
          f'exitX=1;exitY=0.5;entryX={entry_x(fy)};entryY={fy};')
    path = [(box(src)[0] + W, sy), (bx, sy), (bx, ty), (ell_x(tgt, fy), ty)]
    dep(src, tgt, label, st, [(bx, sy), (bx, ty)], path=path)


# Extensions of UC-05-0004 sit below it: the innermost bus enters lowest.
for s, bx, fy in (('UC-05-0005', 1320, 0.75), ('UC-05-0017', 1360, 0.5),
                  ('UC-05-0018', 1400, 0.25)):
    bus_link(s, 'UC-05-0004', '«extend»', bx, fy)

# UC-05-0007: part-1 includers above it, part-2 includers below it.
for s, bx, fy in (('UC-05-0008', 1320, 0.1), ('UC-05-0009', 1360, 0.2),
                  ('UC-05-0011', 1400, 0.3)):
    bus_link(s, 'UC-05-0007', '«include»', bx, fy)
st, path = stacked('UC-06-0001', 'UC-05-0007', '', up=True)
dep('UC-06-0001', 'UC-05-0007', '«include»', DEP + st, path=path)
for s, bx, fy in (('UC-06-0003', 1320, 0.9), ('UC-06-0004', 1360, 0.8),
                  ('UC-07-0001', 1400, 0.7), ('UC-08-0003', 1440, 0.6)):
    bus_link(s, 'UC-05-0007', '«include»', bx, fy)

# Every relation of the two source pages is drawn, and nothing else.
def rels(cs):
    out = set()
    for c in cs.values():
        s = c.get('style') or ''
        if c.get('edge') and 'endArrow=none' not in s and c.get('source', '').startswith('UC'):
            out.add((c.get('source'), c.get('target'), 'gen' if 'block' in s else 'dep'))
    return out


want = rels(c1) | rels(c2)
got = set()
for c in out_root.iter('mxCell'):
    s = c.get('style') or ''
    if c.get('edge') and 'endArrow=none' not in s and c.get('source', '').startswith('UC'):
        got.add((c.get('source'), c.get('target'), 'gen' if 'block' in s else 'dep'))
assert want == got, (want ^ got)

# ------------------------------------------------------------------ crossings
def segs(path):
    return list(zip(path, path[1:]))


def cross(a, b):
    (x1, y1), (x2, y2) = a
    (x3, y3), (x4, y4) = b
    den = (x1 - x2) * (y3 - y4) - (y1 - y2) * (x3 - x4)
    if abs(den) < 1e-9:
        # collinear overlap?
        if abs((x3 - x1) * (y2 - y1) - (y3 - y1) * (x2 - x1)) > 1e-6:
            return False
        if x1 == x2:
            lo, hi = sorted((y1, y2)); lo2, hi2 = sorted((y3, y4))
        else:
            lo, hi = sorted((x1, x2)); lo2, hi2 = sorted((x3, x4))
        return min(hi, hi2) - max(lo, lo2) > 1
    t = ((x1 - x3) * (y3 - y4) - (y1 - y3) * (x3 - x4)) / den
    u = -((x1 - x2) * (y1 - y3) - (y1 - y2) * (x1 - x3)) / den
    return 1e-6 < t < 1 - 1e-6 and 1e-6 < u < 1 - 1e-6


bad = []
for (e1, s1, t1, p1_), (e2, s2, t2, p2_) in itertools.combinations(SEGS, 2):
    for a in segs(p1_):
        for b in segs(p2_):
            if cross(a, b):
                if s1 == s2 and s1.startswith('a-'):
                    continue          # one actor's own bus
                bad.append((e1, s1, t1, e2, s2, t2))
for b in bad:
    print('CROSS', b)
print('crossings:', len(bad))

# Lines through ovals they do not belong to.
def hits_oval(seg, u):
    x, y, w, h = box(u)
    (x1, y1), (x2, y2) = seg
    for i in range(1, 60):
        t = i / 60
        px, py = x1 + (x2 - x1) * t, y1 + (y2 - y1) * t
        if ((px - x - w / 2) / (w / 2)) ** 2 + ((py - y - h / 2) / (h / 2)) ** 2 < 0.98:
            return True
    return False


over = []
for eid, s, t, path in SEGS:
    for seg in segs(path):
        for u in POS:
            if u in (s, t):
                continue
            if hits_oval(seg, u):
                over.append((eid, s, t, u))
for o in over:
    print('THROUGH OVAL', o)

# ------------------------------------------------------------------ write
new = ET.Element('diagram', name='UC tổng', id='uc-tong-merged')
model = copy.deepcopy(p1.find('mxGraphModel'))
model.set('pageWidth', str(PAGE_W))
model.set('pageHeight', str(PAGE_H))
for ch in list(model):
    model.remove(ch)
model.append(out_root)
new.append(model)
for old in list(root.iter('diagram')):
    if old.get('name') == 'UC tổng':
        root.remove(old)
root.insert(0, new)
root.set('pages', str(len(list(root.iter('diagram')))))
if '--write' in sys.argv:
    tree.write(SRC, encoding='utf-8', xml_declaration=False)
    print('written')
