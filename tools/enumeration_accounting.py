#!/usr/bin/env python3
"""Enumeration-unit accounting (revision-2 M10 evidence).

Two counters, kept separate:
  * U1(n) = sum_m C(n,m) e(m), e(m) = sum_{j=1..m} m!/(m-j)!  -- cache-cold
    prefix expansions ("perm nodes") worst case at |B| = 1, D = 1; U2 = 2*U1 on
    the small grid (day-cache key includes the day, and day-2 windows are the
    +1440 shifts of day-1's, so every set is solved twice).
  * Leaf evaluations: D=1: sum_m C(n,m) m! = floor(e*n!) (n >= 1);
    D=2: sum_m (m+1)! C(n,m) = n*n!*S_n + 1 with S_n = sum_{k<=n} 1/k!.

Prints the four U1 cells (5232 / 37072 / 297600 / 26812160), the measured
perm-node means from e1_exact.csv, the leaf closed forms, and the exact
2.0000x d2/d1 node ratio per instance pair.
"""

from __future__ import annotations

import csv
import math
import os
import re
import sys

REPO = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))


def e_exp(m):
    return sum(math.factorial(m) // math.factorial(m - j) for j in range(1, m + 1))


def U1(n):
    return sum(math.comb(n, m) * e_exp(m) for m in range(n + 1))


def leaf_d1(n):
    return sum(math.comb(n, m) * math.factorial(m) for m in range(n + 1))


def leaf_d2(n):
    return sum((m + 1) * math.factorial(m) * math.comb(n, m) for m in range(n + 1))


def leaf_d2_closed(n):
    S_n = sum(1 / math.factorial(k) for k in range(n + 1))
    return n * math.factorial(n) * S_n + 1


def main():
    print("n | U1(n) (perm-node worst case) | floor(e*n!) D1 | leaf | n*n!*S_n+1 D2 | leaf")
    for n in (6, 7, 8, 10):
        print(f"{n:2d} | {U1(n):10d} | {math.floor(math.e * math.factorial(n)):12d} = {leaf_d1(n)}"
              f" | {leaf_d2(n):12.4f} = {leaf_d2_closed(n)}")
    # measured perm nodes vs U1/U2 and the exact 2.0000x ratio
    path = os.path.join(REPO, "experiments", "out", "e1_exact.csv")
    rows = list(csv.DictReader(open(path)))
    pat = re.compile(r"small_n(\d+)_d(\d)_p2_s(\d+)$")
    per_inst = {}
    for r in rows:
        if r["method"] != "exact":
            continue
        n, d, s = (int(x) for x in pat.match(r["instance"]).groups())
        per_inst[(n, d, s)] = int(float(r["perm_nodes"]))
    means = {}
    for (n, d, s), v in per_inst.items():
        means.setdefault((n, d), []).append(v)
    print("\nmeasured perm-node cell means vs U1/U2 bounds:")
    for (n, d), v in sorted(means.items()):
        bound = U1(n) * (2 if d == 2 else 1)
        print(f"  n={n} D={d}: mean {sum(v)/len(v):9.1f}  max {max(v):9d}  bound U{d} = {bound}")
    ratios = [per_inst[(n, 2, s)] / per_inst[(n, 1, s)]
              for (n, d, s) in per_inst if d == 2 and (n, 1, s) in per_inst]
    print(f"d2/d1 perm-node ratio per instance pair: min {min(ratios):.4f} "
          f"max {max(ratios):.4f} over {len(ratios)} pairs")
    assert all(r == 2.0 for r in ratios), "2.0000x regularity broken"
    assert ((U1(6), U1(7), U1(8), U1(10)) == (5232, 37072, 297600, 26812160)), "U1 cells"
    print("U1 cells and the exact 2.0000x ratio reproduce -- OK")
    return 0


if __name__ == "__main__":
    raise SystemExit(main())
