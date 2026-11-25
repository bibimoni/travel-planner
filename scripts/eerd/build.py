"""Build eerd/eerd.drawio (one page per diagram) from the page modules in this folder.

Usage: python3 scripts/eerd/build.py [--out FILE] [page_module ...]
"""
import importlib
import pathlib
import sys

HERE = pathlib.Path(__file__).resolve().parent
sys.path.insert(0, str(HERE))
from eerd_lib import write  # noqa: E402

PAGES = ['page0_tong_quan', 'page1_tai_khoan', 'page2_nhom_hoi_thoai', 'page3_tin_nhan', 'page4_yeu_cau',
         'page5_dia_diem', 'page6_lich_trinh', 'page7_khoan_chi', 'page8_quy_quyet_toan']

if __name__ == '__main__':
    args = sys.argv[1:]
    out = HERE.parents[1] / 'eerd' / 'eerd.drawio'
    if '--out' in args:
        i = args.index('--out')
        out = pathlib.Path(args[i + 1])
        del args[i:i + 2]
    only = args
    pages = []
    for mod in PAGES:
        if only and mod not in only:
            continue
        if not (HERE / f'{mod}.py').exists():
            print(f'skip {mod} (not written yet)')
            continue
        pages.append(importlib.import_module(mod).build())
    write(pages, out)
    print(f'wrote {out} with {len(pages)} page(s): ' + ', '.join(p.name for p in pages))
