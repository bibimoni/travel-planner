"""Render pages of eerd/eerd.drawio to PNG through the local draw.io MCP server.

Needs scripts/drawio-mcp/start.sh running and a connected editor (e.g. http://localhost:3000/ open).
Usage: python3 scripts/eerd/render.py [--src FILE] <out_dir> [page-name-substring ...]
Renders are serialized with a file lock, so several callers can share one editor.
"""
import base64
import fcntl
import json
import pathlib
import sys
import urllib.request
import xml.etree.ElementTree as ET

URL = 'http://localhost:3000/mcp'
SRC = pathlib.Path(__file__).resolve().parents[2] / 'eerd' / 'eerd.drawio'


def call(name, args):
    body = {'jsonrpc': '2.0', 'id': 1, 'method': 'tools/call', 'params': {'name': name, 'arguments': args}}
    req = urllib.request.Request(URL, json.dumps(body).encode(), {
        'Content-Type': 'application/json', 'Accept': 'application/json, text/event-stream'})
    raw = urllib.request.urlopen(req, timeout=300).read().decode()
    msg = next(json.loads(l[6:]) for l in raw.splitlines() if l.startswith('data: '))
    if 'error' in msg:
        raise RuntimeError(msg['error'])
    content = msg['result']['content']
    if msg['result'].get('isError'):
        raise RuntimeError(content)
    return content


def main():
    args = sys.argv[1:]
    src = SRC
    if '--src' in args:
        i = args.index('--src')
        src = pathlib.Path(args[i + 1])
        del args[i:i + 2]
    out = pathlib.Path(args[0])
    out.mkdir(parents=True, exist_ok=True)
    wanted = args[1:]
    lock = open('/tmp/eerd-render.lock', 'w')
    fcntl.flock(lock, fcntl.LOCK_EX)
    doc = json.loads(call('list-documents', {})[0]['text'])['result'][0]['id']
    tgt = {'target_document': {'id': doc}}
    for d in ET.parse(src).getroot():
        name = d.get('name')
        if wanted and not any(w in name for w in wanted):
            continue
        mx = ET.Element('mxfile')
        mx.append(d)
        call('import-diagram', {**tgt, 'target_page': {'index': 0}, 'format': 'xml', 'mode': 'replace',
                                'data': ET.tostring(mx, encoding='unicode')})
        res = call('export-diagram', {**tgt, 'target_page': {'index': 0}, 'format': 'png', 'scale': 1,
                                      'border': 10})
        data = None
        for c in res:
            if c.get('type') == 'image':
                data = c['data']
            elif c.get('type') == 'text':
                try:
                    j = json.loads(c['text'])
                    data = data or j.get('result', {}).get('data') or j.get('data')
                except (ValueError, AttributeError):
                    pass
        if not data:
            raise RuntimeError(f'no png in export result: {str(res)[:300]}')
        if data.startswith('data:'):
            data = data.split(',', 1)[1]
        f = out / f"{d.get('id')}.png"
        f.write_bytes(base64.b64decode(data))
        print('rendered', name, '->', f)


if __name__ == '__main__':
    main()
