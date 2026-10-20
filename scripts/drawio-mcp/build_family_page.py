#!/usr/bin/env python3
"""Generate a family's draw.io page from the use-case inventory.

The inventory is the source of truth for which use cases exist, who performs
them and how they relate; this script turns one family of it into the page the
contract describes, so no one has to transcribe rows by hand.

Usage:
    build_family_page.py UC-02 > UC-02.drawio
    build_family_page.py UC-02 --out UC-02.drawio
"""
import argparse
import sys
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
sys.path.insert(0, str(ROOT / "scripts" / "uc-check"))
sys.path.insert(0, str(ROOT / "scripts" / "drawio-mcp"))

import check_uc_consistency as chk          # noqa: E402
import gen_usecase_diagrams as gen          # noqa: E402

# Secondary actors stand to the right of the boundary, as in the UC-01 page.
SECONDARY = {"Google", "Link"}
# Families whose ovals are ordered by their include/extend neighbourhood.
ORDERED_FAMILIES = {"UC-05"}


def build_spec(inventory, family, page_id=None):
    ucs = [uc for uc in inventory.use_cases.values() if uc.family == family]
    ucs.sort(key=lambda u: u.id)
    if not ucs:
        raise SystemExit(f"no use cases for {family} in the inventory")
    # UC-05's 18 ovals fan out from one actor; ordering them so every
    # include/extend sits next to its base turns that fan into short links.
    ordered = family in ORDERED_FAMILIES
    if ordered:
        ucs = gen.order_use_cases(ucs)

    rows = []
    ids = {}
    for i, uc in enumerate(ucs, start=1):
        cid = f"c{i:02d}"
        ids[uc.id] = cid
        rows.append({"id": cid, "label": f"{uc.id}\n{uc.name}"})

    # A relationship to another family's use case is drawn on this page too:
    # the contract lets such a use case appear as the target of a relationship.
    external = {}
    for uc in ucs:
        for kind, target in uc.relations:
            if target in ids:
                continue
            if target not in external and target in inventory.use_cases:
                cid = f"x{len(external) + 1:02d}"
                external[target] = cid
                other = inventory.use_cases[target]
                rows.append({"id": cid, "label": f"{other.id}\n{other.name}", "ref": True})

    primary, secondary = {}, {}
    for index, uc in enumerate(ucs):
        for actor in uc.actors:
            bucket = secondary if actor in SECONDARY else primary
            bucket.setdefault(actor, {"rows": [], "uses": []})
            entry = bucket[actor]
            entry["uses"].append(ids[uc.id])
            entry["rows"].append(index)
    actors = []
    if ordered:
        actors.extend(_ordered_actors(primary, secondary))
    else:
        # Stand each actor level with the middle of the use cases it touches.
        for bucket in (primary, secondary):
            for entry in bucket.values():
                entry["row"] = sum(entry["rows"]) / len(entry["rows"])
        for name, data in primary.items():
            actors.append({"id": f"a-{len(actors)}", "label": name,
                           "row": data["row"], "uses": data["uses"], "x": 70})
        for name, data in secondary.items():
            actors.append({"id": f"a-{len(actors)}", "label": name,
                           "row": data["row"], "uses": data["uses"], "x": 2000})

    dependencies = []
    for uc in ucs:
        for kind, target in uc.relations:
            cell = ids.get(target) or external.get(target)
            if cell:
                dependencies.append({"from": ids[uc.id], "to": cell, "kind": kind})

    last = ucs[-1].id
    return {
        "page_id": page_id or f"page-{family}",
        "page_name": f"{family} — {ucs[0].name and _family_title(inventory, family)} "
                     f"({ucs[0].id}–{last})",
        "uc_width": 260,
        "use_cases": rows,
        "actors": actors,
        "dependencies": dependencies,
        "ordered": ordered,
        "layout": "two-column" if ordered else None,
    }, ucs



def _ordered_actors(primary, secondary):
    """Actor rows for an ordered page.

    Each actor sits beside the ovals only it touches, so its lines stay in
    their own band. UC-05's two roles get separate columns: Khách du lịch
    upper-left at x=190, Phó nhóm lower-left at x=110, so their fans never
    cross and the generalization between them runs down the far gutter.
    """
    if "Khách du lịch" in primary and "Phó nhóm" in primary:
        top = max(r for d in primary.values() for r in d["rows"])
        early = [r for r in primary["Khách du lịch"]["rows"] if r <= top / 3]
        picks = {"Khách du lịch": (early or primary["Khách du lịch"]["rows"], 190),
                 "Phó nhóm": (primary["Phó nhóm"]["rows"], 110)}
    else:
        picks = {}
    actors = []
    for name, data in primary.items():
        rows, x = picks.get(name) or (None, 110)
        if rows is None:
            others = [r for o, d in primary.items() if o != name for r in d["rows"]]
            rows = [r for r in data["rows"] if r not in others] or data["rows"]
        actors.append({"id": f"a-{len(actors)}", "label": name,
                       "row": sum(rows) / len(rows), "uses": data["uses"], "x": x, "fx": True})
    for name, data in secondary.items():
        actors.append({"id": f"a-{len(actors)}", "label": name,
                       "row": sum(data["rows"]) / len(data["rows"]),
                       "uses": data["uses"], "x": 2000})
    return actors


def _family_title(inventory, family):
    """The family heading as the inventory writes it, e.g. 'Hồ sơ và thanh toán'."""
    for line in inventory.source_text.splitlines():
        if line.startswith(f"## {family} "):
            title = line[len(f"## {family} "):]
            return title.split(" (")[0].strip()
    return family


def main(argv=None):
    parser = argparse.ArgumentParser()
    parser.add_argument("family")
    parser.add_argument("--inventory", default=str(ROOT / "docs/UML/usecases_inventory.md"))
    parser.add_argument("--out")
    parser.add_argument("--page-id")
    args = parser.parse_args(argv)

    text = Path(args.inventory).read_text(encoding="utf-8")
    inv = chk.parse_inventory(text)
    inv.source_text = text
    spec, _ = build_spec(inv, args.family, args.page_id)
    xml = gen.mxfile(spec)
    if args.out:
        Path(args.out).write_text(xml, encoding="utf-8")
        print(f"wrote {args.out}")
    else:
        print(xml)


if __name__ == "__main__":
    main()
