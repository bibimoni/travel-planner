"""Generate use-case family diagrams (draw.io XML) in the repo's established style.

Layout rules (docs/UML/diagrams/manifest.json): actors left of the boundary,
associations leave the actor's right midpoint and meet the use case's left
point, «extend»/«include» are dashed with an open arrowhead.
"""
import itertools, json, sys
from pathlib import Path

sys.path.insert(0, str(Path(__file__).resolve().parents[1] / "uc-check"))
from check_uc_consistency import ACTOR_CHAIN  # noqa: E402

# The overview draws the hierarchy on its right-hand actors; a page that shows
# this whole chain right of the boundary uses these pairs, in this order.
RIGHT_CHAIN = [("Khách du lịch", "Phó nhóm"), ("Phó nhóm", "Trưởng nhóm")]
from xml.sax.saxutils import quoteattr

UC_STYLE = ("ellipse;whiteSpace=wrap;html=1;fillColor=#1ba1e2;strokeColor=#006EAF;fontColor=#ffffff;"
            "fontFamily=Arial;fontSize=18;")
# A use case borrowed from another family keeps the ordinary use-case style:
# the contract gives referenced use cases no special notation.
REF_STYLE = UC_STYLE
ACTOR_STYLE = ("shape=umlActor;verticalLabelPosition=bottom;verticalAlign=top;html=1;outlineConnect=0;"
               "fillColor=none;strokeColor=#344054;fontFamily=Arial;fontSize=18;labelWidth=170;whiteSpace=wrap;")
BOUNDARY_STYLE = ("rounded=0;fillColor=#fff2cc;strokeColor=#d6b656;verticalAlign=top;"
                  "fontFamily=Arial;fontSize=20;container=1;whiteSpace=wrap;html=1;")
ASSOC_STYLE = ("html=1;endArrow=none;startArrow=none;strokeColor=#344054;strokeWidth=1.2;"
               "entryX=0;entryY=0.5;exitX=1;exitY=0.5;")
GEN_STYLE = ("endArrow=block;endFill=0;endSize=16;html=1;strokeColor=#344054;"
             "exitX=0;exitY=0.5;entryX=0;entryY={ey};")
DEP_STYLE = ("dashed=1;dashPattern=5 5;endArrow=open;endFill=0;html=1;strokeColor=#344054;"
             "fontFamily=Arial;fontSize=15;fontColor=#333333;labelBackgroundColor=#FFFFFF;"
             "exitX=1;exitY=0.5;entryX=1;entryY=0.5;")

BX, BY = 360, 20          # boundary origin
UCX, UCH, GAP = 50, 84, 30  # use-case x (relative), height, vertical gap
LANE = 70                 # horizontal room per include/extend lane

# Inventory shorthand to the guillemet label the contract requires.
LABELS = {"inc": "include", "ext": "extend"}
TOP = 56                  # first row offset inside the boundary

DEP_FMT = ("dashed=1;dashPattern=5 5;endArrow=open;endFill=0;html=1;strokeColor=#344054;"
           "fontFamily=Arial;fontSize=15;fontColor=#333333;labelBackgroundColor=#FFFFFF;"
           "exitX={sx:.3f};exitY={sy:.3f};entryX={tx:.3f};entryY={ty:.3f};")
# A use-case generalization: solid, hollow triangle at the parent, no label.
GENUC_FMT = ("endArrow=block;endFill=0;endSize=16;html=1;strokeColor=#344054;"
             "exitX={sx:.3f};exitY={sy:.3f};entryX={tx:.3f};entryY={ty:.3f};")
RIGHT_ASSOC = ("html=1;endArrow=none;startArrow=none;strokeColor=#344054;strokeWidth=1.2;"
               "entryX=1;entryY=0.5;exitX=0;exitY=0.5;")
# A two-column page draws actor lines as rounded right angles: a diagonal
# across the page cuts through column 1's ovals, a rounded elbow goes round.
# curved=1 keeps the waypoints but rounds the corners (rounded=1 alone is
# ignored for edges without an orthogonal router).
CURVE_ASSOC_L = ("html=1;endArrow=none;startArrow=none;strokeColor=#344054;strokeWidth=1.2;"
                 "curved=1;rounded=1;exitX=1;exitY=0.5;entryX=0;entryY=0.5;")
CURVE_ASSOC_R = ("html=1;endArrow=none;startArrow=none;strokeColor=#344054;strokeWidth=1.2;"
                 "curved=1;rounded=1;exitX=0;exitY=0.5;entryX=1;entryY=0.5;")
# An association that must cross a whole column to reach a second column's
# left point: routed orthogonally above or below the column, never through it.
WIDE_ASSOC = ("html=1;endArrow=none;startArrow=none;strokeColor=#344054;strokeWidth=1.2;"
              "edgeStyle=orthogonalEdgeStyle;exitX=1;exitY=0.5;entryX=0;entryY=0.5;")


def esc(s):
    return quoteattr(s.replace("\n", "&#10;")).replace("&amp;#10;", "&#10;")


def _ellipse_x(fy):
    """Right-hand perimeter x fraction of an ellipse at height fraction fy."""
    return 0.5 + 0.5 * (1 - (2 * fy - 1) ** 2) ** 0.5


_ORDERED = [False]


def _lanes(deps, index):
    """Give each dependency a lane so spans that overlap never share one.

    With spec["ordered"] the lane goes by the dependency list's own order, which
    a family can set so the tightest spans are assigned first."""
    order = (list(range(len(deps))) if _ORDERED[0] else
             sorted(range(len(deps)), key=lambda k: abs(index[deps[k]["from"]] - index[deps[k]["to"]])))
    taken, lanes = [], {}
    for k in order:
        lo, hi = sorted((index[deps[k]["from"]], index[deps[k]["to"]]))
        lane = 0
        while any(ln == lane and not (hi < l or lo > h) for (l, h, ln) in taken):
            lane += 1
        taken.append((lo, hi, lane))
        lanes[k] = lane
    return lanes


def _slots(deps, index, busy=()):
    """Spread the ends meeting at one oval over its right-hand side."""
    ends = {}
    for k, d in enumerate(deps):
        ends.setdefault(d["from"], []).append((index[d["to"]], k, "s"))
        ends.setdefault(d["to"], []).append((index[d["from"]], k, "t"))
    out = {}
    for uc, items in ends.items():
        # Ordered pages spread the ends the way their other ends stack down
        # the page, so a far target never has to cut back across a near one.
        items.sort(key=(lambda t: (t[0], t[1])) if _ORDERED[0] else None)
        n = len(items)
        for i, (_, k, role) in enumerate(items):
            lo, hi = (0.12, 0.36) if uc in busy else (0.25, 0.75)
            out[(k, role)] = (lo + hi) / 2 if n == 1 else lo + (hi - lo) * i / (n - 1)
    return out


def order_use_cases(ucs):
    """Rows for one family, every include/extend source next to its base.

    The ovals are walked as blocks: starting from the family's first oval, the
    chain of bases it extends is pulled in, then each base is followed by the
    ovals extending it (directly above it in family order) and by the ovals
    including it (below it). A block therefore spans only the rules it needs,
    and the actor fans shrink with it. Ovals outside any relationship keep
    their family order. Only used for ordered pages.
    """
    by_id = {u.id: u for u in ucs}
    refs = {u.id: [] for u in ucs}
    for u in ucs:
        for kind, t in u.relations:
            if t in by_id and t != u.id:
                refs[t].append((u.id, kind))
    placed, blocks = set(), []
    for u in ucs:
        if u.id in placed:
            continue
        # the base chain this oval belongs to: follow its relationship targets
        root = u.id
        chain = {u.id}
        while True:
            nxt = [t for k, t in by_id[root].relations if t in by_id and t not in chain]
            if not nxt:
                break
            root = nxt[0]
            chain.add(root)
        members, queue = {root}, [root]
        while queue:
            cur = queue.pop()
            for src, _ in refs[cur]:
                if src not in members and src not in placed:
                    members.add(src)
                    queue.append(src)
        if not (members & {u.id}):
            members.add(u.id)
        placed |= members
        out, queue = [by_id[root]], [root]
        while queue:
            cur = queue.pop(0)
            for src, kind in refs[cur]:
                if src not in members or src in {x.id for x in out}:
                    continue
                if kind == "ext":
                    out.insert([x.id for x in out].index(cur), by_id[src])
                else:
                    out.append(by_id[src])
                queue.append(src)
        for m in sorted(members, key=lambda s: s):
            if m not in {x.id for x in out}:
                out.append(by_id[m])
        blocks.append(out)
    order = [u for b in blocks for u in b]
    got = {u.id for u in order}
    return order + [u for u in ucs if u.id not in got]


def _ax(a):
    """An actor's x: a fixed column (bx, x) or a bare offset from the page."""
    x = a.get("x", 110)
    return x[1] if isinstance(x, tuple) else x


def _place_actors(actors, abs_cy, targets, bx):
    """Pick each actor's x so no association line crosses another actor.

    Fixed-column actors (the overview) keep their column; only the free ones
    are searched."""
    import itertools
    prim = [a for a in actors if _ax(a) < bx and not a.get("fx")]
    rows = {a["id"]: abs_cy(a["row"]) for a in actors}
    best, best_cost = {}, None
    for combo in itertools.product([110, 190, 270], repeat=len(prim)):
        xs = {a["id"]: x for a, x in zip(prim, combo)}
        cost = 0
        for a in prim:
            x0, y0 = xs[a["id"]] + 40, rows[a["id"]]
            for t in a["uses"]:
                x1, y1 = bx + UCX, targets[t]
                for o in prim:
                    ox, oy = xs[o["id"]], rows[o["id"]]
                    # another actor: figure and label; this actor: its label only
                    top = oy + 42 if o is a else oy - 45
                    for i in range(1, 41):
                        px = x0 + (x1 - x0) * i / 40
                        py = y0 + (y1 - y0) * i / 40
                        if ox - 60 <= px <= ox + 100 and top <= py <= oy + 75:
                            cost += 10
                            break
        # actors of the same row band must not overlap each other
        for a, b in itertools.combinations(prim, 2):
            if abs(rows[a["id"]] - rows[b["id"]]) < 120 and abs(xs[a["id"]] - xs[b["id"]]) < 110:
                cost += 100
        cost += sum(abs(xs[a["id"]] - 120) for a in prim) / 400
        if best_cost is None or cost < best_cost:
            best, best_cost = xs, cost
    return best


def _right_chain(cells, spec, by_label, pairs, bw, abs_cy):
    """Draw the hierarchy between the right-hand actors, two gutters."""
    nlines = max((len(a["uses"]) for a in by_label.values()), default=0) + 1
    gx1 = BX + bw + 24 * (nlines + 1) + 26
    gx2 = gx1 + 26
    for k, (child, parent) in enumerate(pairs):
        c, p = by_label[child], by_label[parent]
        gx = gx1 if k == 0 else gx2
        sy = abs_cy(c["row"]) - 40 + 0.75 * 80
        ty = abs_cy(p["row"]) - 40 + 0.2 * 80
        cells.append(f'<mxCell id="gen{k}" edge="1" parent="1" source={esc(c["id"])} target={esc(p["id"])} '
                     f'style="{GENUC_FMT.format(sx=0, sy=0.75, tx=0, ty=0.2)}" value="">'
                     f'<mxGeometry relative="1" as="geometry"><Array as="points">'
                     f'<mxPoint x="{gx}" y="{sy:.0f}"/><mxPoint x="{gx}" y="{ty:.0f}"/></Array></mxGeometry></mxCell>')


def build_fixed(spec):
    """Actors whose x and row the caller sets; no solving.

    The overview hands in exact columns: left actors at bx+x, right actors at
    bx+x, each with the row its rule chose. Used only by build_overview_page.
    """
    ucw = spec.get("uc_width", 320)
    rows, deps = spec["use_cases"], spec.get("dependencies", [])
    pitch = UCH + GAP
    bw = ucw + 2 * UCX + 10
    bh = TOP + len(rows) * pitch + 6
    abs_cy = lambda r: BY + TOP + r * pitch + UCH / 2
    cells = ['<mxCell id="0"/>', '<mxCell id="1" parent="0"/>',
             f'<mxCell id="sys" parent="1" style="{BOUNDARY_STYLE}" value="HarmoTrek" vertex="1">'
             f'<mxGeometry x="{BX}" y="{BY}" width="{bw}" height="{bh}" as="geometry"/></mxCell>']
    for i, uc in enumerate(rows):
        cells.append(f'<mxCell id={esc(uc["id"])} parent="sys" style="{UC_STYLE}" value={esc(uc["label"])} vertex="1">'
                     f'<mxGeometry x="{UCX}" y="{TOP + i * pitch}" width="{ucw}" height="{UCH}" as="geometry"/></mxCell>')
    for a in spec["actors"]:
        x = BX + a["x"]
        cy = abs_cy(a["row"])
        cells.append(f'<mxCell id={esc(a["id"])} parent="1" style="{ACTOR_STYLE}" value={esc(a["label"])} vertex="1">'
                     f'<mxGeometry x="{x}" y="{cy - 40:.0f}" width="40" height="80" as="geometry"/></mxCell>')
    for k, g in enumerate(spec.get("gens", [])):
        c, p = g["child"], g["parent"]
        cy_c, cy_p = abs_cy(c["row"]), abs_cy(p["row"])
        if bool(c.get("right")) == bool(p.get("right")):
            # same side of the boundary: a short direct line
            pts, fmt = [], GENUC_FMT.format(sx=0, sy=0.5, tx=1, ty=0.5) if c["x"] > p["x"] \
                else GENUC_FMT.format(sx=1, sy=0.5, tx=0, ty=0.5)
        else:
            # across the boundary: out to the far side, under the page, back
            # up on the far side of the parent, never through an oval
            far = BX + bw + 300
            under = BY + bh + 24 + 14 * k
            left = BX + min(a["x"] for a in spec["actors"]) - 50 - 14 * k
            pts = [(far, cy_c), (far, under), (left, under), (left, cy_p)]
            fmt = GENUC_FMT.format(sx=1, sy=0.5, tx=0, ty=0.5)
        path = "".join(f'<mxPoint x="{x:.0f}" y="{y:.0f}"/>' for x, y in pts)
        cells.append(f'<mxCell id="gen{k}" edge="1" parent="1" source={esc(c["id"])} target={esc(p["id"])} '
                     f'style="{fmt}" value="">'
                     f'<mxGeometry relative="1" as="geometry"><Array as="points">{path}</Array></mxGeometry></mxCell>')
    n = 0
    for a in spec["actors"]:
        for t in a["uses"]:
            n += 1
            st = RIGHT_ASSOC if a.get("right") else ASSOC_STYLE
            cells.append(f'<mxCell id="as{n}" edge="1" parent="1" source={esc(a["id"])} target={esc(t)} '
                         f'style="{st}" value=""><mxGeometry relative="1" as="geometry"/></mxCell>')
    pw, ph = BX + bw + 260, BY + bh + 20
    return (f'<mxGraphModel dx="934" dy="750" grid="1" gridSize="10" guides="1" tooltips="1" connect="1" arrows="1" '
            f'fold="1" page="1" pageScale="1" pageWidth="{pw}" pageHeight="{ph}" math="0" shadow="0"><root>'
            + "".join(cells) + "</root></mxGraphModel>")


def _two_columns(rows, deps):
    """Split the ovals into two columns without breaking a link.

    The ovals are grouped by their include/extend neighbourhood (connected
    components); components are packed into the first column in order until
    about half the ovals fit, the rest go to the second, and the order inside
    each column is the organised order. Every link therefore stays inside its
    column, and no oval is drawn twice.
    """
    ids = [u["id"] for u in rows]
    parent = {i: i for i in ids}

    def find(x):
        while parent[x] != x:
            parent[x] = parent[parent[x]]
            x = parent[x]
        return x

    for d in deps:
        a, b = find(d["from"]), find(d["to"])
        if a != b:
            parent[a] = b
    groups = {}
    for u in rows:                       # insertion order = organised order
        groups.setdefault(find(u["id"]), []).append(u)
    half = len(rows) / 2
    left, right, taken = [], [], 0
    for g in groups.values():
        if taken == 0 or taken + len(g) <= half + 1 and len(left) + len(g) < half:
            left.extend(g)
            taken += len(g)
        else:
            right.extend(g)
    if not right:                        # one component only: cut in the middle
        return rows[: (len(rows) + 1) // 2], rows[(len(rows) + 1) // 2:]
    return left, right


def _actor_sides(spec, pos, abs_cy, x_of, ucw):
    """Which side of the boundary each free actor stands on: "L" or "R".

    The boundary is the one place an actor may not cross, but the actors
    themselves need not all stand on its left. A page whose only two roles
    touch disjoint ovals draws one role's fan straight through the other
    figure when both stand left; standing the second one on the right lets
    both fans stay clear of everything. Two free actors sharing ovals (a
    Khách du lịch who also closes polls) still split: the busier one takes the
    left, the other the right, so no oval loses a line.
    """
    # Ordered pages fix their actor rows, not their sides: every actor there
    # is still free to move across the boundary.
    free = [a for a in spec["actors"] if not a.get("side_fixed")]
    if len(free) < 2:
        return {a["id"]: "L" for a in spec["actors"]}
    if any(set(a["uses"]) & set(b["uses"]) for a, b in itertools.combinations(free, 2)):
        busy = max(free, key=lambda a: len(a["uses"]))["id"]
        return {a["id"]: ("L" if a["id"] == busy else "R") for a in spec["actors"]}

    free = [dict(a, targets=[(t, pos[t][1]) for t in a["uses"]]) for a in free]
    # Left actors stand at BX - 130; a right-hand actor's figure is checked at
    # the far end of the page, so a stand-in x on each side is enough here.
    xs = {a["id"]: BX - 130 for a in free}

    def segment(a, t, side):
        y = abs_cy(pos[t][1])
        ax = (4000 if side == "R" else BX - 130 + 40)
        return (ax, abs_cy(a["row"]), x_of[t] + (ucw if side == "R" else 0), y)

    def hits(p, q):
        (x1, y1, x2, y2), (x3, y3, x4, y4) = p, q
        d = (x2 - x1) * (y4 - y3) - (y2 - y1) * (x4 - x3)
        if not d:
            return False
        ua = ((x3 - x1) * (y4 - y3) - (y3 - y1) * (x4 - x3)) / d
        ub = ((x3 - x1) * (y2 - y1) - (y3 - y1) * (x2 - x1)) / d
        return 0 < ua < 1 and 0 < ub < 1

    best, best_cost = None, None
    for combo in itertools.product("LR", repeat=len(free)):
        side = {a["id"]: s for a, s in zip(free, combo)}
        segs = {a["id"]: [segment(a, t, side[a["id"]]) for t in a["uses"]] for a in free}
        cost = 0
        for a in free:
            for sg in segs[a["id"]]:
                for o in free:
                    if o is a:
                        continue
                    ox, oy = xs[o["id"]], abs_cy(o["row"])
                    if any(ox - 20 <= sg[0] + (sg[2] - sg[0]) * k / 20 <= ox + 60
                           and oy - 12 <= sg[1] + (sg[3] - sg[1]) * k / 20 <= oy + 12
                           for k in range(1, 21)):
                        cost += 100
        for a, b in itertools.combinations(free, 2):
            cost += 10 * sum(hits(p, q) for p in segs[a["id"]] for q in segs[b["id"]])
        if best_cost is None or cost < best_cost:
            best, best_cost = side, cost
    return {a["id"]: best.get(a["id"], "L") for a in spec["actors"]}


def _target_rows(actor):
    """The (use case, placed row) pairs an actor touches, for the side search."""
    return actor.get("targets") or [(t, None) for t in actor["uses"]]


def build_two_column(spec):
    """One boundary, two columns of ovals, lanes right of each column.

    The layout for a family too tall for one column: the oval order (already
    organised by include/extend blocks) is cut in two, each half is stacked in
    its own column, and each column's include/extend links run in lanes on its
    right. Every actor stands left of the boundary at the height of the ovals
    it touches in the first column and points at each column in turn.
    """
    ucw = spec.get("uc_width", 240)
    cols = _two_columns(spec["use_cases"], spec.get("dependencies", []))
    pitch = UCH + GAP
    col2_ids = {u["id"] for u in cols[1]} if len(cols) > 1 else set()
    n_col2 = sum(1 for a in spec["actors"] for t in a["uses"] if t in col2_ids)
    top_room = 24 + 10 * n_col2
    bottom_room = 24 + 10 * n_col2
    by0 = BY + top_room
    rows0 = max(len(c) for c in cols)
    bh = TOP + rows0 * pitch + 6
    abs_cy = lambda r: by0 + TOP + r * pitch + UCH / 2
    row_y = lambda i: TOP + i * pitch

    def column_lanes(col):
        ids = [u["id"] for u in col]
        index = {u: i for i, u in enumerate(ids)}
        deps = [d for d in spec.get("dependencies", []) if d["from"] in index and d["to"] in index]
        deps.sort(key=lambda d: abs(index[d["from"]] - index[d["to"]]))
        return deps, _lanes(deps, index) if deps else {}, index

    layout = [column_lanes(c) for c in cols]
    widths = [ucw + 2 * UCX + ((max(l.values()) + 1) * LANE + 10 if l else 0) for _, l, _ in layout]
    CHANNEL = 12
    bx0 = BX + CHANNEL * (1 + sum(len(a["uses"]) for a in spec["actors"])) + 30
    bx = [bx0]
    for w in widths[:-1]:
        bx.append(bx[-1] + w)
    # Room between the columns for the buses that carry an actor on the far
    # side to the near column's ovals.
    COLUMN_GAP = 180
    for k in range(1, len(bx)):
        bx[k] += COLUMN_GAP * k
    bw = sum(widths) + COLUMN_GAP * (len(bx) - 1)

    cells = ['<mxCell id="0"/>', '<mxCell id="1" parent="0"/>',
             f'<mxCell id="sys" parent="1" style="{BOUNDARY_STYLE}" value="HarmoTrek" vertex="1">'
             f'<mxGeometry x="{bx0}" y="{by0}" width="{bw}" height="{bh}" as="geometry"/></mxCell>']
    pos = {}
    for c, col in enumerate(cols):
        for i, uc in enumerate(col):
            pos[uc["id"]] = (c, i)
            cells.append(f'<mxCell id={esc(uc["id"])} parent="sys" style="{UC_STYLE}" value={esc(uc["label"])} vertex="1">'
                         f'<mxGeometry x="{bx[c] - bx0 + UCX}" y="{row_y(i)}" width="{ucw}" height="{UCH}" as="geometry"/></mxCell>')
    # actors: each centred on the ovals it touches, on the side of the
    # boundary its lines cross least
    def actor_cy(a):
        ys = [pos[t][1] for t in a["uses"]]
        return abs_cy(sum(ys) / len(ys) if ys else 0)
    ax_of = {u["id"]: bx[c] + UCX for c, col in enumerate(cols) for u in col}
    placed = dict(spec, actors=[dict(a, row=sum(pos[t][1] for t in a["uses"]) / len(a["uses"]))
                                for a in spec["actors"]])
    sides = _actor_sides(placed, pos, abs_cy, ax_of, ucw)
    for a in spec["actors"]:
        x = bx0 + bw + 50 if sides[a["id"]] == "R" else BX - 130
        cells.append(f'<mxCell id={esc(a["id"])} parent="1" style="{ACTOR_STYLE}" value={esc(a["label"])} vertex="1">'
                     f'<mxGeometry x="{x}" y="{actor_cy(a) - 40:.0f}" width="40" height="80" as="geometry"/></mxCell>')
    chain = [a for a in spec["actors"] if a["label"] in ACTOR_CHAIN]
    # The lanes under the page belong to the lines reaching column 2; the
    # generalization of a right-hand actor runs below all of them.
    n_low = sum(1 for a in spec["actors"] for t in a["uses"]
                if pos[t][0] == 1 and sides[a["id"]] == "L" and abs_cy(pos[t][1]) >= by0 + bh / 2)
    gen_floor = by0 + bh + 14 + 10 * n_low + 24
    for k in range(len(chain) - 1):
        c, p = chain[k + 1], chain[k]       # Trưởng nhóm -> Phó nhóm -> Khách du lịch
        gx = BX - 175 - 24 * k
        if sides[c["id"]] == "R" and sides[p["id"]] == "L":
            rx = bx0 + bw + 50 + 40 + 30 + 14 * k
            style_g = GENUC_FMT.format(sx=1, sy=0.75, tx=0, ty=0.2)
            pts = [(rx, actor_cy(c) + 20), (rx, gen_floor + 10 * k), (gx, gen_floor + 10 * k), (gx, actor_cy(p) - 24)]
        else:
            style_g = GENUC_FMT.format(sx=0, sy=0.75, tx=0, ty=0.2)
            pts = [(gx, actor_cy(c) - 20), (gx, actor_cy(p) - 24)]
        path = "".join(f'<mxPoint x="{x:.0f}" y="{y:.0f}"/>' for x, y in pts)
        cells.append(f'<mxCell id="gen{k}" edge="1" parent="1" source={esc(c["id"])} target={esc(p["id"])} '
                     f'style="{style_g}" value="">'
                     f'<mxGeometry relative="1" as="geometry"><Array as="points">{path}</Array></mxGeometry></mxCell>')
    # associations: an actor on the left meets each oval's left point, one on
    # the right meets its right point. Curved, because a straight line across
    # the page cuts through the ovals of column 1 on its way to column 2.
    actor_box = {}
    for a in spec["actors"]:
        x = bx0 + bw + 50 if sides[a["id"]] == "R" else BX - 130
        actor_box[a["id"]] = (x, actor_cy(a))
    # Each actor has a short bus beside it; every line leaves the bus at its
    # target's height. A line to a column on the far side of the bus travels
    # the street between the columns, which keeps it clear of every oval.
    # Lines on the actor's own side of the boundary stay in one channel beside
    # the boundary; lines that must cross to the other side leave from a bus
    # one channel further out, pass clear of the rectangle, come back along a
    # street between the columns, and meet their oval from the column's gutter.
    # The street is shared, so each crossing line gets its own lane in it,
    # numbered from the side its actor stands on.
    crossings = [a["id"] for a in spec["actors"]
                 for t in a["uses"] if (pos[t][0] == 0 and sides[a["id"]] == "R")
                 or (pos[t][0] == 1 and sides[a["id"]] == "L")]
    lane_no = {}
    for key in dict.fromkeys(crossings):
        lane_no[key] = sum(1 for k in lane_no if sides[k] == sides[key])
    gutters = []
    for col in range(len(bx)):
        right_edge = bx[col] + UCX + ucw
        width = widths[col] - UCX - ucw
        gutters.append(right_edge + width / 2)
    # Channels rank by how far the actor has to travel, measured from the
    # side it stands on, so a line never has to climb over a shorter one.
    # Left of the boundary channels run from the farthest column outwards, so
    # the lines to column 2 (which turn in the street) stay innermost; right
    # of it every line turns off at its own oval, so closeness decides.
    # A left actor's fan is only crossable-free from about two rows above its
    # own figure downwards: lines to higher ovals would pass through it. So a
    # left actor's nearest column-1 lines rank first, above the crossing ones.
    left_actor_y = {a["id"]: actor_cy(a) for a in spec["actors"] if sides[a["id"]] == "L"}
    left_lines = [(a["id"], t, (pos[t][0] != 0, abs_cy(pos[t][1]) > left_actor_y[a["id"]] if a["id"] in left_actor_y else False,
                                pos[t][1]))
                  for a in spec["actors"] for t in a["uses"]
                  if (pos[t][0] == 0 and sides[a["id"]] == "L")
                  or (pos[t][0] == len(bx) - 1 and sides[a["id"]] == "R")]
    cross_lines = [(a["id"], t, pos[t][1]) for a in spec["actors"] for t in a["uses"]
                   if (pos[t][0] == 1 and sides[a["id"]] == "L")
                   or (pos[t][0] == 0 and sides[a["id"]] == "R")]
    # Not every fan can be crossing-free (an actor sitting mid-column cannot
    # reach both ends without one), so rank ties are settled by a short
    # search over the two channel orders instead of a fixed rule.
    below = sorted([x for x in left_lines if x[2][1]], key=lambda x: x[2][2])
    above = [x for x in left_lines if not x[2][1]]
    orders = [[x for x in cross_lines] + sorted(below, key=lambda x: x[2][2]) + sorted(above, key=lambda x: -x[2][2])]
    order_in_side = {(aid, t): i for i, (aid, t, _) in enumerate(orders[0])}
    # From the actor outwards every line's channel sits inside the boundary;
    # the outer ones need room before the first column begins.
    CHANNEL = 12
    left_channels = 1 + max([order_in_side[(a["id"], t)] for a in spec["actors"]
                            for t in a["uses"] if sides[a["id"]] == "L"], default=0)
    street_left = bx[0] + widths[0] + 14
    street_right = bx[1] + UCX - 34 if len(bx) > 1 else 0
    ex_frac = lambda fy: 0.5 - 0.5 * (1 - (2 * fy - 1) ** 2) ** 0.5
    street = {}
    if len(bx) > 1:
        lines2 = [(a["id"], t, abs_cy(pos[t][1])) for a in spec["actors"] for t in a["uses"]
                  if pos[t][0] == 1 and sides[a["id"]] == "L"]
        mid = by0 + bh / 2
        upper = sorted([x for x in lines2 if x[2] < mid], key=lambda x: x[2])
        lower = sorted([x for x in lines2 if x[2] >= mid], key=lambda x: -x[2])
        lane_w = (street_right - street_left) / max(1, max(len(upper), len(lower)))
        for r, (aid, t, _) in enumerate(upper):
            street[(aid, t)] = (street_right - lane_w * r, by0 - 14 - 10 * (len(upper) - 1 - r))
        for r, (aid, t, _) in enumerate(lower):
            street[(aid, t)] = (street_right - lane_w * r, by0 + bh + 14 + 10 * (len(lower) - 1 - r))
    n = 0
    for a in spec["actors"]:
        right = sides[a["id"]] == "R"
        ay = actor_box[a["id"]][1]
        out = actor_box[a["id"]][0] + (-46 if right else 46)
        near_edge = bx[-1] + UCX + ucw + 22 if right else bx[0] - 22
        for t in a["uses"]:
            n += 1
            col = pos[t][0]
            ty = abs_cy(pos[t][1])
            style = CURVE_ASSOC_R if right else CURVE_ASSOC_L
            near = (col == 0 and not right) or (col == len(bx) - 1 and right)
            if near:
                # Own side. Left actors ready their lines in channels just
                # outside the boundary, fanned so the line to the farthest
                # oval runs innermost; right actors turn off each line at the
                # oval's right point, so their channel only spans its rows.
                if not right:
                    lane = bx[0] - 26 - CHANNEL * order_in_side[(a["id"], t)]
                    pts = [(lane, ay), (lane, ty)]
                else:
                    lane = ax_of[t] + ucw + 26 + CHANNEL * order_in_side[(a["id"], t)]
                    pts = [(out, ay), (lane, ay), (lane, ty)]
            elif len(bx) > 1 and col == 1:
                # Crossing from the left to column 2: the upper half of the
                # ovals is reached over the top of the page, the lower half
                # under the bottom, each line coming down (or up) its own lane
                # of the street between the columns and meeting the oval on
                # its upper (or lower) left arc.
                top = ty < by0 + bh / 2
                group = street[(a["id"], t)]
                fy = 0.2 if top else 0.8
                ex = bx[1] + UCX + ucw * (0.5 - 0.5 * (1 - (2 * fy - 1) ** 2) ** 0.5)
                ey = by0 + row_y(pos[t][1]) + fy * UCH
                pts = [(out, ay), (out, group[1]), (group[0], group[1]), (group[0], ey), (ex - 16, ey)]
                style = style.replace("entryX=0;entryY=0.5;",
                                      f"entryX={ex_frac(fy):.3f};entryY={fy};")
            elif len(bx) > 1:
                # Crossing from the right to column 1: over the page and down
                # column 1's gutter.
                pts = [(out, ay), (out, by0 - 16),
                       (gutters[0], by0 - 16), (gutters[0], ty),
                       (bx[0] - 26, ty)]
            else:
                pts = [(near_edge, ay), (near_edge, ty)]
            path = "".join(f'<mxPoint x="{x:.0f}" y="{y:.0f}"/>' for x, y in pts)
            cells.append(f'<mxCell id="as{n}" edge="1" parent="1" source={esc(a["id"])} target={esc(t)} '
                         f'style="{style}" value=""><mxGeometry relative="1" as="geometry">'
                         f'<Array as="points">{path}</Array></mxGeometry></mxCell>')
    # include/extend, per column, in that column's lanes
    for c, (deps, lanes, index) in enumerate(layout):
        busy = {t for a in spec["actors"] for t in a["uses"] if pos[t][0] > c}
        slots = _slots(deps, index, busy)
        right = bx[c] + UCX + ucw
        for k, d in enumerate(deps):
            sy_f, ty_f = slots[(k, "s")], slots[(k, "t")]
            ys = by0 + row_y(index[d["from"]]) + sy_f * UCH
            yt = by0 + row_y(index[d["to"]]) + ty_f * UCH
            gx = right + 45 + lanes[k] * LANE
            style = DEP_FMT.format(sx=_ellipse_x(sy_f), sy=sy_f, tx=_ellipse_x(ty_f), ty=ty_f)
            cells.append(f'<mxCell id="dep{c}_{k}" edge="1" parent="1" source={esc(d["from"])} target={esc(d["to"])} '
                         f'style="{style}" value={esc("«" + LABELS.get(d["kind"], d["kind"]) + "»")}>'
                         f'<mxGeometry relative="1" as="geometry"><Array as="points"><mxPoint x="{gx}" y="{ys:.0f}"/>'
                         f'<mxPoint x="{gx}" y="{yt:.0f}"/></Array></mxGeometry></mxCell>')
    pw, ph = BX + bw + 280, by0 + bh + 20 + bottom_room
    return (f'<mxGraphModel dx="934" dy="750" grid="1" gridSize="10" guides="1" tooltips="1" connect="1" arrows="1" '
            f'fold="1" page="1" pageScale="1" pageWidth="{pw}" pageHeight="{ph}" math="0" shadow="0"><root>'
            + "".join(cells) + "</root></mxGraphModel>")


def build(spec):
    if spec.get("layout") == "two-column":
        _ORDERED[0] = True
        return build_two_column(spec)
    if spec.get("layout") == "fixed":
        return build_fixed(spec)
    _ORDERED[0] = bool(spec.get("ordered"))
    ucw = spec.get("uc_width", 320)
    rows = spec["use_cases"]
    deps = spec.get("dependencies", [])
    ids = [u["id"] for u in rows]
    index = {u: i for i, u in enumerate(ids)}
    lanes = _lanes(deps, index) if deps else {}
    nlanes = (max(lanes.values()) + 1) if lanes else 0
    bw = ucw + 2 * UCX + (nlanes * LANE + 10 if nlanes else 0)
    pitch = UCH + GAP
    bh = TOP + len(rows) * pitch + 6
    row_y = lambda i: TOP + i * pitch
    abs_cy = lambda r: BY + row_y(0) + r * pitch + UCH / 2

    cells = ['<mxCell id="0"/>', '<mxCell id="1" parent="0"/>',
             f'<mxCell id="sys" parent="1" style="{BOUNDARY_STYLE}" value="HarmoTrek" vertex="1">'
             f'<mxGeometry x="{BX}" y="{BY}" width="{bw}" height="{bh}" as="geometry"/></mxCell>']
    for i, uc in enumerate(rows):
        style = REF_STYLE if uc.get("ref") else UC_STYLE
        cells.append(f'<mxCell id={esc(uc["id"])} parent="sys" style="{style}" value={esc(uc["label"])} vertex="1">'
                     f'<mxGeometry x="{UCX}" y="{row_y(i)}" width="{ucw}" height="{UCH}" as="geometry"/></mxCell>')
    # Actors on the left stand at least 1.3 rows apart so figures and labels
    # never touch; the hierarchy order keeps the chain readable top to bottom.
    left_actors = sorted((a for a in spec["actors"] if not a.get("fx") and _ax(a) < BX),
                         key=lambda a: (a["row"], ACTOR_CHAIN.index(a["label"]) if a["label"] in ACTOR_CHAIN else 9))
    for prev, cur in zip(left_actors, left_actors[1:]):
        cur["row"] = max(cur["row"], prev["row"] + 1.3)
    targets = {u: abs_cy(i) for i, u in enumerate(ids)}
    xs = _place_actors(spec["actors"], abs_cy, targets, BX)
    # An "x" may be a fixed column (bx, x) or a bare offset; actors counted
    # from bx stand right of the boundary.
    right_of, right_n = {}, 0
    for a in spec["actors"]:
        # Actors listed as fixed (secondary, or the overview's right-hand
        # chain) stand right; every other fixed actor keeps its column.
        right_side = bool(a.get("fx") and a["id"] in spec.get("secondary_actors", ()))
        right_side = right_side or (not a.get("fx") and _ax(a) >= BX) or "right" in a
        if right_side:
            right_of[a["id"]] = a["right"][1] if isinstance(a.get("right"), tuple) else right_n
            right_n += 1
    for a in spec["actors"]:
        right_side = a["id"] in right_of
        gutter = 90 + 24 * (max(right_of.values(), default=0) - right_of.get(a["id"], 0))
        x = _ax(a) if a.get("fx") else (BX + bw + gutter) if right_side else (
            _ax(a) if isinstance(a.get("x"), tuple) else xs.get(a["id"], _ax(a)))
        a["_right"] = right_side
        cy = abs_cy(a["row"])
        cells.append(f'<mxCell id={esc(a["id"])} parent="1" style="{ACTOR_STYLE}" value={esc(a["label"])} vertex="1">'
                     f'<mxGeometry x="{x}" y="{cy - 40:.0f}" width="40" height="80" as="geometry"/></mxCell>')
    n = 0
    for a in spec["actors"]:
        for t in a["uses"]:
            n += 1
            st = RIGHT_ASSOC if a["_right"] else ASSOC_STYLE
            cells.append(f'<mxCell id="as{n}" edge="1" parent="1" source={esc(a["id"])} target={esc(t)} '
                         f'style="{st}" value=""><mxGeometry relative="1" as="geometry"/></mxCell>')
    # Actor generalization runs down a gutter. On a page with a right-hand
    # chain (the overview) it runs right of the boundary, between the actors;
    # otherwise left of the actors in hierarchy order.
    if right_n >= len(RIGHT_CHAIN):
        by_label = {a["label"]: a for a in spec["actors"] if a["_right"]}
        pairs = [(c, p) for c, p in RIGHT_CHAIN if c in by_label and p in by_label]
        _right_chain(cells, spec, by_label, pairs, bw, abs_cy)
        by_label = {a["label"]: a for a in spec["actors"] if not a["_right"]}
        chain = []
    else:
        by_label = {a["label"]: a for a in spec["actors"] if not a["_right"]}
        chain = [r for r in ACTOR_CHAIN if r in by_label]
    left = min((xs.get(by_label[r]["id"], _ax(by_label[r])) for r in chain), default=BX)
    # A child leaves from its legs and its parent is entered at the head, so a
    # middle actor's incoming and outgoing lines never share a horizontal.
    arm = lambda a, f: abs_cy(a["row"]) - 40 + f * 80
    pairs = list(zip(chain, chain[1:]))
    span = lambda pr: abs(by_label[pr[0]]["row"] - by_label[pr[1]]["row"])
    # Nested spans must not cross: the longer one takes the outer gutter.
    rank = {pr: i for i, pr in enumerate(sorted(pairs, key=span))}
    for k, (child, parent) in enumerate(pairs):
        c, p = by_label[child], by_label[parent]
        gx = left - 50 - 24 * rank[(child, parent)]
        cells.append(f'<mxCell id="gen{k}" edge="1" parent="1" source={esc(c["id"])} target={esc(p["id"])} '
                     f'style="{GENUC_FMT.format(sx=0, sy=0.75, tx=0, ty=0.2)}" value=""><mxGeometry relative="1" as="geometry">'
                     f'<Array as="points"><mxPoint x="{gx}" y="{arm(c, 0.75):.0f}"/><mxPoint x="{gx}" y="{arm(p, 0.2):.0f}"/></Array>'
                     f'</mxGeometry></mxCell>')
    busy = {t for a in spec["actors"] if a["_right"] for t in a["uses"]}
    slots = _slots(deps, index, busy)
    right = BX + UCX + ucw
    for k, d in enumerate(deps):
        sy_f, ty_f = slots[(k, "s")], slots[(k, "t")]
        ys = BY + row_y(index[d["from"]]) + sy_f * UCH
        yt = BY + row_y(index[d["to"]]) + ty_f * UCH
        gx = right + 45 + lanes[k] * LANE
        fmt = GENUC_FMT if d["kind"] == "gen" else DEP_FMT
        style = fmt.format(sx=_ellipse_x(sy_f), sy=sy_f, tx=_ellipse_x(ty_f), ty=ty_f)
        label = "" if d["kind"] == "gen" else "«" + LABELS.get(d["kind"], d["kind"]) + "»"
        cells.append(f'<mxCell id="dep{k}" edge="1" parent="1" source={esc(d["from"])} target={esc(d["to"])} '
                     f'style="{style}" value={esc(label)}>'
                     f'<mxGeometry relative="1" as="geometry"><Array as="points"><mxPoint x="{gx}" y="{ys:.0f}"/>'
                     f'<mxPoint x="{gx}" y="{yt:.0f}"/></Array></mxGeometry></mxCell>')
    has_right = any(a["_right"] for a in spec["actors"])
    pw, ph = BX + bw + (200 if has_right else 40), BY + bh + 20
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
