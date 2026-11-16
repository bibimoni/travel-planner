"""Write the activity diagrams to docs/UML/diagrams/activity.drawio.

Usage: python3 scripts/drawio-mcp/activity/gen_activity.py [output.drawio]

Each spec in specs.ALL becomes one page. The script checks that cell ids are
unique per page and that every edge points at an existing cell.
"""
import sys
import xml.etree.ElementTree as ET
from pathlib import Path

HERE = Path(__file__).resolve().parent
sys.path.insert(0, str(HERE))
import actgen  # noqa: E402
import specs  # noqa: E402

REPO = HERE.parents[2]
DEFAULT_OUT = REPO / 'docs' / 'UML' / 'diagrams' / 'activity.drawio'


def check(path):
    for d in ET.parse(path).getroot():
        ids = [c.get('id') for c in d.iter('mxCell')]
        dup = {i for i in ids if ids.count(i) > 1}
        assert not dup, f"{d.get('name')}: duplicate ids {dup}"
        for c in d.iter('mxCell'):
            if c.get('edge'):
                assert c.get('source') in ids and c.get('target') in ids, \
                    f"{d.get('name')}: dangling edge {c.get('id')}"
        print(f"{d.get('name')}: {len(ids)} cells ok")


def main():
    out = Path(sys.argv[1]) if len(sys.argv) > 1 else DEFAULT_OUT
    xml = actgen.mxfile([actgen.build(spec, pid) for pid, spec in specs.ALL])
    out.write_text(xml, encoding='utf-8')
    check(out)
    print('wrote', out)


if __name__ == '__main__':
    main()
