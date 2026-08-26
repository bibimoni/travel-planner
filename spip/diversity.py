"""K-diversity: Jaccard distance over (place, day) assignment pairs (SPEC_CORE §4-F9, §6)."""

from __future__ import annotations

EPS = 1e-9


def jaccard_distance(a: set, b: set) -> float:
    """Jaccard distance over sets of (place_id, day) pairs. Delta(empty,empty) := 0."""
    if not a and not b:
        return 0.0
    union = a | b
    if not union:
        return 0.0
    return 1.0 - len(a & b) / len(union)


def assignment_pairs(plan: dict) -> set:
    """{(place_id, day)} of a spip-plan/1 dict."""
    out = set()
    for drec in plan["days"]:
        d = int(drec["day"])
        for v in drec["visits"]:
            out.add((v["place"], d))
    return out


def pairwise_ok(plans: list, d_min: float) -> bool:
    """True iff every pair of plans satisfies the Jaccard floor."""
    sets = [assignment_pairs(p) for p in plans]
    for i in range(len(sets)):
        for j in range(i + 1, len(sets)):
            if jaccard_distance(sets[i], sets[j]) < d_min - EPS:
                return False
    return True


def min_pairwise_distance(plans: list) -> float:
    """Minimum pairwise Jaccard distance across a plan list (1.0 for < 2 plans)."""
    sets = [assignment_pairs(p) for p in plans]
    best = 1.0
    for i in range(len(sets)):
        for j in range(i + 1, len(sets)):
            best = min(best, jaccard_distance(sets[i], sets[j]))
    return best
