"""Sync one page from the live draw.io export into the repo copy."""
import sys
import xml.etree.ElementTree as ET

UC_STYLE = ('ellipse;whiteSpace=wrap;html=1;fillColor=#1ba1e2;strokeColor=#006EAF;fontColor=#ffffff;'
            'fontFamily=Arial;fontSize=18;')
ACT_STYLE = ('shape=umlActor;verticalLabelPosition=bottom;verticalAlign=top;html=1;outlineConnect=0;'
             'fillColor=none;strokeColor=#344054;fontFamily=Arial;fontSize=18;labelWidth=170;whiteSpace=wrap;')
ASSOC = ('html=1;endArrow=none;startArrow=none;strokeColor=#344054;strokeWidth=1.2;'
         'entryX=0;entryY=0.5;exitX=1;exitY=0.5;')
BOUNDARY = ('rounded=0;fillColor=#fff2cc;strokeColor=#d6b656;verticalAlign=top;'
            'fontFamily=Arial;fontSize=20;container=1;whiteSpace=wrap;html=1;')


def build_page(page_id, name, ucs, actors, assocs):
    new = ET.Element('diagram', id=page_id, name=name)
    m = ET.SubElement(new, 'mxGraphModel', dx='1033', dy='817', grid='1', gridSize='10',
                      guides='1', tooltips='1', connect='1', arrows='1', fold='1', page='1',
                      pageScale='1', pageWidth='650', pageHeight='622', math='0', shadow='0')
    root = ET.SubElement(m, 'root')
    ET.SubElement(root, 'mxCell', id='0')
    ET.SubElement(root, 'mxCell', id='1', parent='0')
    b = ET.SubElement(root, 'mxCell', id='sys', parent='1', vertex='1',
                      value='HarmoTrek', style=BOUNDARY)
    ET.SubElement(b, 'mxGeometry', x='250', y='20', width='360', height='582',
                  **{'as': 'geometry'})
    for cid, label, y in ucs:
        c = ET.SubElement(root, 'mxCell', id=cid, parent='sys', vertex='1',
                          value=label, style=UC_STYLE)
        ET.SubElement(c, 'mxGeometry', x='50', y=str(y), width='260', height='96',
                      **{'as': 'geometry'})
    for aid, label, x, y in actors:
        a = ET.SubElement(root, 'mxCell', id=aid, parent='1', vertex='1',
                          value=label, style=ACT_STYLE)
        ET.SubElement(a, 'mxGeometry', x=x, y=y, width='40', height='80',
                      **{'as': 'geometry'})
    for i, (s, t) in enumerate(assocs, start=1):
        e = ET.SubElement(root, 'mxCell', id=f'as{i}', edge='1', parent='1',
                          source=s, target=t, value='', style=ASSOC)
        ET.SubElement(e, 'mxGeometry', relative='1', **{'as': 'geometry'})
    return new


def replace_page(path, page_id, new):
    tree = ET.parse(path)
    root = tree.getroot()
    for i, d in enumerate(list(root)):
        if d.tag == 'diagram' and d.get('id') == page_id:
            root[i] = new           # replace in the parent, not a copy of the child list
            ET.indent(root)
            open(path, 'w', encoding='utf-8').write(
                '<?xml version="1.0" encoding="UTF-8"?>\n' + ET.tostring(root, encoding='unicode'))
            return True
    return False


if __name__ == '__main__':
    page = build_page(
        'K25qL1s3XZxy9-E1fNga',
        'UC-02 — Hồ sơ và thanh toán (UC-02-0001–UC-02-0004)',
        [('c01', 'UC-02-0001\nThiết lập hồ sơ sở thích ban đầu', 56),
         ('c02', 'UC-02-0002\nChỉnh sửa thông tin profile', 186),
         ('c03', 'UC-02-0003\nCập nhật hồ sơ sở thích dùng chung', 316),
         ('c04', 'UC-02-0004\nThiết lập thanh toán', 446)],
        [('a-0', 'Khách du lịch', '70', '360'), ('a-1', 'Link', '1050', '474')],
        [('a-0', 'c01'), ('a-0', 'c02'), ('a-0', 'c03'), ('a-0', 'c04'), ('a-1', 'c04')])
    ok = replace_page('docs/UML/diagrams/usecasedacn.drawio', 'K25qL1s3XZxy9-E1fNga', page)
    print('synced' if ok else 'page not found')
