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


class TestMatrixOverrideConsistency(CLIMixin, unittest.TestCase):
    """MAJOR-7 regression: a matrix override defines BOTH travel time and the
    effective distance used by money cost (SPEC_CORE S2), in the evaluator and
    the independent checker alike. The overrides here deliberately disagree
    with haversine so a haversine-cost code path cannot pass by accident."""

    def _instance(self):
        return {
            "schema": "spip-instance/1", "id": "mtx_override_test",
            "provenance": {"synthetic": True},
            "config": {"days": 1, "day_start_abs": [480], "day_budget": [780],
                       "money_budget": 500.0, "k_alternatives": 1, "min_diversity": 0.0,
                       "lambda_day": 0.5, "lambda_member": 1.0,
                       "cost_weight_money": 0.002, "cost_weight_time": 0.001,
                       "travel_mode": "cart"},
            "party": {"members": [{"id": "h1", "weight": 1.0}],
                      "normalizers": {"h1": 10.0}, "fatigue_limit": None},
            "travel": {"modes": {"cart": {"speed_kmh": 60.0, "cost_per_km": 2.0,
                                          "cost_kind": "flat", "fatigue_per_min": 0.0}},
                       "buckets": [[0, 1440, 1.0]],
                       # override: 30 base minutes each way => implied distance
                       # 30 min * 60 km/h / 60 = 30 km => arc cost 2.0*30 = 60/leg
                       "matrix": {"b|q1": 30.0, "q1|b": 30.0}},
            "places": [
                {"id": "b", "name": "Base", "kind": "base", "lat": 21.0000, "lon": 105.0000,
                 "duration": 0, "fee": 0.0, "fee_kind": "shared", "windows": {},
                 "values": {"h1": 0.0}},
                {"id": "q1", "name": "POI", "kind": "poi", "lat": 21.0010, "lon": 105.0000,
                 "duration": 45, "fee": 5.0, "fee_kind": "shared",
                 "windows": {"1": [[480, 1200]]}, "values": {"h1": 5.0}}],
            "start_base": "b", "lodging_cost": {"b": 10.0}, "end_base_fixed": "b"}

    def test_matrix_drives_cost_and_passes_checker(self):
        with tempfile.TemporaryDirectory() as td:
            ipath = os.path.join(td, "m.json")
            with open(ipath, "w") as fh:
                json.dump(self._instance(), fh)
            out = self.solve(ipath, method="exact", seed=1)
            plan = out["plans"][0]
            self.assertEqual(sum(len(d["visits"]) for d in plan["days"]), 1)
            obj = plan["objective"]
            # money = fee(shared, x1) + 2 legs x (2.0 units/km x 30 km) + lodging
            self.assertAlmostEqual(obj["money"], 5.0 + 2 * (2.0 * 30.0) + 10.0, places=9,
                                   msg="arc cost must come from the override-implied distance")
            self.assertAlmostEqual(obj["travel_minutes"], 60.0, places=6)
            opath = os.path.join(td, "o.json")
            with open(opath, "w") as fh:
                json.dump(out, fh)
            r = self.check(ipath, opath)
            self.assertEqual(r.returncode, 0, r.stdout[:400])


class TestEmptyDayRelocation(CLIMixin, unittest.TestCase):
    """MINOR-1 regression: an empty day MAY relocate directly from one base to
    another (b_{d-1} -> b_d, zero visits), charged to the day horizon."""

    def _instance(self):
        return {
            "schema": "spip-instance/1", "id": "two_base_test",
            "provenance": {"synthetic": True},
            "config": {"days": 2, "day_start_abs": [480, 1920], "day_budget": [780, 780],
                       "money_budget": 8000.0, "k_alternatives": 1, "min_diversity": 0.0,
                       "lambda_day": 0.5, "lambda_member": 1.0,
                       "cost_weight_money": 0.002, "cost_weight_time": 0.001,
                       "travel_mode": "walk"},
            "party": {"members": [{"id": "h1", "weight": 1.0}],
                      "normalizers": {"h1": 10.0}, "fatigue_limit": None},
            "travel": {"modes": {"walk": {"speed_kmh": 4.5, "cost_per_km": 0.0,
                                          "cost_kind": "flat", "fatigue_per_min": 0.04}},
                       "buckets": [[0, 1440, 1.0]], "matrix": None},
            "places": [
                {"id": "b1", "name": "Base1", "kind": "base", "lat": 21.0285, "lon": 105.8542,
                 "duration": 0, "fee": 0.0, "fee_kind": "shared", "windows": {},
                 "values": {"h1": 0.0}},
                {"id": "b2", "name": "Base2", "kind": "base", "lat": 21.0600, "lon": 105.8900,
                 "duration": 0, "fee": 0.0, "fee_kind": "shared", "windows": {},
                 "values": {"h1": 0.0}},
                {"id": "q1", "name": "POI", "kind": "poi", "lat": 21.0300, "lon": 105.8560,
                 "duration": 45, "fee": 1.0, "fee_kind": "shared",
                 "windows": {"1": [[540, 1080]]}, "values": {"h1": 5.0}}],
            "start_base": "b1", "lodging_cost": {"b1": 50.0, "b2": 60.0},
            "end_base_fixed": None}

    def test_empty_day_relocation_validates(self):
        with tempfile.TemporaryDirectory() as td:
            ipath = os.path.join(td, "tb.json")
            with open(ipath, "w") as fh:
                json.dump(self._instance(), fh)
            # hand-build the relocation plan via the evaluator (canonical times)
            from spip.schema import load_instance
            from spip.evaluate import Evaluator, plan_to_json
            inst = load_instance(ipath)
            ev = Evaluator(inst)
            b1 = inst.place_index["b1"]; b2 = inst.place_index["b2"]
            q1 = inst.place_index["q1"]
            # day 1: visit q1, end at b1; day 2: EMPTY relocation b1 -> b2
            res = ev.evaluate([(q1,), tuple()], [b1, b2])
            self.assertTrue(res.feasible, res.violations)
            self.assertAlmostEqual(res.money, 1.0 + 50.0 + 60.0, places=9)
            out = {"schema": "spip-output/1", "instance_id": inst.iid,
                   "plans": [plan_to_json(inst, [(q1,), tuple()], [b1, b2], res,
                                          solver="exact", seed=0)],
                   "metadata": {"method": "exact", "seed": 0, "k": 1, "min_diversity": 0.0,
                                "lambda_day": 0.5, "lambda_member": 1.0,
                                "diversity_satisfied": True, "status": "ok"}}
            opath = os.path.join(td, "o.json")
            with open(opath, "w") as fh:
                json.dump(out, fh)
            r = self.check(ipath, opath)
            self.assertEqual(r.returncode, 0, r.stdout[:600])
            # and the exact solver finds a feasible plan on this open-base instance
            doc = self.solve(ipath, method="exact", seed=1)
            self.assertEqual(doc["metadata"]["status"], "ok")
            r2 = self.check(ipath, os.path.join(td, "o2.json")) if False else None
            # checker on solver output:
            opath2 = os.path.join(td, "o2.json")
            with open(opath2, "w") as fh:
                json.dump(doc, fh)
            self.assertEqual(self.check(ipath, opath2).returncode, 0)


class TestLocalLexicographic(CLIMixin, unittest.TestCase):
    """MAJOR-3 regression: the local-search baseline accepts lexicographically and
    therefore never returns below its greedy seed on the primary objective."""

    def test_local_never_below_greedy_on_L1(self):
        from spip.schema import load_instance
        from spip.greedy import greedy_solve
        from spip.localsearch import local_search_solve
        for path, seeds in ((SMOKE, (0, 1, 7)),):
            inst = load_instance(path)
            for s in seeds:
                _gr, _geb, gev = greedy_solve(inst, seed=s)
                _lr, _leb, lev = local_search_solve(inst, seed=s)
                self.assertGreaterEqual(lev.L1, gev.L1 - 1e-9,
                                        f"{path} seed {s}: local L1 {lev.L1} < greedy {gev.L1}")
                # and if L1 ties, L2 must not be worse (lexicographic property)
                if abs(lev.L1 - gev.L1) <= 1e-9:
                    self.assertLessEqual(lev.L2, gev.L2 + 1e-9)
        # plus two generated cells
        import gen_small
        for (n, d) in ((6, 2), (7, 1)):
            raw = gen_small.gen_small(n, d, 2, 11)
            with tempfile.TemporaryDirectory() as td:
                ipath = os.path.join(td, "g.json")
                with open(ipath, "w") as fh:
                    json.dump(raw, fh)
                inst = load_instance(ipath)
                _gr, _geb, gev = greedy_solve(inst, seed=11)
                _lr, _leb, lev = local_search_solve(inst, seed=11)
                self.assertGreaterEqual(lev.L1, gev.L1 - 1e-9)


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
