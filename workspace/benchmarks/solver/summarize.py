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


def small_grid_table(results: Path):
    exact = {r["instance"]: r for r in read_csv(results / "solver-small-exact.csv")}
    if not exact:
        return
    gaps = []
    for path in sorted(results.glob("solver-small-alns-s*.csv")):
        for row in read_csv(path):
            if row["instance"] in exact:
                gaps.append(gap_pct(float(exact[row["instance"]]["l1"]), float(row["l1"])))
    if not gaps:
        return
    ties = sum(1 for gap in gaps if abs(gap) < 1e-6)
    print("### Original 6-instance small grid (exact vs ALNS seeds 1-5)")
    print()
    print("| instances | pairs | ties | worst gap | mean gap |")
    print("|---|---|---|---|---|")
    print(f"| {len(exact)} | {len(gaps)} | {ties} | {max(gaps):.4f}% | {statistics.mean(gaps):.4f}% |")
    print()


def read_iteration_config() -> tuple[int, int, int]:
    path = Path(__file__).resolve().parents[2] / "config" / "worker" / "config.yaml"
    text = path.read_text()
    values = {}
    for key in ("min_iterations", "max_iterations", "iterations_per_poi_day"):
        match = re.search(rf"^\s*{key}:\s*(\d+)\s*$", text, re.MULTILINE)
        if not match:
            raise SystemExit(f"missing solver.{key} in {path}")
        values[key] = int(match.group(1))
    return values["min_iterations"], values["max_iterations"], values["iterations_per_poi_day"]


def cap_for(n: int, days: int, cfg: tuple[int, int, int]) -> int:
    low, high, per_day = cfg
    return max(low, min(high, per_day * n * days))


def baseline_table(results: Path, title: str, pattern: str, cfg: tuple[int, int, int]):
    rows = load_seed_files(str(results / pattern))
    if not rows:
        print(f"### {title}\n\n(no rows for `{pattern}`)\n")
        return
    print(f"### {title}")
    print()
    print("| instances | places | days | runs | mean L1 | mean L2 | mean wall | max wall | mean attempts | final attempt at cap | final attempt cut by clock |")
    print("|---|---|---|---|---|---|---|---|---|---|---|")
    groups = defaultdict(list)
    for row in rows:
        groups[(int(row["n_pois"]), int(row["days"]))].append(row)
    for (n, days), group in sorted(groups.items()):
        cap = cap_for(n, days, cfg)
        self_ended = sum(1 for row in group if int(row["iterations"]) >= cap)
        timed = len(group) - self_ended
        walls = [float(row["wall_ms"]) / 1000.0 for row in group]
        attempts = [int(row["attempts"]) for row in group if row.get("attempts", "") != ""]
        mean_attempts = f"{statistics.mean(attempts):.1f}" if attempts else "-"
        print(
            f"| {len({r['instance'] for r in group})} | {n} | {days} | {len(group)} | "
            f"{statistics.mean(float(r['l1']) for r in group):.9f} | "
            f"{statistics.mean(float(r['l2']) for r in group):.6f} | "
            f"{statistics.mean(walls):.3f} s | {max(walls):.3f} s | {mean_attempts} | {self_ended} | {timed} |"
        )
    print()


def l1_drop(group, index: int) -> str:
    drops = []
    for row in group:
        l1s = [float(value) for value in (row.get("plan_l1s") or "").split(";") if value]
        if len(l1s) > index:
            drops.append(gap_pct(l1s[0], l1s[index]))
    return f"{statistics.mean(drops):.1f}% / {max(drops):.1f}%" if drops else "-"


def least_distance(group) -> str:
    distances = [float(row["min_distance"]) for row in group if row.get("min_distance")]
    return f"{min(distances):.3f}" if distances else "-"


def k3_table(results: Path, title: str, pattern: str):
    rows = load_seed_files(str(results / pattern))
    if not rows:
        return
    print(f"### {title}")
    print()
    print("| places | days | runs | 3 plans | 2 plans | 1 plan | mean wall | max wall | mean attempts | iterations range | plan 2 L1 below plan 1 (mean/max) | plan 3 L1 below plan 1 (mean/max) | least distance |")
    print("|---|---|---|---|---|---|---|---|---|---|---|---|---|")
    groups = defaultdict(list)
    for row in rows:
        groups[(int(row["n_pois"]), int(row["days"]))].append(row)
    for (n, days), group in sorted(groups.items()):
        counts = [sum(1 for row in group if int(row["plans"]) == k) for k in (3, 2, 1)]
        walls = [float(row["wall_ms"]) / 1000.0 for row in group]
        iters = [int(row["iterations"]) for row in group if row["iterations"] != ""]
        it_range = f"{min(iters)}-{max(iters)}" if iters else ""
        attempts = [int(row["attempts"]) for row in group if row.get("attempts", "") != ""]
        mean_attempts = f"{statistics.mean(attempts):.1f}" if attempts else "-"
        print(
            f"| {n} | {days} | {len(group)} | {counts[0]} | {counts[1]} | {counts[2]} | "
            f"{statistics.mean(walls):.3f} s | {max(walls):.3f} s | {mean_attempts} | {it_range} | "
            f"{l1_drop(group, 1)} | {l1_drop(group, 2)} | {least_distance(group)} |"
        )
    print()


def rust_vs_python(results: Path):
    python = read_csv(results / "python-pilot-alns.csv")
    if not python:
        print("### Rust vs Python on the pilot instances\n")
        print("`python-pilot-alns.csv` missing: run `import_python_results.py`.\n")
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
    print("| places | pairs | Rust mean L1 | Python mean L1 | Rust better / tied / worse | mean (Py-Rust)/Py | Rust wall mean/max | Python wall mean/max | Rust iters | Python iters |")
    print("|---|---|---|---|---|---|---|---|---|---|")
    for size in (20, 40, 60):
        ks = [k for k in keys if f"_n{size}_" in k[0]]
        if not ks:
            continue
        rl = statistics.mean(float(rust[k]["l1"]) for k in ks)
        pl = statistics.mean(float(py[k]["l1"]) for k in ks)
        better = sum(1 for k in ks if float(rust[k]["l1"]) > float(py[k]["l1"]) + 1e-9)
        worse = sum(1 for k in ks if float(rust[k]["l1"]) < float(py[k]["l1"]) - 1e-9)
        tied = len(ks) - better - worse
        rw = [float(rust[k]["wall_ms"]) / 1000.0 for k in ks]
        pw = [float(py[k]["wall_ms"]) / 1000.0 for k in ks]
        ri = [int(rust[k]["iterations"]) for k in ks if rust[k]["iterations"] != ""]
        pi = [int(py[k]["iterations"]) for k in ks if py[k]["iterations"] != ""]
        print(
            f"| {size} | {len(ks)} | {rl:.9f} | {pl:.9f} | {better} / {tied} / {worse} | "
            f"{(pl - rl) / pl * 100:+.3f}% | {statistics.mean(rw):.3f}/{max(rw):.3f} s | "
            f"{statistics.mean(pw):.3f}/{max(pw):.3f} s | {statistics.mean(ri):.0f} | {statistics.mean(pi):.0f} |"
        )
    if keys:
        rl = statistics.mean(float(rust[k]["l1"]) for k in keys)
        pl = statistics.mean(float(py[k]["l1"]) for k in keys)
        better = sum(1 for k in keys if float(rust[k]["l1"]) > float(py[k]["l1"]) + 1e-9)
        worse = sum(1 for k in keys if float(rust[k]["l1"]) < float(py[k]["l1"]) - 1e-9)
        tied = len(keys) - better - worse
        print()
        print(
            f"All pairs: {len(keys)}, Rust mean L1 {rl:.9f}, Python mean L1 {pl:.9f}, "
            f"Rust better / tied / worse {better} / {tied} / {worse}, "
            f"mean (Py-Rust)/Py {(pl - rl) / pl * 100:+.3f}%."
        )
    print()
    print("`mean (Py-Rust)/Py` compares group means; positive means Rust is worse (L1 is maximised).")
    print()


def main() -> None:
    results = Path(sys.argv[1] if len(sys.argv) > 1 else "workspace/benchmarks/results")
    cfg = read_iteration_config()
    reference_table(results)
    small_grid_table(results)
    baseline_table(results, "Production baseline (k=1, 10 s, seeds 1-5)", "solver-baseline-alns-s*.csv", cfg)
    baseline_table(results, "Extended baseline: 5 and 7 days at 60 places (k=1, 10 s)", "solver-long-alns-s*.csv", cfg)
    k3_table(results, "Production baseline with k=3 diverse plans (10 s)", "solver-k3-alns-s*.csv")
    k3_table(results, "Extended baseline with k=3 diverse plans (10 s)", "solver-long-k3-alns-s*.csv")
    rust_vs_python(results)


if __name__ == "__main__":
    main()
