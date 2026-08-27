"""Lead-authored smoke/regression suite for spip (companion B2's independent
oracle suite is complementary; shared coverage is intentional).

Run from repo root:  python3 -m unittest discover -s tests -t . -v
"""

from __future__ import annotations

import copy
import json
import os
import subprocess
import sys
import tempfile
import unittest

REPO = os.path.dirname(os.path.dirname(os.path.abspath(__file__)))
sys.path.insert(0, REPO)
sys.path.insert(0, os.path.join(REPO, "experiments"))

SMOKE = os.path.join(REPO, "data", "smoke_instance.json")


def run_cli(*args):
    return subprocess.run([sys.executable, "-m"] + list(args),
                          cwd=REPO, capture_output=True, text=True)


class CLIMixin:
    def solve(self, instance_path, method="alns", seed=7, extra=()):
        with tempfile.TemporaryDirectory() as td:
            out = os.path.join(td, "out.json")
            r = run_cli("spip.solve", "--instance", instance_path, "--method", method,
                        "--seed", str(seed), "--out", out, *extra)
            self.assertEqual(r.returncode, 0, f"solve failed: {r.stderr[-500:]}")
            with open(out) as fh:
                return json.load(fh)

    def check(self, instance_path, output_path):
        return run_cli("spip.check", instance_path, output_path)


class TestCheckerViolations(CLIMixin, unittest.TestCase):
    """The independent checker must pass genuine plans and catch planted ones."""

    def _solve_to_disk(self, td):
        out = os.path.join(td, "out.json")
        r = run_cli("spip.solve", "--instance", SMOKE, "--method", "exact",
                    "--seed", "7", "--out", out)
        self.assertEqual(r.returncode, 0, r.stderr[-300:])
        return out

    def test_good_plan_passes(self):
        with tempfile.TemporaryDirectory() as td:
            out = self._solve_to_disk(td)
            r = self.check(SMOKE, out)
            self.assertEqual(r.returncode, 0, r.stdout[:400])
            self.assertTrue(json.loads(r.stdout)["feasible"])

    def _mutated(self, td, fn):
        out = self._solve_to_disk(td)
        with open(out) as fh:
            doc = json.load(fh)
        fn(doc)
        bad = os.path.join(td, "bad.json")
        with open(bad, "w") as fh:
            json.dump(doc, fh)
        return bad

    def test_planted_window_violation_caught(self):
        with tempfile.TemporaryDirectory() as td:
            def mut(doc):
                v = doc["plans"][0]["days"][0]["visits"][0]
                v["start"] -= 120  # service starts before any window opens
                v["depart"] -= 120
            r = self.check(SMOKE, self._mutated(td, mut))
            self.assertEqual(r.returncode, 1)
            cids = [x["constraint"] for x in json.loads(r.stdout)["violations"]]
            self.assertIn("F3", cids)

    def test_planted_time_inconsistency_caught(self):
        with tempfile.TemporaryDirectory() as td:
            def mut(doc):
                day = doc["plans"][0]["days"][0]
                if len(day["visits"]) >= 2:
                    day["visits"][1]["arrive"] -= 45  # arrive before travel allows
            r = self.check(SMOKE, self._mutated(td, mut))
            self.assertEqual(r.returncode, 1)
            self.assertIn("F3", [x["constraint"] for x in json.loads(r.stdout)["violations"]])

    def test_planted_double_visit_caught(self):
        with tempfile.TemporaryDirectory() as td:
            def mut(doc):
                day = doc["plans"][0]["days"][0]
                day["visits"].append(dict(day["visits"][0]))
            r = self.check(SMOKE, self._mutated(td, mut))
            self.assertEqual(r.returncode, 1)
            self.assertIn("F1", [x["constraint"] for x in json.loads(r.stdout)["violations"]])

    def test_planted_objective_mismatch_caught(self):
        with tempfile.TemporaryDirectory() as td:
            def mut(doc):
                doc["plans"][0]["objective"]["money"] += 1.0  # honest plans recompute exactly
            r = self.check(SMOKE, self._mutated(td, mut))
            self.assertEqual(r.returncode, 1)
            self.assertIn("OBJ", [x["constraint"] for x in json.loads(r.stdout)["violations"]])


class TestExactAndN1(CLIMixin, unittest.TestCase):
    """Exact small-instance agreement and the N=1 group-equivalence."""

    def test_exact_matches_bruteforce_and_n1_semantics(self):
        # hand-build a 4-POI single-member twin of the smoke instance
        with open(SMOKE) as fh:
            inst = json.load(fh)
        inst["id"] = "smoke_n1_test"
        inst["party"]["members"] = [{"id": "h1", "weight": 1.0}]
        inst["party"]["normalizers"] = {"h1": 30.0}
        inst["party"]["fatigue_limit"] = {"h1": 20.0}
        for p in inst["places"]:
            p["values"] = {"h1": p["values"]["h1"]}
            if "accessible" in p:
                p["accessible"] = {"h1": p["accessible"].get("h1", True)}
        with tempfile.TemporaryDirectory() as td:
            ipath = os.path.join(td, "n1.json")
            with open(ipath, "w") as fh:
                json.dump(inst, fh)
            out = self.solve(ipath, method="exact", seed=1)
            plan = out["plans"][0]
            obj = plan["objective"]
            # Expected values below were computed ONCE by a brute-force script that shares no
            # code with spip (full enumeration of day assignments x per-day permutations with
            # hand-rolled travel/window/fatigue replay): L1* = 2.1666666666666667, visiting all
            # five POIs on day 1, money 76.0 = 56.0 fees + 2 nights x 10.0 lodging (F5 charges
            # the lodging of every day d=1..D, including the final night — a first version of
            # this brute force under-charged the empty day's night), day 2 empty. It is a
            # fixture, not a tautology: any regression in the exact solver breaks this test
            # against independently derived numbers.
            self.assertAlmostEqual(obj["L1"], 2.1666666666666667, places=9)
            self.assertAlmostEqual(obj["money"], 76.0, places=9)
            self.assertEqual(obj["nu"], obj["V"]["h1"])  # nu == V for single member
            self.assertEqual(len(obj["per_day_utility"]), 2)
            d2 = plan["days"][1]
            self.assertEqual(d2["visits"], [])  # the optimum concentrates on day 1 here

    def test_exact_flags_complete(self):
        with tempfile.TemporaryDirectory() as td:
            out = os.path.join(td, "o.json")
            r = run_cli("spip.solve", "--instance", SMOKE, "--method", "exact",
                        "--seed", "1", "--out", out)
            self.assertEqual(r.returncode, 0, r.stderr[-300:])
            with open(out) as fh:
                doc = json.load(fh)
            self.assertTrue(doc["plans"][0]["objective"]["lexicographic_optimal"])
            self.assertTrue(doc["metadata"]["complete"])


class TestObjectiveFairness(CLIMixin, unittest.TestCase):
    def test_lambda_member_direction(self):
        out_low = self.solve(SMOKE, method="exact", seed=1, extra=("--lambda-member", "0.0"))
        out_high = self.solve(SMOKE, method="exact", seed=1, extra=("--lambda-member", "4.0"))
        nu_low = out_low["plans"][0]["objective"]["nu"]
        nu_high = out_high["plans"][0]["objective"]["nu"]
        self.assertGreaterEqual(nu_high + 1e-9, nu_low - 1e-9,
                                "raising lambda_member must not decrease worst-member utility "
                                "at the exact optimum")
        # L1 must remain exactly the declared aggregation of its components
        o = out_high["plans"][0]["objective"]
        expected = (sum(0.5 * v for v in o["V"].values())
                    + 0.5 * o["mu"] + 4.0 * o["nu"])
        self.assertAlmostEqual(o["L1"], expected, places=9,
                               msg="L1 must equal sum wV + lambda_D*mu + lambda_H*nu")


class TestJaccard(unittest.TestCase):
    def test_unit_cases_and_pair_semantics(self):
        from spip.diversity import jaccard_distance
        self.assertEqual(jaccard_distance(set(), set()), 0.0)
        A = {("a", 1), ("b", 2)}
        B = {("a", 1), ("b", 2)}
        self.assertEqual(jaccard_distance(A, B), 0.0)   # same (place,day) set
        C = {("b", 1), ("a", 2)}
        self.assertEqual(jaccard_distance(A, C), 1.0)   # day-swapped: disjoint
        D = {("a", 1)}
        self.assertAlmostEqual(jaccard_distance(A, D), 1 - 1 / 2)
        E = {("a", 1), ("b", 2), ("c", 1)}
        self.assertAlmostEqual(jaccard_distance(A, E), 1 - 2 / 3)


class TestDeterminism(CLIMixin, unittest.TestCase):
    def test_alns_byte_deterministic(self):
        a = self.solve(SMOKE, method="alns", seed=42)
        b = self.solve(SMOKE, method="alns", seed=42)

        def strip(doc):
            doc = copy.deepcopy(doc)
            doc["metadata"].pop("timestamp_utc", None)
            doc["metadata"].pop("wall_time_s", None)
            for s in doc["metadata"].get("per_plan_stats", []):
                s.pop("wall_time_s", None)
            return doc

        self.assertEqual(json.dumps(strip(a), sort_keys=True),
                         json.dumps(strip(b), sort_keys=True))


class TestDiversity(CLIMixin, unittest.TestCase):
    def test_exact_k3_floor(self):
        out = self.solve(SMOKE, method="exact", seed=7, extra=("--k", "3", "--dmin", "0.4"))
        self.assertTrue(out["metadata"]["diversity_satisfied"])
        self.assertEqual(len(out["plans"]), 3)
        from spip.diversity import assignment_pairs, jaccard_distance
        sets = [assignment_pairs(p) for p in out["plans"]]
        for i in range(3):
            for j in range(i + 1, 3):
                self.assertGreaterEqual(jaccard_distance(sets[i], sets[j]), 0.4 - 1e-9)


if __name__ == "__main__":
    unittest.main()
