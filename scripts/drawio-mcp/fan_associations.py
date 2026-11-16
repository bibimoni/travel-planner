"""Replace shared association buses with one line per association.

A bused association runs actor -> (bus, actor y) -> (bus, uc y) -> use case, so
every association of an actor shares the bus segment. This drops the first
bend: the line goes straight from the actor to its own bend (bus, uc y), then
on to the use case. Actors move away from the boundary so the fan opens up.

Usage: fan_assoc.py FILE PAGE... [--write]
"""
import sys, re, math, itertools
import xml.etree.ElementTree as ET

args = [a for a in sys.argv[1:] if not a.startswith('--')]
SRC, PAGES = args[0], args[1:]
tree = ET.parse(SRC)
root = tree.getroot()


def num(v):
    return float(v)


def fmt(v):
    return str(int(round(v)))


def style_get(style, key, default=None):
    m = re.search(r'(?:^|;)' + key + r'=([^;]*)', style or '')
    return float(m.group(1)) if m else default


def waypoints(edge):
    arr = edge.find('mxGeometry/Array')
    return [] if arr is None else list(arr)


def transform(d):
    cells = {c.get('id'): c for c in d.iter('mxCell')}
    sysc = cells['sys']
    sg = sysc.find('mxGeometry')
    sx, sw = num(sg.get('x')), num(sg.get('width'))
    actors = {i: c for i, c in cells.items() if 'umlActor' in (c.get('style') or '')}

    def geo(c):
        return c.find('mxGeometry')

    def acy(c):
        g = geo(c)
        return num(g.get('y')) + num(g.get('height')) / 2

    # Bused associations per actor: first two bends share x, first is at actor y.
    bused = {}
    for c in cells.values():
        if c.get('edge') != '1' or 'endArrow=none' not in (c.get('style') or ''):
            continue
        a = actors.get(c.get('source'))
        pts = waypoints(c)
        if a is None or len(pts) < 2:
            continue
        p0, p1 = pts[0], pts[1]
        if p0.get('x') == p1.get('x') and abs(num(p0.get('y')) - acy(a)) < 1:
            bused.setdefault(a.get('id'), []).append(c)
    if not bused:
        return 0

    left = {i for i in bused if num(geo(actors[i]).get('x')) < sx}
    right = set(bused) - left

    def need(ids, sign):
        """Shift that gives each fan a horizontal run of at least 0.35 x its span."""
        best = 0
        for i in ids:
            a = actors[i]
            ax = num(geo(a).get('x')) + (40 if sign < 0 else 0)
            for e in bused[i]:
                p1 = waypoints(e)[1]
                run = abs(num(p1.get('x')) - ax)
                span = abs(num(p1.get('y')) - acy(a))
                best = max(best, max(300, 0.35 * span) - run)
        return math.ceil(best / 10) * 10

    shift_l = need(left, -1)
    shift_r = need(right, +1)
    lax = min((num(geo(actors[i]).get('x')) for i in left), default=None)
    rax = min((num(geo(actors[i]).get('x')) for i in right), default=None)

    # Move everything right of the left actors by shift_l; then everything from
    # the right actors outward by shift_r more.
    for c in cells.values():
        g = geo(c)
        if g is None or c.get('parent') != '1':
            continue
        if c.get('vertex') == '1' and c.get('id') not in left:
            x = num(g.get('x'))
            if rax is not None and x >= rax:
                x += shift_r
            g.set('x', fmt(x + shift_l))
    for c in cells.values():
        if c.get('edge') != '1':
            continue
        for p in waypoints(c):
            x = num(p.get('x'))
            if lax is not None and x <= lax:
                continue                   # routes round the far left stay put
            if rax is not None and x >= rax:
                x += shift_r
            p.set('x', fmt(x + shift_l))

    # Drop the shared first bend.
    for i, edges in bused.items():
        for e in edges:
            arr = e.find('mxGeometry/Array')
            arr.remove(waypoints(e)[0])

    m = d.find('mxGraphModel')
    m.set('pageWidth', fmt(num(m.get('pageWidth')) + shift_l + shift_r))
    return shift_l, shift_r


# ---------------------------------------------------------------- checking
def polylines(d):
    cells = {c.get('id'): c for c in d.iter('mxCell')}

    def absbox(c):
        g = c.find('mxGeometry')
        x, y = num(g.get('x')), num(g.get('y'))
        if c.get('parent') not in ('1', None):
            px, py, _, _ = absbox(cells[c.get('parent')])
            x, y = x + px, y + py
        return x, y, num(g.get('width')), num(g.get('height'))

    def port(c, fx, fy, toward):
        x, y, w, h = absbox(c)
        if fx is None:
            # no constraint: centre, pulled to the outline toward the next point
            cx, cy = x + w / 2, y + h / 2
            tx, ty = toward
            dx, dy = tx - cx, ty - cy
            if 'ellipse' in (c.get('style') or '') and (dx or dy):
                t = 1 / math.sqrt((dx / (w / 2)) ** 2 + (dy / (h / 2)) ** 2)
                return cx + dx * t, cy + dy * t
            return cx, cy
        return x + fx * w, y + fy * h

    out = []
    for c in cells.values():
        if c.get('edge') != '1':
            continue
        s = c.get('style') or ''
        pts = [(num(p.get('x')), num(p.get('y'))) for p in waypoints(c)]
        src, tgt = cells[c.get('source')], cells[c.get('target')]
        sb, tb = absbox(src), absbox(tgt)
        first = pts[0] if pts else (tb[0] + tb[2] / 2, tb[1] + tb[3] / 2)
        last = pts[-1] if pts else (sb[0] + sb[2] / 2, sb[1] + sb[3] / 2)
        a = port(src, style_get(s, 'exitX'), style_get(s, 'exitY'), first)
        b = port(tgt, style_get(s, 'entryX'), style_get(s, 'entryY'), last)
        out.append((c.get('id'), c.get('source'), c.get('target'), [a] + pts + [b]))
    return out


def seg_issue(a, b):
    """'cross' for a proper crossing, 'overlap' for a shared collinear run."""
    (x1, y1), (x2, y2) = a
    (x3, y3), (x4, y4) = b
    den = (x1 - x2) * (y3 - y4) - (y1 - y2) * (x3 - x4)
    if abs(den) < 1e-9:
        if abs((x3 - x1) * (y2 - y1) - (y3 - y1) * (x2 - x1)) > 1e-6:
            return None
        if abs(x2 - x1) < 1e-9:
            lo, hi = sorted((y1, y2)); lo2, hi2 = sorted((y3, y4))
        else:
            lo, hi = sorted((x1, x2)); lo2, hi2 = sorted((x3, x4))
        return 'overlap' if min(hi, hi2) - max(lo, lo2) > 1 else None
    t = ((x1 - x3) * (y3 - y4) - (y1 - y3) * (x3 - x4)) / den
    u = -((x1 - x2) * (y1 - y3) - (y1 - y2) * (x1 - x3)) / den
    eps = 1e-3
    return 'cross' if eps < t < 1 - eps and eps < u < 1 - eps else None


def check(d):
    issues = []
    for (e1, s1, t1, p1), (e2, s2, t2, p2) in itertools.combinations(polylines(d), 2):
        for a in zip(p1, p1[1:]):
            for b in zip(p2, p2[1:]):
                k = seg_issue(a, b)
                if k:
                    issues.append((k, e1, s1, t1, e2, s2, t2))
    return issues


for d in root.iter('diagram'):
    if d.get('name') not in PAGES:
        continue
    res = transform(d)
    iss = check(d)
    print(f"{d.get('name')}: shift {res}; overlaps {sum(i[0]=='overlap' for i in iss)}, "
          f"crossings {sum(i[0]=='cross' for i in iss)}")
    for i in iss:
        print('   ', i)

if '--write' in sys.argv:
    tree.write(SRC, encoding='utf-8', xml_declaration=False)
    print('written')
