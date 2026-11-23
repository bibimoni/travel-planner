"""Render each page of eerd-harmotrek.drawio to report/Pictures/eerd/<n>.png.

Uses headless Microsoft Edge and the diagrams.net viewer script (needs network),
then trims the white border with Pillow.

Usage: python scripts/eerd/render_png.py [page-number ...]
"""
import json
import re
import subprocess
import sys
import tempfile
from pathlib import Path

from PIL import Image, ImageChops

Image.MAX_IMAGE_PIXELS = None   # the overview page is large on purpose

ROOT = Path(__file__).resolve().parents[2]
SRC = ROOT / "docs" / "UML" / "diagrams" / "eerd-harmotrek.drawio"
OUT = ROOT / "report" / "Pictures" / "eerd"
EDGE = r"C:\Program Files (x86)\Microsoft\Edge\Application\msedge.exe"
VIEWER = "https://viewer.diagrams.net/js/viewer-static.min.js"
SLUGS = ["eerd-0-tong-quan", "eerd-1-tai-khoan", "eerd-2-nhom-hoi-thoai", "eerd-3-tin-nhan", "eerd-4-yeu-cau",
         "eerd-5-dia-diem", "eerd-6-lich-trinh", "eerd-7-khoan-chi", "eerd-8-quy-quyet-toan"]


def bounds(diagram_xml):
    xs, ys = [], []
    for m in re.finditer(r'<mxGeometry x="([-\d.]+)" y="([-\d.]+)" width="([\d.]+)" '
                         r'height="([\d.]+)"', diagram_xml):
        x, y, w, h = map(float, m.groups())
        xs += [x, x + w]
        ys += [y, y + h]
    for m in re.finditer(r'<mxPoint x="([-\d.]+)" y="([-\d.]+)"/>', diagram_xml):  # waypoints
        xs.append(float(m.group(1)))
        ys.append(float(m.group(2)))
    return min(xs), min(ys), max(xs), max(ys)


def render(idx, diagram_xml, tmp):
    x0, y0, x1, y1 = bounds(diagram_xml)
    w, h = int(x1 - x0) + 120, int(y1 - y0) + 120
    mxfile = f'<mxfile>{diagram_xml}</mxfile>'
    cfg = {"highlight": "#0000ff", "nav": False, "resize": False, "toolbar": "",
           "lightbox": False, "border": 20, "xml": mxfile}
    html = (f'<!doctype html><html><head><meta charset="utf-8"><style>body{{margin:0;'
            f'background:#fff}}</style></head><body>'
            f'<div class="mxgraph" data-mxgraph=\'{json.dumps(cfg).replace("&", "&amp;").replace(chr(39), "&#39;")}\'></div>'
            f'<script src="{VIEWER}"></script></body></html>')
    page = tmp / f"p{idx}.html"
    page.write_text(html, encoding="utf-8")
    shot = tmp / f"p{idx}.png"
    # Headless Edge cuts very large screenshots short, so big pages drop to 1.5x.
    scale = 2 if w * h < 12_000_000 else 1.5
    subprocess.run([EDGE, "--headless=new", "--disable-gpu", "--hide-scrollbars",
                    f"--force-device-scale-factor={scale}", f"--window-size={w},{h}",
                    "--virtual-time-budget=15000", f"--screenshot={shot}", page.as_uri()],
                   check=True, capture_output=True, timeout=120)
    img = Image.open(shot).convert("RGB")
    bg = Image.new("RGB", img.size, (255, 255, 255))
    box = ImageChops.difference(img, bg).getbbox()
    if box:
        pad = 30
        img = img.crop((max(box[0] - pad, 0), max(box[1] - pad, 0),
                        min(box[2] + pad, img.width), min(box[3] + pad, img.height)))
    OUT.mkdir(parents=True, exist_ok=True)
    dest = OUT / f"{SLUGS[idx]}.png"
    img.save(dest, optimize=True)
    return dest, img.size


def main():
    xml = SRC.read_text(encoding="utf-8")
    diagrams = re.findall(r"<diagram .*?</diagram>", xml, flags=re.S)
    want = [int(a) - 1 for a in sys.argv[1:]] or range(len(diagrams))
    with tempfile.TemporaryDirectory() as t:
        for i in want:
            dest, size = render(i, diagrams[i], Path(t))
            print(f"{dest.relative_to(ROOT)} {size[0]}x{size[1]}")


if __name__ == "__main__":
    main()
