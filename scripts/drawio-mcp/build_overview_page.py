#!/usr/bin/env python3
"""Generate the UC tổng overview page from the use-case inventory.

Every actor and the actor generalization, then one oval per family named as
the family, with associations.

Layout: Khách, Quản trị viên and Khách du lịch stand left of the boundary;
Phó nhóm and Trưởng nhóm stand right, so the generalization chain threads
between the two right-hand actors and every family's lines leave from its own
side without crossing the chain. All positions are absolute and computed here;
gen_usecase_diagrams.build_fixed only draws them.

Usage:
    build_overview_page.py --out UC-tong.drawio
"""
import argparse
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
sys.path.insert(0, str(ROOT / "scripts" / "uc-check"))
sys.path.insert(0, str(ROOT / "scripts" / "drawio-mcp"))

import check_uc_consistency as chk          # noqa: E402
import gen_usecase_diagrams as gen          # noqa: E402

PAGE_ID = "o7jNAmvDB30eludOcR0i"
PAGE_NAME = "UC tổng"
UCH, GAP, UCW = 84, 30, 300
PITCH = UCH + GAP
BW = UCW + 2 * gen.UCX + 10                 # 460, the boundary width, as in build_fixed

# label: (x relative to the boundary's left edge, row of the oval it stands level with).
# Found by a search over positions: each straight line clears every oval and
# every other actor, and the right-hand actors sit low so the chain stays short.
PLACE = {"Quản trị viên": (-110, 9), "Khách": (-150, 1), "Khách du lịch": (-110, 3),
         "Phó nhóm": (BW + 40, 5), "Trưởng nhóm": (BW + 160, 6)}
# (child, parent): Trưởng nhóm -> Phó nhóm -> Khách du lịch
GENS = [("Phó nhóm", "Khách du lịch"), ("Trưởng nhóm", "Phó nhóm")]


def family_title(text, family):
    for line in text.splitlines():
        if line.startswith(f"## {family} "):
            return line[len(f"## {family} "):].split(" (")[0].strip()
    return family


def build(inventory, text):
    families = {}
    for uc in inventory.use_cases.values():
        families.setdefault(uc.family, set()).update(uc.actors)
    order = sorted(families)
    rows = [{"id": f"f{i:02d}", "label": f"{fam} — {family_title(text, fam)}", "row": i}
            for i, fam in enumerate(order)]
    actors = []
    for label, (x, row) in PLACE.items():
        if not any(label in families[f] for f in order):
            continue
        uses = [f"f{i:02d}" for i, f in enumerate(order) if label in families[f]]
        actors.append({"id": f"a-{label}", "label": label, "x": x, "row": row,
                       "uses": uses, "right": x > BW / 2})
    for label, fams in (("Google", "UC-01"), ("Link", "UC-02")):
        if fams not in families:
            continue
        actors.append({"id": f"a-{label}", "label": label, "x": BW + 100,
                       "row": order.index(fams), "uses": [f"f{order.index(fams):02d}"],
                       "right": True})
    by = {a["label"]: a for a in actors}
    gens = [{"child": by[c], "parent": by[p]} for c, p in GENS if c in by and p in by]
    return {"page_id": PAGE_ID, "page_name": PAGE_NAME, "layout": "fixed",
            "uc_width": UCW, "use_cases": rows, "actors": actors, "gens": gens,
            "dependencies": []}


def main(argv=None):
    ap = argparse.ArgumentParser()
    ap.add_argument("--out")
    a = ap.parse_args(argv)
    text = (ROOT / "docs/UML/usecases_inventory.md").read_text(encoding="utf-8")
    inv = chk.parse_inventory(text)
    inv.source_text = text
    xml = gen.mxfile(build(inv, text))
    if a.out:
        Path(a.out).write_text(xml, encoding="utf-8")
        print("wrote", a.out)
    else:
        print(xml)


if __name__ == "__main__":
    main()
