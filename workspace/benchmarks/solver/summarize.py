#!/usr/bin/env python3
"""Generate the markdown measurement tables from the CSV files in results/.

Usage: python3 summarize.py <results-dir>
"""
from __future__ import annotations

import csv
import glob
import os
import re
import statistics
import sys
from collections import defaultdict
from pathlib import Path


def read_csv(path: Path):
    if not path.exists():
        return []
    with path.open(newline="") as fh:
        return list(csv.DictReader(fh))


def load_seed_files(pattern: str):
    rows = []
    for path in sorted(glob.glob(pattern)):
        rows.extend(read_csv(Path(path)))
    return rows


def gap_pct(exact: float, alns: float) -> float:
    return (exact - alns) / abs(exact) * 100.0 if exact else 0.0


def reference_table(results: Path):
    print("### Exact vs ALNS on the small reference sets")
    print()
    print("| set | n | draws | ties | worst gap | mean gap | >5% |")
    print("|---|---|---|---|---|---|---|")
    over_cases = []
    for label, ex_name, al_name in [
        ("small_instances", "solver-ref-small-exact.csv", "solver-ref-small-alns.csv"),
        ("small_instances_day2", "solver-ref-small2-exact.csv", "solver-ref-small2-alns.csv"),
    ]:
        exact = {r["instance"]: r for r in read_csv(results / ex_name)}
        alns = {r["instance"]: r for r in read_csv(results / al_name)}
        by_size = defaultdict(list)
        for inst in sorted(set(exact) & set(alns)):
            size = int(re.search(r"_n(\d+)_", inst).group(1))
            gap = gap_pct(float(exact[inst]["l1"]), float(alns[inst]["l1"]))
            by_size[size].append((inst, gap))
            if gap > 5.0 + 1e-9:
                over_cases.append((inst, gap, exact[inst]["l1"], alns[inst]["l1"]))
        for size in sorted(by_size):
            rows = by_size[size]
            ties = sum(1 for _, gap in rows if abs(gap) < 1e-6)
            print(
                f"| `{label}` | {size} | {len(rows)} | {ties} | "
                f"{max(g for _, g in rows):.4f}% | {statistics.mean(g for _, g in rows):.4f}% | "
                f"{sum(1 for _, g in rows if g > 5.0 + 1e-9)} |"
            )
    print()
    if over_cases:
        print("Cases above 5%: " + "; ".join(
            f"`{inst}` gap {gap:.4f}% (exact {exact}, ALNS {alns})"
            for inst, gap, exact, alns in over_cases
        ))
    else:
        print("Cases above 5%: none.")
    print()


def cap_for(n: int, days: int) -> int:
    return max(1500, min(5000, 40 * n * days))


def baseline_table(results: Path, title: str, pattern: str):
    rows = load_seed_files(str(results / pattern))
    if not rows:
        return
    print(f"### {title}")
    print()
    print("| instances | places | days | runs | mean L1 | mean L2 | mean wall | max wall | iteration cap | 10 s clock |")
    print("|---|---|---|---|---|---|---|---|---|---|")
    groups = defaultdict(list)
    for row in rows:
        groups[(int(row["n_pois"]), int(row["days"]))].append(row)
    for (n, days), group in sorted(groups.items()):
        cap = cap_for(n, days)
        self_ended = sum(1 for row in group if int(row["iterations"]) >= cap)
        timed = len(group) - self_ended
        walls = [float(row["wall_ms"]) / 1000.0 for row in group]
        print(
            f"| {len({r['instance'] for r in group})} | {n} | {days} | {len(group)} | "
            f"{statistics.mean(float(r['l1']) for r in group):.9f} | "
            f"{statistics.mean(float(r['l2']) for r in group):.6f} | "
            f"{statistics.mean(walls):.3f} s | {max(walls):.3f} s | {self_ended} | {timed} |"
        )
    print()


def k3_table(results: Path, title: str, pattern: str):
    rows = load_seed_files(str(results / pattern))
    if not rows:
        return
    print(f"### {title}")
    print()
    print("| places | days | runs | all 3 plans | shortfall | mean wall | max wall | iterations range |")
    print("|---|---|---|---|---|---|---|---|")
    groups = defaultdict(list)
    for row in rows:
        groups[(int(row["n_pois"]), int(row["days"]))].append(row)
    for (n, days), group in sorted(groups.items()):
        full = sum(1 for row in group if int(row["plans"]) == 3)
        walls = [float(row["wall_ms"]) / 1000.0 for row in group]
        iters = [int(row["iterations"]) for row in group if row["iterations"] != ""]
        it_range = f"{min(iters)}-{max(iters)}" if iters else ""
        print(
            f"| {n} | {days} | {len(group)} | {full} | {len(group) - full} | "
            f"{statistics.mean(walls):.3f} s | {max(walls):.3f} s | {it_range} |"
        )
    print()


def rust_vs_python(results: Path):
    python = read_csv(results / "python-pilot-alns.csv")
    if not python:
        return
    rust = {}
    for path in sorted(glob.glob(str(results / "solver-baseline-alns-s*.csv"))):
        seed = int(os.path.basename(path).split("-s")[-1].split(".")[0])
        for row in read_csv(Path(path)):
            rust[(row["instance"], seed)] = row
    py = {(row["instance"], int(row["seed"])): row for row in python}
    keys = sorted(set(rust) & set(py))
    print("### Rust vs Python on the pilot instances")
    print()
    print("| places | pairs | Rust mean L1 | Python mean L1 | Rust better / worse | mean (Py-Rust)/Py | Rust wall mean/max | Python wall mean/max | Rust iters | Python iters |")
    print("|---|---|---|---|---|---|---|---|---|---|")
    for size in (20, 40, 60):
        ks = [k for k in keys if f"_n{size}_" in k[0]]
        if not ks:
            continue
        rl = statistics.mean(float(rust[k]["l1"]) for k in ks)
        pl = statistics.mean(float(py[k]["l1"]) for k in ks)
        wins = sum(1 for k in ks if float(rust[k]["l1"]) >= float(py[k]["l1"]) - 1e-9)
        rw = [float(rust[k]["wall_ms"]) / 1000.0 for k in ks]
        pw = [float(py[k]["wall_ms"]) / 1000.0 for k in ks]
        ri = [int(rust[k]["iterations"]) for k in ks if rust[k]["iterations"] != ""]
        pi = [int(py[k]["iterations"]) for k in ks if py[k]["iterations"] != ""]
        print(
            f"| {size} | {len(ks)} | {rl:.9f} | {pl:.9f} | {wins} / {len(ks) - wins} | "
            f"{(pl - rl) / pl * 100:+.3f}% | {statistics.mean(rw):.3f}/{max(rw):.3f} s | "
            f"{statistics.mean(pw):.3f}/{max(pw):.3f} s | {statistics.mean(ri):.0f} | {statistics.mean(pi):.0f} |"
        )
    print()
    print("Positive `(Py-Rust)/Py` means Rust is worse; L1 is maximised.")
    print()


def main() -> None:
    results = Path(sys.argv[1] if len(sys.argv) > 1 else "workspace/benchmarks/results")
    reference_table(results)
    baseline_table(results, "Production baseline (k=1, 10 s, seeds 1-5)", "solver-baseline-alns-s*.csv")
    baseline_table(results, "Extended baseline: 5 and 7 days at 60 places (k=1, 10 s)", "solver-long-alns-s*.csv")
    k3_table(results, "Production baseline with k=3 diverse plans (10 s)", "solver-k3-alns-s*.csv")
    k3_table(results, "Extended baseline with k=3 diverse plans (10 s)", "solver-long-k3-alns-s*.csv")
    rust_vs_python(results)


if __name__ == "__main__":
    main()
