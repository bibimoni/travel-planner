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


def build_spec(inventory, family, page_id=None):
    ucs = [uc for uc in inventory.use_cases.values() if uc.family == family]
    ucs.sort(key=lambda u: u.id)
    if not ucs:
        raise SystemExit(f"no use cases for {family} in the inventory")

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
    # Stand each actor level with the middle of the use cases it touches.
    for bucket in (primary, secondary):
        for entry in bucket.values():
            entry["row"] = sum(entry["rows"]) / len(entry["rows"])

    actors = []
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
    }, ucs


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
