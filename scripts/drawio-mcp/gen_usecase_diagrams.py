"""Generate use-case family diagrams (draw.io XML) in the repo's established style.

Layout rules (docs/UML/diagrams/manifest.json): actors left of the boundary,
associations leave the actor's right midpoint and meet the use case's left
point, «extend»/«include» are dashed with an open arrowhead.
"""
import json, sys
from xml.sax.saxutils import quoteattr

UC_STYLE = ("ellipse;html=1;align=center;verticalAlign=middle;fillColor=#D9EAF7;strokeColor=#1F4E79;"
            "strokeWidth=1.5;fontFamily=Arial;fontSize=18;whiteSpace=wrap;")
REF_STYLE = ("ellipse;html=1;align=center;verticalAlign=middle;fillColor=#FFFFFF;strokeColor=#1F4E79;"
             "strokeWidth=1.5;dashed=1;dashPattern=6 4;fontFamily=Arial;fontSize=18;whiteSpace=wrap;")
ACTOR_STYLE = ("shape=umlActor;html=1;verticalAlign=top;outlineConnect=0;fontFamily=Arial;strokeColor=#344054;"
               "strokeWidth=1.5;fillColor=none;fontSize=18;labelWidth=170;whiteSpace=wrap;labelPosition=center;"
               "align=center;verticalLabelPosition=bottom;")
BOUNDARY_STYLE = ("html=1;whiteSpace=wrap;rounded=0;container=1;verticalAlign=top;align=center;spacingTop=6;"
                  "fillColor=#FFFFFF;strokeColor=#333333;strokeWidth=1.5;fontFamily=Arial;fontStyle=1;fontSize=20;")
ASSOC_STYLE = ("html=1;endArrow=none;startArrow=none;strokeColor=#344054;strokeWidth=1.2;"
               "entryX=0;entryY=0.5;exitX=1;exitY=0.5;")
GEN_STYLE = ("html=1;endArrow=block;endFill=0;endSize=16;startArrow=none;strokeColor=#344054;strokeWidth=1.2;"
             "exitX=0;exitY=0.5;entryX=0;entryY={ey};")
DEP_STYLE = ("html=1;dashed=1;dashPattern=5 5;startArrow=none;strokeColor=#344054;strokeWidth=1.2;fontFamily=Arial;"
             "fontColor=#333333;labelBackgroundColor=#FFFFFF;endArrow=open;endSize=12;fontSize=15;"
             "exitX=1;exitY=0.5;entryX=1;entryY=0.5;")

BX, BY = 250, 20          # boundary origin
UCX, UCH, GAP = 50, 96, 34  # use-case x (relative), height, vertical gap
TOP = 56                  # first row offset inside the boundary


def esc(s):
    return quoteattr(s.replace("\n", "&#10;")).replace("&amp;#10;", "&#10;")


def build(spec):
    ucw = spec.get("uc_width", 320)
    has_dep = bool(spec.get("dependencies"))
    bw = ucw + 2 * UCX + (70 if has_dep else 0)
    rows = spec["use_cases"]
    bh = TOP + len(rows) * (UCH + GAP) + 6
    row_y = lambda i: TOP + i * (UCH + GAP)          # relative to boundary
    abs_cy = lambda r: BY + row_y(0) + r * (UCH + GAP) + UCH / 2  # r may be fractional

    cells = ['<mxCell id="0"/>', '<mxCell id="1" parent="0"/>',
             f'<mxCell id="sys" parent="1" style="{BOUNDARY_STYLE}" value="Ứng dụng lập lịch trình du lịch" vertex="1">'
             f'<mxGeometry x="{BX}" y="{BY}" width="{bw}" height="{bh}" as="geometry"/></mxCell>']
    for i, uc in enumerate(rows):
        style = REF_STYLE if uc.get("ref") else UC_STYLE
        cells.append(f'<mxCell id={esc(uc["id"])} parent="sys" style="{style}" value={esc(uc["label"])} vertex="1">'
                     f'<mxGeometry x="{UCX}" y="{row_y(i)}" width="{ucw}" height="{UCH}" as="geometry"/></mxCell>')
    for a in spec["actors"]:
        x = a.get("x", 110)
        cy = abs_cy(a["row"])
        cells.append(f'<mxCell id={esc(a["id"])} parent="1" style="{ACTOR_STYLE}" value={esc(a["label"])} vertex="1">'
                     f'<mxGeometry x="{x}" y="{cy - 40:.0f}" width="40" height="80" as="geometry"/></mxCell>')
    n = 0
    for a in spec["actors"]:
        for t in a["uses"]:
            n += 1
            cells.append(f'<mxCell id="as{n}" edge="1" parent="1" source={esc(a["id"])} target={esc(t)} '
                         f'style="{ASSOC_STYLE}" value=""><mxGeometry relative="1" as="geometry"/></mxCell>')
    for k, g in enumerate(spec.get("generalizations", [])):
        src = next(a for a in spec["actors"] if a["id"] == g["from"])
        dst = next(a for a in spec["actors"] if a["id"] == g["to"])
        gx = g.get("gutter", 25 + 20 * k)
        sy, ty = abs_cy(src["row"]), abs_cy(dst["row"]) + (g.get("ey", 0.5) - 0.5) * 80
        cells.append(f'<mxCell id="gen{k}" edge="1" parent="1" source={esc(g["from"])} target={esc(g["to"])} '
                     f'style="{GEN_STYLE.format(ey=g.get("ey", 0.5))}" value=""><mxGeometry relative="1" as="geometry">'
                     f'<Array as="points"><mxPoint x="{gx}" y="{sy:.0f}"/><mxPoint x="{gx}" y="{ty:.0f}"/></Array>'
                     f'</mxGeometry></mxCell>')
    ids = [u["id"] for u in rows]
    gx = BX + UCX + ucw + 40
    for k, d in enumerate(spec.get("dependencies", [])):
        ys, yt = abs_cy(ids.index(d["from"])), abs_cy(ids.index(d["to"]))
        cells.append(f'<mxCell id="dep{k}" edge="1" parent="1" source={esc(d["from"])} target={esc(d["to"])} '
                     f'style="{DEP_STYLE}" value={esc("«" + d["kind"] + "»")}>'
                     f'<mxGeometry relative="1" as="geometry"><Array as="points"><mxPoint x="{gx}" y="{ys:.0f}"/>'
                     f'<mxPoint x="{gx}" y="{yt:.0f}"/></Array></mxGeometry></mxCell>')
    pw, ph = BX + bw + 40, BY + bh + 20
    model = (f'<mxGraphModel dx="934" dy="750" grid="1" gridSize="10" guides="1" tooltips="1" connect="1" arrows="1" '
             f'fold="1" page="1" pageScale="1" pageWidth="{pw}" pageHeight="{ph}" math="0" shadow="0"><root>'
             + "".join(cells) + "</root></mxGraphModel>")
    return model


def page(spec):
    return f'<diagram id={esc(spec["page_id"])} name={esc(spec["page_name"])}>{build(spec)}</diagram>'


def mxfile(spec):
    return f'<mxfile host="app.diagrams.net" pages="1">{page(spec)}</mxfile>'


if __name__ == "__main__":
    specs = json.load(open(sys.argv[1]))
    out = sys.argv[2]
    for fam, spec in specs.items():
        open(f"{out}/{fam}.drawio", "w").write(mxfile(spec))
        print("wrote", fam)
