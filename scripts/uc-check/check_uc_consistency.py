#!/usr/bin/env python3
"""Check that the use-case inventory, the draw.io diagrams and the report agree.

The inventory (`docs/UML/usecases_inventory.md`) is the source of truth.
The draw.io document and Appendix A of the report must say the same thing.
This script reports every disagreement and exits non-zero if there is one.

Usage:
    check_uc_consistency.py                 # check every family
    check_uc_consistency.py UC-03           # check one family
    check_uc_consistency.py --drawio X --report Y --inventory Z
"""
import argparse
import re
import sys
import xml.etree.ElementTree as ET
from dataclasses import dataclass, field
from pathlib import Path

ROLES = ["Khách du lịch", "Phó nhóm", "Trưởng nhóm", "Quản trị viên",
         "Quản trị hệ thống", "Siêu quản trị viên", "Khách"]
SECONDARY_ACTORS = ["Google", "Sentry"]
KNOWN_ACTORS = set(ROLES + SECONDARY_ACTORS)
# The inventory's actor generalization, child first. A page draws it between
# consecutive roles it shows; with Phó nhóm absent, Trưởng nhóm generalizes
# straight to Khách du lịch (generalization is transitive).
ACTOR_CHAIN = ["Trưởng nhóm", "Phó nhóm", "Khách du lịch"]
# Siêu quản trị viên can do everything a Quản trị viên does.
ADMIN_CHAIN = ["Siêu quản trị viên", "Quản trị viên"]


def actor_generalizations(shown):
    """(child, parent) pairs a page showing these actors must draw."""
    pairs = []
    for chain in (ACTOR_CHAIN, ADMIN_CHAIN):
        present = [role for role in chain if role in shown]
        pairs += zip(present, present[1:])
    return pairs
ROLE_ABBREVIATIONS = {"Kh": "Khách", "KDL": "Khách du lịch", "PN": "Phó nhóm",
                      "TN": "Trưởng nhóm", "QTV": "Quản trị viên"}

BOUNDARY_TITLE = "HarmoTrek"
TABLE_HEADERS = [
    "Use Case ID", "Use Case Name", "Related User Stories", "Description",
    "Actor", "Pre-Condition", "Trigger", "Basic Flow", "Alternative Flow",
    "Post-Condition", "Exception Flow", "Special Requirement",
]
# Vietnamese report header -> canonical name, so the check works on the real appendix.
HEADER_ALIASES = {
    "Use Case ID": "Use Case ID", "Mã use case": "Use Case ID",
    "Use Case Name": "Use Case Name", "Tên use case": "Use Case Name",
    "Related User Stories": "Related User Stories",
    "User Story liên quan": "Related User Stories",
    "Description": "Description", "Mô tả": "Description",
    "Actor": "Actor", "Tác nhân": "Actor",
    "Pre-Condition": "Pre-Condition", "Tiền điều kiện": "Pre-Condition",
    "Trigger": "Trigger", "Điều kiện kích hoạt": "Trigger",
    "Basic Flow": "Basic Flow", "Luồng cơ bản": "Basic Flow",
    "Alternative Flow": "Alternative Flow", "Luồng thay thế": "Alternative Flow",
    "Post-Condition": "Post-Condition", "Hậu điều kiện": "Post-Condition",
    "Exception Flow": "Exception Flow", "Luồng ngoại lệ": "Exception Flow",
    "Special Requirement": "Special Requirement", "Yêu cầu đặc biệt": "Special Requirement",
}

RELATION_WORDS = {"inc": "include", "ext": "extend", "gen": "generalization"}


@dataclass
class Problem:
    family: str
    message: str

    def __str__(self):
        return f"[{self.family}] {self.message}"


@dataclass
class UseCase:
    id: str
    name: str
    actors: list
    relations: list
    family: str


@dataclass
class Inventory:
    use_cases: dict = field(default_factory=dict)
    problems: list = field(default_factory=list)

    def families(self):
        return sorted({uc.family for uc in self.use_cases.values()})


@dataclass
class Page:
    name: str
    cells: dict          # id -> element
    family: str = ""


@dataclass
class Diagram:
    pages: list = field(default_factory=list)

    def page_for(self, family):
        for page in self.pages:
            if page.family == family:
                return page
        return None


@dataclass
class ReportTable:
    title: str
    cells: dict


# ---------------------------------------------------------------- inventory

def _strip_markdown(text):
    return text.replace("**", "").replace("`", "").strip()


def _split_actors(raw):
    actors = []
    for piece in re.split(r"[;,]", raw):
        # "(becomes TN)" is prose, not a second actor
        name = re.sub(r"\(.*?\)", "", piece).strip()
        if name:
            actors.append(name)
    return actors


def _parse_relations(raw):
    relations = []
    for piece in re.split(r"[;,]", raw):
        m = re.match(r"(inc|ext|gen)\s*(?:→|->)\s*(UC-\d\d-\d{4})", piece.strip())
        if m:
            relations.append((m.group(1), m.group(2)))
    return relations


def parse_inventory(text):
    inv = Inventory()
    for line in text.splitlines():
        if not line.strip().startswith("|"):
            continue
        cols = [c.strip() for c in line.strip().strip("|").split("|")]
        if len(cols) < 5:
            continue
        uc_id = _strip_markdown(cols[0])
        if not re.fullmatch(r"UC-\d\d-\d{4}", uc_id):
            continue
        actors = _split_actors(cols[2])
        for actor in actors:
            if actor in ROLE_ABBREVIATIONS:
                inv.problems.append(Problem(
                    uc_id[:5],
                    f"{uc_id}: actor '{actor}' is an abbreviation; use "
                    f"'{ROLE_ABBREVIATIONS[actor]}'"))
            elif actor not in KNOWN_ACTORS:
                inv.problems.append(Problem(
                    uc_id[:5], f"{uc_id}: unknown actor '{actor}'"))
        inv.use_cases[uc_id] = UseCase(
            id=uc_id,
            name=_strip_markdown(cols[1]),
            actors=actors,
            relations=_parse_relations(cols[3]),
            family=uc_id[:5],
        )
    return inv


# ----------------------------------------------------------------- diagram

def _norm(text):
    return re.sub(r"\s+", " ", (text or "").replace("\n", " ")).strip()


def _cell_text(value):
    """The use-case ID of a draw.io label, which starts the first line.

    XML parsing turns the label's newline into a space, so the ID is matched
    as a prefix rather than by splitting on a separator.
    """
    m = re.match(r"\s*(UC-\d\d-\d{4})", value or "", re.I)
    return m.group(1) if m else _norm(value)


def parse_diagram(xml_text):
    root = ET.fromstring(xml_text)
    diagram = Diagram()
    for el in root.iter("diagram"):
        name = _norm(el.get("name", ""))
        cells = {}
        for cell in el.iter("mxCell"):
            cid = cell.get("id")
            if cid is not None:
                cells[cid] = cell
        m = re.match(r"(UC-\d\d)", name)
        diagram.pages.append(Page(name=name, cells=cells,
                                  family=m.group(1) if m else ""))
    return diagram


def page_problems(page):
    """Problems that depend only on the page's own shape."""
    problems = []
    # An actor also puts its label at the top, so it is never a boundary.
    boundaries = [c for c in page.cells.values()
                  if c.get("vertex") == "1" and "verticalAlign=top" in (c.get("style") or "")
                  and "umlActor" not in (c.get("style") or "")]
    if len(boundaries) != 1:
        problems.append(Problem(page.family,
                                f"page '{page.name}' has {len(boundaries)} boundaries; expected exactly one"))
    for b in boundaries:
        if _norm(b.get("value")) != BOUNDARY_TITLE:
            problems.append(Problem(page.family,
                                    f"boundary is titled '{_norm(b.get('value'))}'; "
                                    f"expected '{BOUNDARY_TITLE}'"))
    boundary_ids = {b.get("id") for b in boundaries}
    for cell in page.cells.values():
        if cell.get("vertex") != "1":
            continue
        style = cell.get("style") or ""
        if "umlActor" in style:
            continue
        if cell.get("id") in boundary_ids:
            continue
        parent = cell.get("parent")
        if parent not in boundary_ids:
            problems.append(Problem(page.family,
                                    f"shape '{_norm(cell.get('value'))[:40]}' "
                                    f"(id {cell.get('id')}) is outside a boundary"))
    return problems


def _edge_kind(style, label):
    style = style or ""
    if "endArrow=block" in style and "endFill=0" in style:
        return "gen"
    if "«include»" in label:
        return "inc"
    if "«extend»" in label:
        return "ext"
    if "endArrow=none" in style:
        return "assoc"
    return "unknown"


def check_family(inv, diagram, family):
    page = diagram.page_for(family)
    if page is None:
        return [Problem(family, f"no diagram page for {family}")]
    problems = list(page_problems(page))
    expected = {uc.id: uc for uc in inv.use_cases.values() if uc.family == family}

    # shapes: every inventory use case present once, with the same name
    found = {}
    for cell in page.cells.values():
        if cell.get("vertex") != "1":
            continue
        style = cell.get("style") or ""
        if "ellipse" not in style:
            continue
        # A label is the ID on the first line, the name below. XML parsing
        # collapses the newline, so split on the ID prefix instead.
        m = re.match(r"\s*((?:UC-\d\d-\d{4}))\s*(?:\n|<br>)?\s*(.*)", cell.get("value") or "", re.I)
        if not m:
            continue
        cid, rest = _norm(m.group(1)), m.group(2)

        # Contract §4: every use case uses the one oval style, including a use
        # case borrowed from another family. No per-use-case colours or dashes.
        if "dashed=1" in style or "fillColor=#1ba1e2" not in style:
            problems.append(Problem(
                family, f"{cid} oval does not use the contract style "
                        f"(needs fillColor=#1ba1e2 and no dashed outline)"))
        if cid in found:
            problems.append(Problem(family, f"{cid} appears more than once on the page"))
        found[cid] = _norm(rest)
    for uc in expected.values():
        if uc.id not in found:
            problems.append(Problem(family, f"{uc.id} missing from the diagram"))
        elif found[uc.id] != uc.name:
            problems.append(Problem(
                family, f"{uc.id} name mismatch: diagram '{found[uc.id]}' "
                        f"vs inventory '{uc.name}'"))
    # Another family's use case may sit on this page, but only as the target of
    # a relationship (contract §5); it still has to exist in the inventory.
    targets = set()
    edges_by_cell = {c.get("id"): c for c in page.cells.values()}
    for cell in page.cells.values():
        if cell.get("edge") == "1":
            tgt = edges_by_cell.get(cell.get("target"))
            if tgt is not None:
                targets.add(_cell_text(tgt.get("value")))
    for cid in found:
        if cid in expected:
            continue
        if cid not in inv.use_cases:
            problems.append(Problem(family, f"{cid} is on the page but not in the inventory"))
        elif cid not in targets:
            problems.append(Problem(
                family, f"{cid} belongs to another family and is drawn without "
                        f"a relationship pointing at it"))

    # relationships between use cases, addressed by use-case ID not cell ID
    actual = {}
    edges_by_id = {c.get("id"): c for c in page.cells.values()}
    for cell in page.cells.values():
        if cell.get("edge") != "1":
            continue
        kind = _edge_kind(cell.get("style"), cell.get("value") or "")
        if kind in ("assoc", "unknown"):
            if kind == "unknown":
                problems.append(Problem(family,
                                        f"edge {cell.get('id')} uses a style outside the contract"))
            continue
        src = edges_by_id.get(cell.get("source"))
        tgt = edges_by_id.get(cell.get("target"))
        if src is None or tgt is None:
            problems.append(Problem(family,
                                    f"edge {cell.get('id')} is not attached at both ends"))
            continue
        rel = (kind, _cell_text(src.get("value")), _cell_text(tgt.get("value")))
        actual[rel] = actual.get(rel, 0) + 1

    wanted = {(k, base, target)
              for uc in expected.values()
              for k, target in uc.relations
              for base in [uc.id]}
    # Actor generalization is part of every page that shows both roles of a pair.
    shown = {_norm(c.get("value")) for c in page.cells.values()
             if c.get("vertex") == "1" and "umlActor" in (c.get("style") or "")}
    for child, parent in actor_generalizations(shown):
        wanted.add(("gen", child, parent))
    for rel in sorted(wanted):
        if rel not in actual:
            k, a, b = rel
            problems.append(Problem(
                family, f"{RELATION_WORDS[k]} '{a}' → '{b}' is in the inventory but not drawn"))
    for rel in sorted(actual):
        if rel not in wanted:
            k, a, b = rel
            problems.append(Problem(
                family, f"{RELATION_WORDS[k]} '{a}' → '{b}' is drawn but not in the inventory"))

    # associations: each inventory actor to each use case it performs
    by_id = {c.get("id"): c for c in page.cells.values()}
    actor_assoc = set()
    for cell in page.cells.values():
        if cell.get("edge") != "1":
            continue
        if _edge_kind(cell.get("style"), cell.get("value") or "") != "assoc":
            continue
        src = by_id.get(cell.get("source"))
        tgt = by_id.get(cell.get("target"))
        if src is None or tgt is None:
            continue
        if "umlActor" in (src.get("style") or ""):
            actor_assoc.add((_norm(src.get("value")), _cell_text(tgt.get("value"))))
        elif "umlActor" in (tgt.get("style") or ""):
            actor_assoc.add((_norm(tgt.get("value")), _cell_text(src.get("value"))))
    for uc in expected.values():
        for actor in uc.actors:
            if (actor, uc.id) not in actor_assoc:
                problems.append(Problem(
                    family, f"association from {actor} to {uc.id} is missing"))
    return problems


# ------------------------------------------------------------------ report

def parse_appendix(text):
    """Parse one specification table per subsubsection.

    The appendix writes each table as a tabularx inside a table float, but the
    six-row test fixtures and older pages use longtable; accept either.
    """
    tables = []
    for block in re.finditer(
            r"\\subsubsection\{(?P<title>[^}]*)\}(?P<body>.*?)"
            r"\\end\{(?:longtable|tabularx)\}",
            text, re.S):
        cells = {}
        order = []
        for m in re.finditer(
                r"\\textbf\{(?P<key>[^}]*)\}\s*&\s*(?P<val>.*?)\\\\",
                block.group("body"), re.S):
            key = HEADER_ALIASES.get(_norm(m.group("key")), _norm(m.group("key")))
            cells[key] = _norm(m.group("val"))
            order.append(key)
        tables.append({"title": _norm(block.group("title")), "cells": cells, "order": order})
    return tables


def parse_defined_user_stories(requirements_text):
    return set(re.findall(r"US-\d+", requirements_text))


def check_report(inv, tables, family, defined_us):
    expected = {uc.id: uc for uc in inv.use_cases.values() if uc.family == family}
    by_id = {}
    problems = []
    for t in tables:
        uc_id = t["cells"].get("Use Case ID", "")
        if re.fullmatch(r"UC-\d\d-\d{4}", uc_id):
            by_id[uc_id] = t
    for uc in expected.values():
        t = by_id.get(uc.id)
        if t is None:
            problems.append(Problem(family, f"{uc.id} missing from the report"))
            continue
        if t["order"] != TABLE_HEADERS:
            problems.append(Problem(
                family, f"{uc.id}: table rows are not the 12 required rows in order "
                        f"(got {', '.join(t['order']) or 'none'})"))
        name = t["cells"].get("Use Case Name", "")
        if name != uc.name or t["title"] != uc.name:
            problems.append(Problem(
                family, f"{uc.id}: name mismatch: title '{t['title']}', "
                        f"Name row '{name}', inventory '{uc.name}'"))
        for us in re.findall(r"US-\d+", t["cells"].get("Related User Stories", "")):
            if us not in defined_us:
                problems.append(Problem(family, f"{uc.id} cites {us}, which is not defined in the report"))
    return problems


# --------------------------------------------------------------------- cli

def main(argv=None):
    parser = argparse.ArgumentParser(description=__doc__,
                                     formatter_class=argparse.RawDescriptionHelpFormatter)
    parser.add_argument("family", nargs="?", help="family to check, e.g. UC-03")
    root = Path(__file__).resolve().parents[2]
    parser.add_argument("--inventory", default=str(root / "docs/UML/usecases_inventory.md"))
    parser.add_argument("--drawio", default=str(root / "docs/UML/diagrams/usecasedacn.drawio"))
    parser.add_argument("--report", default=str(root / "report/Sections/phu-luc-use-case.tex"))
    parser.add_argument("--requirements",
                        default=str(root / "report/Sections/he-thong-de-xuat.tex"))
    args = parser.parse_args(argv)

    inv = parse_inventory(Path(args.inventory).read_text(encoding="utf-8"))
    diagram = parse_diagram(Path(args.drawio).read_text(encoding="utf-8"))
    tables = parse_appendix(Path(args.report).read_text(encoding="utf-8"))
    defined_us = parse_defined_user_stories(Path(args.requirements).read_text(encoding="utf-8"))

    families = [args.family] if args.family else inv.families()
    problems = list(inv.problems)
    for family in families:
        problems += check_family(inv, diagram, family)
        problems += check_report(inv, tables, family, defined_us)

    for p in problems:
        print(p)
    print(f"\n{len(problems)} problem(s) in {len(families)} family/families")
    return 1 if problems else 0


if __name__ == "__main__":
    sys.exit(main())
