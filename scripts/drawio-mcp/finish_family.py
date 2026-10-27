#!/usr/bin/env python3
"""Combine a family's page spec, its LaTeX section and its repo-copy sync.

This is the bookkeeping around build_family_page.py, not a diagram builder:
it assembles the page spec, writes it into the repo copy of the draw.io file,
and splices a prepared LaTeX section into the appendix.
"""
import argparse
import sys
import xml.etree.ElementTree as ET
from pathlib import Path

ROOT = Path(__file__).resolve().parents[2]
sys.path.insert(0, str(ROOT / "scripts" / "uc-check"))
sys.path.insert(0, str(ROOT / "scripts" / "drawio-mcp"))

import check_uc_consistency as chk      # noqa: E402
import build_family_page as bfp        # noqa: E402
import gen_usecase_diagrams as gen      # noqa: E402
import sync_page as sp                  # noqa: E402

DRAWIO = ROOT / "docs/UML/diagrams/usecasedacn.drawio"
APPENDIX = ROOT / "report/Sections/phu-luc-use-case.tex"


def write_page(family, page_id, title, out):
    text = (ROOT / "docs/UML/usecases_inventory.md").read_text(encoding="utf-8")
    inv = chk.parse_inventory(text)
    inv.source_text = text
    spec, _ = bfp.build_spec(inv, family, page_id)
    spec["page_name"] = title
    xml = gen.mxfile(spec)
    Path(out).write_text(xml, encoding="utf-8")
    return xml


def sync(xml_path, page_id):
    page = list(ET.parse(xml_path).getroot().iter("diagram"))[0]
    return sp.replace_page(str(DRAWIO), page_id, page)


def splice(family, section_path):
    """Replace the family's subsection in the appendix with section_path."""
    lines = APPENDIX.read_text(encoding="utf-8").split("\n")
    import re
    start = next(i for i, l in enumerate(lines) if l.startswith(f"\\subsection{{{family} "))
    end = next(i for i in range(start + 1, len(lines))
               if re.match(r"\\subsection\{UC-\d\d ", lines[i]))
    new = Path(section_path).read_text(encoding="utf-8")
    APPENDIX.write_text("\n".join(lines[:start]) + "\n" + new + "\n".join(lines[end:]),
                        encoding="utf-8")
    return start + 1, end


if __name__ == "__main__":
    ap = argparse.ArgumentParser()
    ap.add_argument("family")
    ap.add_argument("--page-id", required=True)
    ap.add_argument("--title", required=True)
    ap.add_argument("--out", required=True)
    ap.add_argument("--sync", action="store_true")
    ap.add_argument("--splice")
    a = ap.parse_args()
    write_page(a.family, a.page_id, a.title, a.out)
    print("wrote", a.out)
    if a.sync:
        print("synced" if sync(a.out, a.page_id) else "PAGE NOT FOUND")
    if a.splice:
        print("spliced lines", splice(a.family, a.splice))
