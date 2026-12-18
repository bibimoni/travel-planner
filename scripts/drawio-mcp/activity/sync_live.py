"""Push the activity diagrams into the draw.io editor served by drawio-mcp-server
(scripts/drawio-mcp/start.sh) and export PNGs for the report.

Usage:
  python3 scripts/drawio-mcp/activity/sync_live.py [PID ...]          # push (all if none given)
  python3 scripts/drawio-mcp/activity/sync_live.py --png [PID ...]    # also export PNGs

A page named like the spec (e.g. "Activity UC-07-0001") is cleared and refilled;
a missing page is created. Only pages named "Activity UC-…" are touched.

Two quirks of the editor are handled here:
  * import mode 'add' drops edge waypoints and re-parents edges to the lowest
    common lane, so waypoints are re-applied with edit-edge, relative to that lane;
  * export-diagram can time out on large pages, so each PNG is retried once.
"""
import json
import sys
import urllib.request
import xml.etree.ElementTree as ET
from pathlib import Path

HERE = Path(__file__).resolve().parent
sys.path.insert(0, str(HERE))
import actgen  # noqa: E402
import specs  # noqa: E402

URL = 'http://localhost:3000/mcp'
PNG_DIR = HERE.parents[2] / 'report' / 'Pictures' / 'activity'


def call(tool, args):
    body = {'jsonrpc': '2.0', 'id': 1, 'method': 'tools/call', 'params': {'name': tool, 'arguments': args}}
    req = urllib.request.Request(URL, json.dumps(body).encode(), {
        'content-type': 'application/json', 'accept': 'application/json, text/event-stream'})
    text = urllib.request.urlopen(req, timeout=180).read().decode()
    line = next(l for l in text.splitlines() if l.startswith('data: '))
    res = json.loads(line[6:])
    if 'error' in res:
        raise RuntimeError(res['error'])
    content = res['result']['content'][0].get('text', '')
    try:
        return json.loads(content)
    except json.JSONDecodeError:
        return content


def png_name(spec):
    uc = next(w for w in spec['name'].split() if w.startswith('UC-'))
    return 'activity-' + uc.lower() + '.png'   # activity-uc-07-0001.png (also for "… version-2")


def reapply_waypoints(doc, page, mine):
    live = call('list-paged-model', {'target_document': {'id': doc}, 'target_page': {'id': page},
                                     'page_size': 1000})['result']
    byid = {c['id']: c for c in live}

    def origin(cid):
        x = y = 0.0
        while cid in byid and byid[cid].get('geometry') and byid[cid].get('parent'):
            g = byid[cid]['geometry']
            x, y, cid = x + g['x'], y + g['y'], byid[cid]['parent']['id']
        return x, y

    key = lambda v, g: (v or '', round(float(g['x']), 1), round(float(g['y']), 1), round(float(g['width']), 1))
    live_v = {key(c.get('value'), c['geometry']): c['id'] for c in live if not c.get('edge') and c.get('geometry')}
    m2l = {}
    for c in mine.iter('mxCell'):
        g = c.find('mxGeometry')
        if c.get('vertex') and g is not None:
            m2l[c.get('id')] = live_v[key(c.get('value'), {k: g.get(k, 0) for k in ('x', 'y', 'width')})]
    live_e = {((c.get('source') or {}).get('id'), (c.get('target') or {}).get('id')): c
              for c in live if c.get('edge')}
    for c in mine.iter('mxCell'):
        pts = c.find('mxGeometry/Array')
        if not c.get('edge') or pts is None:
            continue
        e = live_e[(m2l[c.get('source')], m2l[c.get('target')])]
        ox, oy = origin(e['parent']['id'])
        call('edit-edge', {'target_document': {'id': doc}, 'target_page': {'id': page}, 'cell_id': e['id'],
                           'points': [{'x': float(p.get('x')) - ox, 'y': float(p.get('y')) - oy} for p in pts]})


def main():
    args = sys.argv[1:]
    want_png = '--png' in args
    pids = [a for a in args if a != '--png'] or [p for p, _ in specs.ALL]
    doc = call('list-documents', {})['result'][0]['id']
    pages = {p['name']: p['id'] for p in call('list-pages', {'target_document': {'id': doc}})['result']}
    for pid, spec in specs.ALL:
        if pid not in pids:
            continue
        diagram = actgen.build(spec, pid)
        xml = actgen.mxfile([diagram])
        page = pages.get(spec['name'])
        if page:
            assert spec['name'].startswith('Activity UC-'), spec['name']
            model = call('list-paged-model', {'target_document': {'id': doc}, 'target_page': {'id': page},
                                              'page_size': 1000})['result']
            for c in model:
                if (c.get('parent') or {}).get('id') == '1':
                    call('delete-cell-by-id', {'target_document': {'id': doc}, 'target_page': {'id': page},
                                               'cell_id': c['id']})
            call('import-diagram', {'target_document': {'id': doc}, 'target_page': {'id': page},
                                    'data': xml, 'format': 'xml', 'mode': 'add'})
            reapply_waypoints(doc, page, diagram)
        else:
            call('import-diagram', {'target_document': {'id': doc}, 'data': xml, 'format': 'xml',
                                    'mode': 'new-page'})
            page = {p['name']: p['id'] for p in call('list-pages', {'target_document': {'id': doc}})['result']}[spec['name']]
        print('synced', spec['name'])
        if want_png:
            PNG_DIR.mkdir(parents=True, exist_ok=True)
            out = PNG_DIR / png_name(spec)
            for attempt in range(2):
                try:
                    call('export-diagram', {'target_document': {'id': doc}, 'target_page': {'id': page},
                                            'format': 'png', 'scale': 1.5, 'border': 10, 'size': 'diagram',
                                            'output_path': str(out)})
                    print('  png ->', out)
                    break
                except Exception as exc:   # export can time out on large pages
                    if attempt:
                        print('  png FAILED:', exc)


if __name__ == '__main__':
    main()
