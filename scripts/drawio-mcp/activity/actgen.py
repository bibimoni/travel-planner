"""Activity-diagram generator that mirrors the 7.x pages of the sample drawio.

Spec format (python dict, see specs.py):
  name, title, h (lane height) and either
    lanes = [(key, label, width), ...]                 e.g. A | Hệ thống HarmoTrek | Hệ thống AI
    or actor, wa, ws                                   two lanes: actor | Hệ thống HarmoTrek
  nodes: (id, kind, lane, cx, cy, w, label)            kind in act|start|end|dec|bar|guard|conn
         cx, cy are lane-local centre coordinates (the lane header is 23px tall);
         an action wider than w*1.3 on one line wraps to two lines.
  edges: {s, t, ex, ey, nx, ny, pts: [(lane, x, y), ...]}   ex/ey exit, nx/ny entry;
         pts are lane-local waypoints. Edges with pts are drawn without the auto-router.
The pool sits at (0, 0) so pool coordinates equal page coordinates.
"""
import xml.etree.ElementTree as ET

POOL_HEAD = 30
SYS = 'Hệ thống HarmoTrek'
AI = 'Hệ thống AI'
LANE_STYLE = 'swimlane;whiteSpace=wrap;html=1;fontSize=12;'
POOL_STYLE = 'swimlane;whiteSpace=wrap;html=1;fontSize=12;startSize=30;'
ACT = 'rounded=1;whiteSpace=wrap;html=1;fontSize=12;'
START = 'ellipse;fillColor=strokeColor;html=1;fontSize=12;'
END = 'ellipse;html=1;shape=endState;fillColor=#000000;strokeColor=light-dark(#000000,#FFFFFF);fontSize=12;'
DEC = 'rhombus;fontSize=12;'
BAR = 'html=1;points=[];perimeter=orthogonalPerimeter;fillColor=strokeColor;fontSize=12;'
GUARD = ('text;html=1;whiteSpace=wrap;strokeColor=none;fillColor=none;align=center;'
         'verticalAlign=middle;rounded=0;fontSize=12;')
EDGE = ('edgeStyle=orthogonalEdgeStyle;rounded=0;orthogonalLoop=1;jettySize=auto;html=1;fontSize=12;'
        'endArrow=open;endFill=0;endSize=8;')
# lightning-bolt interrupting edge (UML interruptible region): straight segments through zigzag points
ZAP = 'edgeStyle=none;rounded=0;html=1;fontSize=12;endArrow=open;endFill=0;endSize=8;'
ACCEPT = 'shape=mxgraph.sysml.accEvent;html=1;whiteSpace=wrap;fontSize=12;'
REGION = 'rounded=1;arcSize=4;dashed=1;fillColor=none;html=1;fontSize=12;'

CONN = 'ellipse;whiteSpace=wrap;html=1;fontSize=12;'

SIZES = {'start': (30, 30), 'end': (30, 30), 'dec': (30, 30), 'conn': (26, 26)}


def geom(parent, x, y, w, h):
    ET.SubElement(parent, 'mxGeometry', x=f'{x:g}', y=f'{y:g}', width=f'{w:g}', height=f'{h:g}',
                  **{'as': 'geometry'})


def build(spec, pid):
    h = spec['h']
    lanes = spec.get('lanes') or [('A', spec['actor'], spec['wa']), ('S', SYS, spec['ws'])]
    lane_x, x = {}, 0
    for key, _, w in lanes:
        lane_x[key] = x
        x += w
    total = x
    d = ET.Element('diagram', id=f'{pid}-page', name=spec['name'])
    m = ET.SubElement(d, 'mxGraphModel', grid='1', gridSize='10', guides='1', tooltips='1',
                      connect='1', arrows='1', fold='1', page='1', pageScale='1',
                      pageWidth='850', pageHeight='1100', math='0', shadow='0')
    root = ET.SubElement(m, 'root')
    ET.SubElement(root, 'mxCell', id='0')
    ET.SubElement(root, 'mxCell', id='1', parent='0')
    pool = ET.SubElement(root, 'mxCell', id=f'{pid}-pool', parent='1', vertex='1',
                         value=spec['title'], style=POOL_STYLE)
    geom(pool, 0, 0, total, h + POOL_HEAD)
    for key, label, w in lanes:
        c = ET.SubElement(root, 'mxCell', id=f'{pid}-lane{key}', parent=f'{pid}-pool',
                          vertex='1', value=label, style=LANE_STYLE)
        geom(c, lane_x[key], POOL_HEAD, w, h)

    # interruptible regions: (lane0, x0, y0, lane1, x1, y1) in lane-local coords, drawn under the nodes
    for k, (l0, x0, y0, l1, x1, y1) in enumerate(spec.get('regions', [])):
        c = ET.SubElement(root, 'mxCell', id=f'{pid}-region{k}', parent=f'{pid}-pool', vertex='1',
                          value='', style=REGION)
        geom(c, lane_x[l0] + x0, POOL_HEAD + y0, lane_x[l1] + x1 - lane_x[l0] - x0, y1 - y0)

    styles = {'act': ACT, 'start': START, 'end': END, 'dec': DEC, 'bar': BAR, 'guard': GUARD, 'conn': CONN,
              'accept': ACCEPT}
    for nid, kind, lane, cx, cy, w, label in spec['nodes']:
        if kind == 'accept':
            nw, nh = w, 40
        elif kind == 'act':
            one = len(label) * 6.4 + 26          # width needed to fit on one line
            nw = one if one <= w * 1.3 else max(w, len(label) * 3.4 + 30)
            nh = 40 if len(label) * 6.4 < 2 * (nw - 16) else 54
        elif kind == 'bar':
            nw, nh = w, 3
        elif kind == 'guard':
            nw, nh = w, 30 if len(label) * 6.5 < w else 44
        else:
            nw, nh = SIZES[kind]
        c = ET.SubElement(root, 'mxCell', id=f'{pid}-{nid}', parent=f'{pid}-lane{lane}',
                          vertex='1', value=label if kind in ('act', 'guard', 'conn', 'accept') else '',
                          style=styles[kind])
        geom(c, cx - nw / 2, cy - nh / 2, nw, nh)

    for i, e in enumerate(spec['edges']):
        # with explicit waypoints, skip the auto-router so drawio follows the points exactly
        st = EDGE if not e.get('pts') else EDGE.replace('edgeStyle=orthogonalEdgeStyle;', '')
        if e.get('zap'):
            st = ZAP
        if 'ex' in e:
            st += f"exitX={e['ex']};exitY={e['ey']};exitDx=0;exitDy=0;"
        if 'nx' in e:
            st += f"entryX={e['nx']};entryY={e['ny']};entryDx=0;entryDy=0;"
        if e.get('g'):   # guard as the edge's own label, placed near the edge's start (H-5)
            st += 'labelBackgroundColor=#ffffff;'
        c = ET.SubElement(root, 'mxCell', id=f'{pid}-edge{i}', parent=f'{pid}-pool', edge='1',
                          source=f"{pid}-{e['s']}", target=f"{pid}-{e['t']}", value=e.get('g', ''),
                          style=st)
        ga = {'relative': '1', 'as': 'geometry'}
        if e.get('g'):
            ga['x'] = f"{e.get('gx', -0.5):g}"
        g = ET.SubElement(c, 'mxGeometry', **ga)
        if e.get('g') and e.get('goff'):
            ET.SubElement(g, 'mxPoint', x=f"{e['goff'][0]:g}", y=f"{e['goff'][1]:g}", **{'as': 'offset'})
        if e.get('pts'):
            arr = ET.SubElement(g, 'Array', **{'as': 'points'})
            for lane, x, y in e['pts']:
                ET.SubElement(arr, 'mxPoint', x=f'{lane_x[lane] + x:g}', y=f'{POOL_HEAD + y:g}')
    return d


def mxfile(diagrams):
    f = ET.Element('mxfile', host='app.diagrams.net')
    for d in diagrams:
        f.append(d)
    ET.indent(f)
    return ET.tostring(f, encoding='unicode')
