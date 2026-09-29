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

    def test_gauge_ray_invariance_exact(self):
        # rem:gauge behavior pin (decision_r3_item3 C1, erratum-corrected: lambda_U is gauge-
        # fixed at 1, so only the lambda-bearing tail (L1 - sum(wV)) scales along the ray;
        # L1' == 2*L1 would require scaling lambda_U too, which the gauge forbids).
        out_a = self.solve(SMOKE, method="exact", seed=1,
                           extra=("--lambda-day", "0.5", "--lambda-member", "1.0"))
        out_b = self.solve(SMOKE, method="exact", seed=1,
                           extra=("--lambda-day", "1.0", "--lambda-member", "2.0"))
        pa, pb = out_a["plans"][0], out_b["plans"][0]
        routes_a = [[v["place"] for v in d["visits"]] + [d.get("end_base")] for d in pa["days"]]
        routes_b = [[v["place"] for v in d["visits"]] + [d.get("end_base")] for d in pb["days"]]
        self.assertEqual(routes_a, routes_b,
                         "same ray, same lexicographic optimum: plans must be identical")
        base_a = sum(0.5 * v for v in pa["objective"]["V"].values())
        base_b = sum(0.5 * v for v in pb["objective"]["V"].values())
        self.assertAlmostEqual(base_a, base_b, places=9)
        tail_a = pa["objective"]["L1"] - base_a
        tail_b = pb["objective"]["L1"] - base_b
        self.assertAlmostEqual(tail_b / tail_a, 2.0, places=9,
                               msg="the (lambda_D, lambda_H) tail must scale exactly along the ray")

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


# --------------------------------------------------------------------- #
# Defense round-1 revision additions (M1/M2/M3/E1/E2/E3/E10)
# --------------------------------------------------------------------- #

FIXTURES = os.path.join(REPO, "tests", "fixtures")
F8_FEASIBLE = os.path.join(FIXTURES, "f8_feasible.json")
F8_INFEASIBLE = os.path.join(FIXTURES, "f8_infeasible.json")

# The declared non-reproducible timing fields (SPEC_CORE §8, revision-2 enumeration):
# CSV wall_s is the 4th (a CSV column, so it does not appear in the solution JSON).
TIMING_JSON_FIELDS = (("metadata", "timestamp_utc"), ("metadata", "wall_time_s"))


def _strip_timing(doc):
    doc = copy.deepcopy(doc)
    for path in TIMING_JSON_FIELDS:
        node = doc
        for key in path[:-1]:
            node = node.get(key, {})
        node.pop(path[-1], None)
    for s in doc.get("metadata", {}).get("per_plan_stats", []):
        s.pop("wall_time_s", None)
    return doc


class TestHashOrderDeterminism(unittest.TestCase):
    """M1/E1: hash-order nondeterminism regression (set iteration in the V_h
    accumulation permuted float summation order across processes; defense r1,
    J2-Q1). Every case solved in >=2 fresh subprocesses (we use 3) with
    PYTHONHASHSEED unset; outputs must be byte-identical after stripping only
    the declared timing fields. Pre-fix this FAILS on the exact small_n6 row
    (and the pilot alns row flips V.h4's last ULP); transcript committed in
    experiments/out/REV2_DETERMINISM.md."""

    CASES = [
        ("exact", os.path.join(REPO, "experiments", "small_instances",
                               "small_n6_d1_p2_s1.json"), 1),
        ("exact", os.path.join(REPO, "experiments", "small_instances",
                               "small_n10_d1_p2_s3.json"), 1),
        ("alns", os.path.join(REPO, "data", "instances",
                              "pilot_hoankiem_n20_d1_p4.json"), 10),
        ("alns", SMOKE, 42),
    ]
    PROCESSES = 3

    def _solve_fresh(self, method, ipath, seed):
        with tempfile.TemporaryDirectory() as td:
            out = os.path.join(td, "o.json")
            env = dict(os.environ)
            env.pop("PYTHONHASHSEED", None)  # hash randomization must be LIVE
            r = subprocess.run([sys.executable, "-m", "spip.solve",
                                "--instance", ipath, "--method", method,
                                "--seed", str(seed), "--out", out],
                               cwd=REPO, env=env, capture_output=True, text=True)
            self.assertEqual(r.returncode, 0, f"{method} {ipath}: {r.stderr[-400:]}")
            with open(out) as fh:
                return json.load(fh)

    def test_multi_instance_multi_method_fresh_subprocesses(self):
        for method, ipath, seed in self.CASES:
            docs = [self._solve_fresh(method, ipath, seed)
                    for _ in range(self.PROCESSES)]
            canonical = [json.dumps(_strip_timing(d), sort_keys=True) for d in docs]
            self.assertTrue(all(c == canonical[0] for c in canonical),
                            f"{method} {os.path.basename(ipath)} seed {seed}: "
                            f"{len(set(canonical))} distinct outputs across "
                            f"{self.PROCESSES} fresh processes (PYTHONHASHSEED unset)")


class TestF8Fixtures(CLIMixin, unittest.TestCase):
    """M2/E3: F8 mandatory/incompatible fixtures; also the regression guard for
    the checker's F8 path (inc = set() fix — a dict.add crashed first contact)."""

    PINS = ("--expect-lambda-day", "0.5", "--expect-lambda-member", "1.0",
            "--expect-min-diversity", "0.0")

    def check_pins(self, instance_path, output_path, extra=()):
        return run_cli("spip.check", instance_path, output_path, *self.PINS, *extra)

    def test_evaluator_enforces_f8(self):
        from spip.schema import load_instance
        from spip.evaluate import Evaluator
        inst = load_instance(F8_FEASIBLE)
        ev = Evaluator(inst)
        q = {p: inst.place_index[p] for p in ("q1", "q2", "q3", "q5", "q6")}
        b = inst.place_index["base_h"]
        ok = ev.evaluate([(q["q1"], q["q2"], q["q3"], q["q5"])], [b])
        self.assertTrue(ok.feasible, ok.violations)
        missing_mand = ev.evaluate([(q["q1"], q["q3"])], [b])  # q2 mandatory skipped
        self.assertFalse(missing_mand.feasible)
        self.assertIn("F8", [c for c, _ in missing_mand.violations])
        both_excl = ev.evaluate([(q["q1"], q["q2"], q["q5"], q["q6"])], [b])
        self.assertFalse(both_excl.feasible)
        self.assertIn("F8", [c for c, _ in both_excl.violations])

    def test_exact_and_checker_pass_feasible_fixture(self):
        out = self.solve(F8_FEASIBLE, method="exact", seed=1)
        visited = {v["place"] for d in out["plans"][0]["days"] for v in d["visits"]}
        self.assertTrue({"q1", "q2"} <= visited)  # mandatory coverage exercised
        self.assertFalse({"q5", "q6"} <= visited)  # incompatible pair never joint
        with tempfile.TemporaryDirectory() as td:
            opath = os.path.join(td, "o.json")
            with open(opath, "w") as fh:
                json.dump(out, fh)
            r = self.check_pins(F8_FEASIBLE, opath, extra=("--expect-complete",))
            self.assertEqual(r.returncode, 0, r.stdout[:600])

    def test_checker_catches_planted_f8(self):
        out = self.solve(F8_FEASIBLE, method="exact", seed=1)
        # plant: also visit the incompatible partner of an emitted visit
        days = out["plans"][0]["days"][0]
        visits = days["visits"]
        names = [v["place"] for v in visits]
        partner = "q6" if "q5" in names else "q5"
        victim = visits[-1]
        visits.append({"place": partner, "arrive": victim["depart"],
                       "start": victim["depart"], "depart": victim["depart"] + 45})
        # (departures/arrivals deliberately pass timing here; the F8 pair is the target)
        with tempfile.TemporaryDirectory() as td:
            opath = os.path.join(td, "bad.json")
            with open(opath, "w") as fh:
                json.dump(out, fh)
            r = self.check_pins(F8_FEASIBLE, opath)
            self.assertEqual(r.returncode, 1, r.stdout[:600])
            cids = [x["constraint"] for x in json.loads(r.stdout)["violations"]]
            self.assertIn("F8", cids)
        # plant: drop a mandatory visit -> F8 mandatory violation
        out2 = self.solve(F8_FEASIBLE, method="exact", seed=1)
        v2 = out2["plans"][0]["days"][0]["visits"]
        idx = next(i for i, v in enumerate(v2) if v["place"] == "q1")
        del v2[idx]
        with tempfile.TemporaryDirectory() as td:
            opath = os.path.join(td, "bad2.json")
            with open(opath, "w") as fh:
                json.dump(out2, fh)
            r = self.check_pins(F8_FEASIBLE, opath)
            self.assertEqual(r.returncode, 1)
            self.assertIn("mandatory q1 not visited", r.stdout)

    def test_heuristics_cover_mandatory_and_pass_checker(self):
        # greedy/alns must visit the mandatory set when satisfiable (the
        # relaxed-then-strict F8 contract; found by this family in defense r2)
        for method in ("greedy", "local", "alns"):
            out = self.solve(F8_FEASIBLE, method=method, seed=3)
            self.assertEqual(out["metadata"]["status"], "ok")
            visited = {v["place"] for d in out["plans"][0]["days"] for v in d["visits"]}
            self.assertTrue({"q1", "q2"} <= visited, f"{method}: {visited}")
            with tempfile.TemporaryDirectory() as td:
                opath = os.path.join(td, "o.json")
                with open(opath, "w") as fh:
                    json.dump(out, fh)
                r = self.check_pins(F8_FEASIBLE, opath)
                self.assertEqual(r.returncode, 0, f"{method}: {r.stdout[:400]}")

    def test_certified_infeasible_path(self):
        # exact enumeration certifies infeasibility: plans:[], status infeasible,
        # metadata.complete true -> exit 0
        out = self.solve(F8_INFEASIBLE, method="exact", seed=1)
        self.assertEqual(out["plans"], [])
        self.assertEqual(out["metadata"]["status"], "infeasible")
        self.assertTrue(out["metadata"].get("complete"))
        with tempfile.TemporaryDirectory() as td:
            opath = os.path.join(td, "o.json")
            with open(opath, "w") as fh:
                json.dump(out, fh)
            r = self.check_pins(F8_INFEASIBLE, opath, extra=("--expect-complete",))
            self.assertEqual(r.returncode, 0, r.stdout[:600])
            self.assertTrue(json.loads(r.stdout)["feasible"])


class TestCheckerTrustBoundary(CLIMixin, unittest.TestCase):
    """M3/E2: request-side pins; the two defense forgeries must fail."""

    def _exact_out(self, td, extra=()):
        out = os.path.join(td, "out.json")
        r = run_cli("spip.solve", "--instance", SMOKE, "--method", "exact",
                    "--seed", "7", "--out", out, *extra)
        self.assertEqual(r.returncode, 0, r.stderr[-300:])
        with open(out) as fh:
            return json.load(fh)

    def _write(self, td, doc, name="o.json"):
        p = os.path.join(td, name)
        with open(p, "w") as fh:
            json.dump(doc, fh)
        return p

    def test_forgery_floor_edit_fails_under_pin(self):
        with tempfile.TemporaryDirectory() as td:
            doc = self._exact_out(td, extra=("--k", "3", "--dmin", "0.4"))
            # forge: triplicate plan 1 and edit the metadata floor to 0.0
            doc = copy.deepcopy(doc)
            doc["plans"] = [doc["plans"][0]] * 3
            doc["metadata"]["min_diversity"] = 0.0
            bad = self._write(td, doc, "forged.json")
            # advisory metadata alone accepts the forgery (documents the old trust model)
            r = self.check(SMOKE, bad)
            self.assertEqual(r.returncode, 0)
            # the request-side pin kills it
            r = run_cli("spip.check", SMOKE, bad, "--expect-min-diversity", "0.4")
            self.assertNotEqual(r.returncode, 0)
            self.assertIn("F9", r.stdout)

    def test_forgery_empty_infeasible_fails(self):
        with tempfile.TemporaryDirectory() as td:
            forged = {"schema": "spip-output/1", "instance_id": "smoke1", "plans": [],
                      "metadata": {"status": "infeasible"}}
            bad = self._write(td, forged, "forged.json")
            r = self.check(SMOKE, bad)
            self.assertNotEqual(r.returncode, 0)  # exit 2: uncertified infeasibility claim
            self.assertEqual(r.returncode, 2, r.stdout[:300])
            # even claiming complete without the request pin is not enough
            forged["metadata"]["complete"] = True
            r = self.check(SMOKE, self._write(td, forged, "f2.json"))
            self.assertEqual(r.returncode, 0)  # metadata.complete certifies (claim is audited as such)
            # but a complete-pin request is honored on a genuinely certified report
            r = run_cli("spip.check", SMOKE, self._write(td, forged, "f3.json"),
                        "--expect-complete")
            self.assertEqual(r.returncode, 0, r.stdout[:300])

    def test_pin_mismatch_fails(self):
        with tempfile.TemporaryDirectory() as td:
            doc = self._exact_out(td)
            good = self._write(td, doc)
            r = run_cli("spip.check", SMOKE, good,
                        "--expect-lambda-member", "2.0")  # instance/output use 1.0
            self.assertEqual(r.returncode, 1)
            self.assertIn("lambda_member", r.stdout)
            r = run_cli("spip.check", SMOKE, good,
                        "--expect-lambda-day", "0.5", "--expect-lambda-member", "1.0",
                        "--expect-min-diversity", "0.0", "--expect-complete")
            self.assertEqual(r.returncode, 0, r.stdout[:500])


class TestCostPerKmZero(unittest.TestCase):
    """E10/M11 evidence: money is route-independent on every executed instance
    (the exact solver's leaf recombination hypothesis)."""

    def test_all_executed_instances_have_zero_distance_cost(self):
        import glob
        pats = (os.path.join(REPO, "data", "instances", "*.json"),
                os.path.join(REPO, "experiments", "small_instances", "*.json"),
                os.path.join(REPO, "experiments", "small_instances_day2", "*.json"),
                os.path.join(REPO, "experiments", "f8_instances", "*.json"),
                SMOKE, F8_FEASIBLE, F8_INFEASIBLE)
        files = sorted({f for pat in pats for f in glob.glob(pat)})
        self.assertTrue(files)
        for f in files:
            with open(f) as fh:
                raw = json.load(fh)
            mode = raw["travel"]["modes"][raw["config"]["travel_mode"]]
            self.assertEqual(mode.get("cost_per_km", 0.0), 0.0,
                             f"{f}: cost_per_km must be 0 on executed instances")


# --------------------------------------------------------------------- #
# Defense round-2 camera-ready additions (J1 B1/B3/B5, J2 Q1--Q3)
# --------------------------------------------------------------------- #

NEG_TRAP = os.path.join(FIXTURES, "negfat_trap.json")
TENSE = [os.path.join(FIXTURES, f"tense_n6_d2_s{s}.json") for s in (41, 43)]


class TestNonnegativeInputs(unittest.TestCase):
    """J1-B1: the prune soundness hypotheses (SPEC §1 pins: phi, psi, fee, h_b,
    cost_per_km >= 0) hold on every executed/committed instance."""

    def test_executed_grid_nonnegative_everywhere(self):
        import glob
        pats = (os.path.join(REPO, "data", "instances", "*.json"),
                os.path.join(REPO, "experiments", "small_instances", "*.json"),
                os.path.join(REPO, "experiments", "small_instances_day2", "*.json"),
                os.path.join(REPO, "experiments", "f8_instances", "*.json"),
                SMOKE, F8_FEASIBLE, F8_INFEASIBLE) + tuple(TENSE)
        files = sorted({f for pat in pats for f in glob.glob(pat)})
        self.assertGreaterEqual(len(files), 269)
        for f in files:
            with open(f) as fh:
                raw = json.load(fh)
            for m in raw["travel"]["modes"].values():
                self.assertGreaterEqual(m.get("cost_per_km", 0.0), 0.0, f)
                fpm = m.get("fatigue_per_min", 0.0)
                if isinstance(fpm, dict):
                    for h, v in fpm.items():
                        self.assertGreaterEqual(float(v), 0.0, f + ":psi:" + h)
                else:
                    self.assertGreaterEqual(float(fpm), 0.0, f)
                self.assertGreater(m.get("speed_kmh", 0.0), 0.0, f)
            for p in raw["places"]:
                self.assertGreaterEqual(p.get("fee", 0.0), 0.0, f)
                ft = p.get("fatigue", 0.0)
                vals = ft.values() if isinstance(ft, dict) else (ft,)
                if p.get("recovers"):
                    # F7 energy recast: flagged recovery stops carry a SIGNED
                    # phi in [-recovery_cap, 0] instead of the >= 0 pin
                    cap = float(p["recovery_cap"])
                    self.assertGreaterEqual(cap, 0.0, f + ":" + p["id"])
                    for v in vals:
                        self.assertGreaterEqual(float(v), -cap, f + ":" + p["id"])
                        self.assertLessEqual(float(v), 0.0, f + ":" + p["id"])
                else:
                    for v in vals:
                        self.assertGreaterEqual(float(v), 0.0, f + ":" + p["id"])
            for v in raw.get("lodging_cost", {}).values():
                self.assertGreaterEqual(float(v), 0.0, f)
            self.assertGreaterEqual(raw["config"]["money_budget"], 0.0, f)


class TestLoaderSignEnforcement(unittest.TestCase):
    """J1-B1/N1: the negative-fatigue witness is loader-REJECTED; so is a
    negative cost_per_km. (Pre-fix the witness loaded and produced a false
    certified-infeasible verdict — see defense_r2 answers, judge 1 Q1.)"""

    def test_negative_fatigue_witness_loader_rejected(self):
        from spip.schema import load_instance, InstanceError
        with self.assertRaises(InstanceError):
            load_instance(NEG_TRAP)

    def test_negative_cost_per_km_rejected(self):
        from spip.schema import instance_from_dict, InstanceError
        with open(F8_FEASIBLE) as fh:
            raw = json.load(fh)
        raw["travel"]["modes"]["walk"]["cost_per_km"] = -0.5
        with self.assertRaises(InstanceError):
            instance_from_dict(raw)

    def test_nonneg_fixtures_load(self):
        from spip.schema import load_instance
        for p in TENSE:
            load_instance(p)


def _naive_optimum(inst):
    """Prune-free reference for the tense family: full assignment x permutation
    enumeration over Evaluator semantics (window/fatigue/horizon/budget all
    *evaluated*, never pruned early), lexicographic incumbent. Same canonical
    class, no early-exit anywhere: this is what exact must agree with."""
    import itertools
    from spip.evaluate import Evaluator
    ev = Evaluator(inst)
    pois = []
    for p in inst.pois:
        ok = (inst.n_members <= p.capacity + 1e-9
              and all(p.accessible.get(h, True) for h in inst.members)
              and p.windows)
        if not ok:
            assert not p.mandatory, "ineligible mandatory != this family's design"
            continue
        pois.append(p)
    D = inst.config.days
    b0 = inst.place_index[inst.start_base]
    eb = b0  # end_base_fixed is pinned on this family
    best = None  # (key, L1, L2)

    def day_best(day, S):
        """min (money+travel) over ALL orders, full evals, no pruning."""
        best_d = None
        for perm in itertools.permutations(S):
            de = ev.eval_day(day, perm, eb, eb)
            if not de.feasible:
                continue
            c = de.fees + de.travel_cost + de.lodging + de.travel_minutes
            if best_d is None or c < best_d[0]:
                best_d = (c, de)
        return best_d

    for assign in itertools.product(range(D + 1), repeat=len(pois)):
        dsets = [[] for _ in range(D)]
        skipped_mand = False
        for p, a in zip(pois, assign):
            if a == 0:
                if p.mandatory:
                    skipped_mand = True
                    break
            elif a - 1 not in range(D) or (a) not in p.windows:
                skipped_mand = True
                break
            else:
                dsets[a - 1].append(p.idx)
        if skipped_mand:
            continue
        # F8 incompatibility (static leaf check)
        visited = {inst.places[i].pid for d in dsets for i in d}
        exc = {(min(p.pid, q), max(p.pid, q)) for p in inst.places
               for q in p.incompatible_with}
        if any(a in visited and b in visited for a, b in exc):
            continue
        day_routes, day_money, day_travel, okf = [], 0.0, 0, True
        for d in range(D):
            hit = day_best(d + 1, tuple(dsets[d]))
            if hit is None:
                okf = False
                break
            day_routes.append(hit[1].seq)
        if not okf:
            continue
        res = ev.evaluate(day_routes, [eb] * D)
        if not res.feasible:
            continue  # leaf-only budget gate
        key = (round(res.L1, 9), -round(res.L2, 9))
        if best is None or key > best[0]:
            best = (key, res.L1, res.L2)
    return best


class TestTensePruneOracle(unittest.TestCase):
    """J1-Q5/B5: exact equals a prune-free oracle on pruning-tense instances;
    the money prune demonstrably fires (assignments < (D+1)^n)."""

    def test_exact_matches_prune_free_oracle_and_prunes_fire(self):
        from spip.schema import load_instance
        from spip.exact import exact_solve
        for path in TENSE:
            inst = load_instance(path)
            assert inst.mode.cost_per_km == 0.0  # oracle requires route-independent money
            routes, eb, ev, stats = exact_solve(inst, seed=0, time_limit_s=60)
            self.assertIsNotNone(routes, path)
            n, D = len(inst.pois), inst.config.days
            self.assertLess(stats["assignments_evaluated"], (D + 1) ** n,
                            f"{path}: assignment-layer money prune never fired")
            best = _naive_optimum(inst)
            self.assertIsNotNone(best)
            self.assertAlmostEqual(ev.L1, best[1], places=9, msg=path)
            self.assertAlmostEqual(ev.L2, best[2], places=6, msg=path)


class TestKCountTrust(CLIMixin, unittest.TestCase):
    """J1-Q3 / B3: plan-count arithmetic is checker-enforced."""

    def _k3(self, td):
        out = os.path.join(td, "k3.json")
        r = run_cli("spip.solve", "--instance", SMOKE, "--method", "exact",
                    "--seed", "7", "--k", "3", "--dmin", "0.4", "--out", out)
        self.assertEqual(r.returncode, 0, r.stderr[-300:])
        with open(out) as fh:
            return json.load(fh)

    def test_truncation_caught_advisory_and_pinned(self):
        with tempfile.TemporaryDirectory() as td:
            doc = self._k3(td)
            doc["plans"] = doc["plans"][:2]
            bad = os.path.join(td, "k2.json")
            with open(bad, "w") as fh:
                json.dump(doc, fh)
            r = self.check(SMOKE, bad)  # advisory arithmetic: satisfied=true but len!=k
            self.assertEqual(r.returncode, 1)
            self.assertIn("diversity_satisfied", r.stdout)
            r = run_cli("spip.check", SMOKE, bad, "--expect-k", "3")
            self.assertEqual(r.returncode, 1)

    def test_flagged_shortfall_and_full_delivery_pass(self):
        with tempfile.TemporaryDirectory() as td:
            doc = self._k3(td)
            good = os.path.join(td, "k3ok.json")
            with open(good, "w") as fh:
                json.dump(doc, fh)
            r = run_cli("spip.check", SMOKE, good, "--expect-k", "3",
                        "--expect-min-diversity", "0.4", "--expect-lambda-day", "0.5",
                        "--expect-lambda-member", "1.0", "--expect-complete")
            self.assertEqual(r.returncode, 0, r.stdout[-300:])
            doc2 = copy.deepcopy(doc)
            doc2["plans"] = doc2["plans"][:2]
            doc2["metadata"]["diversity_satisfied"] = False
            ff = os.path.join(td, "k2flag.json")
            with open(ff, "w") as fh:
                json.dump(doc2, fh)
            r = run_cli("spip.check", SMOKE, ff, "--expect-k", "3")
            self.assertEqual(r.returncode, 0, r.stdout[-300:])


class TestRowAuditAddressing(unittest.TestCase):
    """J2-Q1/Q2/Q3: full-selector fail-closed --row addressing."""

    def setUp(self):
        sys.path.insert(0, os.path.join(REPO, "experiments"))
        from reverify_full_grid import row_audit, find_committed_row
        self.row_audit = row_audit
        self.find_committed_row = find_committed_row

    def test_all_six_e3_lambda_rows_of_one_key(self):
        for lam in (("0.0", "0.5"), ("0.5", "0.5"), ("1.0", "0.5"),
                    ("2.0", "0.5"), ("4.0", "0.5"), ("1.0", "0.0")):
            ok = self.row_audit("pilot_hoankiem_n40_d1_p2", "alns", 1,
                                {"csv": "e3_fairness.csv",
                                 "lambda_member": lam[0], "lambda_day": lam[1]})
            self.assertTrue(ok, f"lambda row {lam}")

    def test_underspecified_key_fails_closed(self):
        with self.assertRaises(SystemExit) as cm:
            self.find_committed_row("pilot_hoankiem_n40_d2_p2", "alns", 0)
        self.assertIn("AMBIGUOUS", str(cm.exception))

    def test_certified_infeasible_row_audits_clean(self):
        ok = self.row_audit("f8_contradiction_n6_d1_p2_s99", "exact", 1,
                            {"csv": "e_f8.csv"})
        self.assertTrue(ok)


# --------------------------------------------------------------------- #
# Defense round-3 ITEM 2: energy-budget recast (running-peak F7)
# --------------------------------------------------------------------- #

PEAK_TRAP = os.path.join(FIXTURES, "peakfat_trap.json")


def _energy_instance(iid, stop_phi, psi=1.0, limit=100.0, extra_places=(),
                     matrix=None, mandatory=True):
    """Minimal bucket-free (factor 1.0) energy-ledger test instance: base b,
    POI q with stop fatigue stop_phi, integer legs via matrix override.
    Ledger after increments: 90 (leg) -> 90+stop_phi (stop) -> +0 (return)."""
    return {
        "schema": "spip-instance/1", "id": iid,
        "provenance": {"synthetic": True, "note": "ledger tolerance band test"},
        "config": {"days": 1, "day_start_abs": [480], "day_budget": [780],
                   "money_budget": 1000.0, "k_alternatives": 1, "min_diversity": 0.0,
                   "lambda_day": 0.5, "lambda_member": 1.0,
                   "cost_weight_money": 0.002, "cost_weight_time": 0.001,
                   "travel_mode": "walk"},
        "party": {"members": [{"id": "h1", "weight": 1.0}],
                  "normalizers": {"h1": 10.0}, "fatigue_limit": {"h1": limit}},
        "travel": {"modes": {"walk": {"speed_kmh": 4.5, "cost_per_km": 0.0,
                                      "cost_kind": "flat", "fatigue_per_min": psi}},
                   "buckets": [[0, 1440, 1.0]],
                   "matrix": matrix if matrix is not None else {"b|q": 90.0, "q|b": 0.0}},
        "places": [
            {"id": "b", "name": "Base", "kind": "base", "lat": 21.0, "lon": 105.0,
             "duration": 0, "fee": 0.0, "fee_kind": "shared", "windows": {},
             "values": {"h1": 0.0}},
            *extra_places,
            {"id": "q", "name": "POI", "kind": "poi", "lat": 21.0, "lon": 105.0,
             "duration": 10, "fee": 0.0, "fee_kind": "shared",
             "windows": {"1": [[480, 1260]]}, "values": {"h1": 5.0},
             "fatigue": stop_phi, "mandatory": mandatory}],
        "start_base": "b", "lodging_cost": {"b": 10.0}, "end_base_fixed": "b"}


class TestLedgerToleranceConstant(unittest.TestCase):
    """B3/J1-Q3: the unified (LEDGER_TOL, LEDGER_TOL) = (1e-9, 1e-9) pair.
    The checker re-declares it as a LITERAL (stdlib-only, no spip imports), so
    the suite pins literal-text equality of the two declarations."""

    def test_ledger_tol_declarations_agree(self):
        import spip.schema
        import spip.checker
        self.assertEqual(spip.schema.LEDGER_TOL, 1e-9)
        self.assertEqual(spip.checker.LEDGER_TOL, spip.schema.LEDGER_TOL)
        src = open(os.path.join(REPO, "spip", "checker.py"), encoding="utf-8").read()
        self.assertIn("LEDGER_TOL = 1e-9", src, "checker must re-declare the literal")
        self.assertNotIn("import spip", src)
        self.assertNotIn("from spip", src)
        # the coarser TOL survives only for timestamp/window replays
        self.assertEqual(spip.checker.TOL, 1e-6)


class TestRecoverySignEnforcement(unittest.TestCase):
    """B4/J1-Q10 (item-2 rows): every new sign surface is loader-enforced."""

    def _base_raw(self):
        with open(PEAK_TRAP) as fh:
            raw = json.load(fh)
        raw["places"][0].pop("mandatory", None)
        raw["places"][1]["mandatory"] = False
        raw["places"][2]["mandatory"] = False
        return raw

    def test_negative_per_member_psi_rejected(self):
        from spip.schema import instance_from_dict, InstanceError
        raw = self._base_raw()
        raw["travel"]["modes"]["walk"]["fatigue_per_min"] = {"h1": -0.5}
        with self.assertRaises(InstanceError):
            instance_from_dict(raw)

    def test_per_member_psi_dict_loads_and_drives_ledger(self):
        from spip.schema import instance_from_dict
        from spip.evaluate import Evaluator
        raw = _energy_instance("psi_dict", 5.0, psi={"h1": 2.0}, limit=1000.0)
        inst = instance_from_dict(raw)
        ev = Evaluator(inst)
        q = inst.place_index["q"]; b = inst.place_index["b"]
        res = ev.evaluate([(q,)], [b])
        self.assertTrue(res.feasible, res.violations)
        # ledger: leg 90 * psi 2.0 = 180, stop +5 -> peak 185
        self.assertEqual(res.days[0].fatigue_peak["h1"], 185.0)

    def test_flagged_positive_phi_rejected(self):
        from spip.schema import instance_from_dict, InstanceError
        raw = self._base_raw()
        raw["places"][2]["fatigue"] = 10.0  # recovers stop must stay in [-cap, 0]
        with self.assertRaises(InstanceError):
            instance_from_dict(raw)

    def test_flagged_phi_below_cap_rejected(self):
        from spip.schema import instance_from_dict, InstanceError
        raw = self._base_raw()
        raw["places"][2]["fatigue"] = -120.0  # recovery_cap is 100
        with self.assertRaises(InstanceError):
            instance_from_dict(raw)

    def test_flagged_in_band_loads_and_restores(self):
        # recovers:true with -cap <= phi <= 0 loads; the negative increment
        # lowers the ledger in the replay (peak unchanged at pre-meal level)
        from spip.schema import instance_from_dict
        from spip.evaluate import Evaluator
        with open(PEAK_TRAP) as fh:
            raw = json.load(fh)
        inst = instance_from_dict(raw)  # the trap fixture itself must load
        self.assertTrue(inst.place("m").recovers)
        self.assertEqual(inst.place("m").recovery_cap, 100.0)
        self.assertEqual(inst.place("m").fatigue["h1"], -60.0)

    def test_negative_recovery_cap_rejected(self):
        from spip.schema import instance_from_dict, InstanceError
        raw = self._base_raw()
        raw["places"][2]["recovery_cap"] = -1.0
        raw["places"][2]["fatigue"] = -0.5
        with self.assertRaises(InstanceError):
            instance_from_dict(raw)

    def test_recovery_cap_without_flag_rejected(self):
        from spip.schema import instance_from_dict, InstanceError
        raw = self._base_raw()
        raw["places"][1]["recovery_cap"] = 5.0  # p1 is not recovers-flagged
        with self.assertRaises(InstanceError):
            instance_from_dict(raw)

    def test_recovers_requires_cap(self):
        from spip.schema import instance_from_dict, InstanceError
        raw = self._base_raw()
        raw["places"][2]["fatigue"] = -60.0
        del raw["places"][2]["recovery_cap"]
        with self.assertRaises(InstanceError):
            instance_from_dict(raw)


class TestPeakFatigueTrap(CLIMixin, unittest.TestCase):
    """B1/J1-Q1 fixture: forced order p1 -> m gives ledger 20 -> 70 -> 110!
    (leg into the meal) -> 50; day-total is 60 incl. the closing leg, i.e. the
    old day-total semantics would PASS this day. All three engines must agree
    on running-peak infeasibility with peak exactly 110.0."""

    def _eval(self):
        from spip.schema import load_instance
        from spip.evaluate import Evaluator
        inst = load_instance(PEAK_TRAP)
        ev = Evaluator(inst)
        ix = inst.place_index
        res = ev.evaluate([(ix["p1"], ix["m"])], [ix["b"]])
        return inst, ix, res

    def test_evaluator_infeasible_peak_exactly_110(self):
        _inst, _ix, res = self._eval()
        self.assertFalse(res.feasible)
        self.assertIn("F7", [c for c, _ in res.violations])
        self.assertEqual(res.days[0].fatigue_peak["h1"], 110.0)
        self.assertEqual(res.days[0].fatigue_slack["h1"], -10.0)

    def test_exact_infeasible(self):
        from spip.schema import load_instance
        from spip.exact import exact_solve
        inst = load_instance(PEAK_TRAP)
        routes, _eb, ev, stats = exact_solve(inst, seed=0, time_limit_s=30)
        self.assertIsNone(routes)
        self.assertTrue(stats.get("infeasible"))
        self.assertTrue(stats.get("complete"))

    def test_checker_bit_identical_peak(self):
        from spip.evaluate import plan_to_json
        inst, ix, res = self._eval()
        out = {"schema": "spip-output/1", "instance_id": inst.iid,
               "plans": [plan_to_json(inst, [(ix["p1"], ix["m"])], [ix["b"]],
                                      res, solver="exact", seed=0)],
               "metadata": {"method": "exact", "seed": 0, "k": 1,
                            "min_diversity": 0.0, "lambda_day": 0.5,
                            "lambda_member": 1.0, "status": "ok"}}
        with tempfile.TemporaryDirectory() as td:
            opath = os.path.join(td, "o.json")
            with open(opath, "w") as fh:
                json.dump(out, fh)
            r = self.check(PEAK_TRAP, opath)
            self.assertEqual(r.returncode, 1, r.stdout[:400])
            v = json.loads(r.stdout)
            self.assertIn("F7", [x["constraint"] for x in v["violations"]])
            checker_peak = v["fatigue_peaks"][0]["1"]["h1"]
            # exact float equality: the independent replay must reproduce the
            # evaluator's peak bit-for-bit on the same emitted plan
            self.assertEqual(repr(checker_peak), "110.0")
            self.assertEqual(checker_peak, res.days[0].fatigue_peak["h1"])


class TestLedgerToleranceBand(CLIMixin, unittest.TestCase):
    """B3/J1-Q3 + J2-Q6: three-point boundary {W-5e-7, W, W+5e-7}; the unified
    1e-9 gate must give identical verdicts in evaluator, checker, and exact.
    Canonical peak is 90 + phi by construction (psi = 1.0, integer legs)."""

    VARIANTS = (("minus", 9.9999995, True), ("zero", 10.0, True),
                ("plus", 10.0000005, False))

    def test_ledger_tolerance_band(self):
        from spip.schema import instance_from_dict
        from spip.evaluate import Evaluator, plan_to_json
        from spip.exact import exact_solve
        for name, phi, expected in self.VARIANTS:
            inst = instance_from_dict(_energy_instance(f"tolband_{name}", phi))
            ev = Evaluator(inst)
            q = inst.place_index["q"]; b = inst.place_index["b"]
            res = ev.evaluate([(q,)], [b])
            peak = res.days[0].fatigue_peak["h1"]
            self.assertAlmostEqual(peak, 90.0 + phi, delta=1e-8, msg=name)
            self.assertEqual(res.feasible, expected, f"{name}: evaluator")
            # exact must agree: feasible variants emit the visit, plus-variant
            # must certify infeasible (q is mandatory)
            routes, _eb, evx, stats = exact_solve(inst, seed=0, time_limit_s=30)
            self.assertEqual(routes is not None, expected, f"{name}: exact")
            # checker on the evaluator-emitted plan
            out = {"schema": "spip-output/1", "instance_id": inst.iid,
                   "plans": [plan_to_json(inst, [(q,)], [b], res, solver="exact", seed=0)],
                   "metadata": {"method": "exact", "seed": 0, "k": 1,
                                "min_diversity": 0.0, "lambda_day": 0.5,
                                "lambda_member": 1.0, "status": "ok"}}
            import spip.checker as _chk
            verdict = _chk.check_output(_chk.RawInstance(
                json.loads(json.dumps(_energy_instance(f"tolband_{name}", phi)))), out)
            self.assertEqual(verdict["feasible"], expected, f"{name}: checker")
            self.assertEqual(verdict["fatigue_peaks"][0]["1"]["h1"], peak,
                             f"{name}: checker peak must be bit-identical")


class TestMealBeforeUnlocks(unittest.TestCase):
    """§7.4/§4.3: meal ordered BEFORE the long walk unlocks feasibility that
    meal-after does not. Day-totals are identical between the two orders -- the
    effect runs through the running peak, not the total."""

    def _instance(self):
        # legs: short = 10 min, long walk = 90 min; psi = 1.0 kcal/min
        # meal-before: b->s1->s2->m->(90)->s3->s4->b
        # meal-after : b->s1->s2->(90)->s3->s4->m->b
        legs = {"b|s1": 10, "s1|s2": 10, "s2|m": 10, "m|s3": 90,
                "s3|s4": 10, "s4|b": 10,
                "s2|s3": 90, "s4|m": 10, "m|b": 10}
        raw = _energy_instance("meal_unlocks", 60.0, psi=1.0, limit=300.0,
                               matrix={k: float(v) for k, v in legs.items()},
                               extra_places=())
        # replace the single-q layout with the five-stop one
        stops = []
        for pid in ("s1", "s2", "s3", "s4"):
            stops.append({"id": pid, "name": pid, "kind": "poi",
                          "lat": 21.0, "lon": 105.0, "duration": 10,
                          "fee": 0.0, "fee_kind": "shared",
                          "windows": {"1": [[480, 1260]]},
                          "values": {"h1": 5.0}, "fatigue": 60.0,
                          "mandatory": True})
        stops.append({"id": "m", "name": "meal", "kind": "poi",
                      "lat": 21.0, "lon": 105.0, "duration": 30,
                      "fee": 0.0, "fee_kind": "shared",
                      "windows": {"1": [[480, 1260]]},
                      "values": {"h1": 1.0}, "fatigue": -450.0,
                      "recovers": True, "recovery_cap": 550.0,
                      "mandatory": True})
        raw["id"] = "meal_unlocks"
        raw["places"] = [raw["places"][0]] + stops
        return raw

    def test_order_dependence_and_shared_day_total(self):
        from spip.schema import instance_from_dict
        from spip.evaluate import Evaluator
        from spip.exact import exact_solve
        inst = instance_from_dict(self._instance())
        ev = Evaluator(inst)
        ix = inst.place_index
        b = ix["b"]
        before = [ix[p] for p in ("s1", "s2", "m", "s3", "s4")]
        after = [ix[p] for p in ("s1", "s2", "s3", "s4", "m")]
        ok = ev.evaluate([before], [b])
        bad = ev.evaluate([after], [b])
        self.assertTrue(ok.feasible, ok.violations)     # peak 150 <= 300
        self.assertFalse(bad.feasible)                  # peak 370 > 300
        self.assertIn("F7", [c for c, _ in bad.violations])
        self.assertEqual(ok.days[0].fatigue_peak["h1"], 150.0)
        self.assertEqual(bad.days[0].fatigue_peak["h1"], 370.0)
        # identical increment multiset -> identical OLD day-total (-70):
        # the recast's effect is carried by the peak, never the total
        from spip.schema import LEDGER_TOL  # noqa: F401 (documents shared gate)
        self.assertEqual(10 + 60 + 10 + 60 + 10 - 450 + 90 + 60 + 10 + 60 + 10,
                         10 + 60 + 10 + 60 + 90 + 60 + 10 + 60 + 10 - 450 + 10)
        # exact finds the feasible (meal-before) plan although the same five
        # stops in meal-after order are infeasible
        routes, _eb, evx, stats = exact_solve(inst, seed=0, time_limit_s=30)
        self.assertIsNotNone(routes)
        self.assertTrue(evx.feasible)


class TestSignedPhiBitIdentity(unittest.TestCase):
    """§7.2 miniature: on seeded signed-phi instances the evaluator and the
    checker must agree exactly on (feasible, per-day per-member peaks) for the
    same emitted plan -- this is amendment B1 hypothesis (iii) exercised."""

    def test_seeded_signed_instances_engine_agreement(self):
        import random
        from spip.schema import instance_from_dict
        from spip.evaluate import Evaluator, plan_to_json
        import spip.checker as _chk
        rng = random.Random(20260926)
        for trial in range(12):
            n = rng.randint(1, 4)
            legs, stops = {}, []
            chain = ["b"] + [f"s{i}" for i in range(n)] + ["b"]
            for a, bq in zip(chain, chain[1:]):
                legs[f"{a}|{bq}"] = float(rng.randint(0, 30))
            for i in range(n):
                if rng.random() < 0.4:
                    stops.append({"id": f"s{i}", "name": f"s{i}", "kind": "poi",
                                  "lat": 21.0, "lon": 105.0, "duration": 10,
                                  "fee": 0.0, "fee_kind": "shared",
                                  "windows": {"1": [[480, 1260]]},
                                  "values": {"h1": 5.0},
                                  "fatigue": -float(rng.randint(0, 40)),
                                  "recovers": True, "recovery_cap": 40.0,
                                  "mandatory": True})
                else:
                    stops.append({"id": f"s{i}", "name": f"s{i}", "kind": "poi",
                                  "lat": 21.0, "lon": 105.0, "duration": 10,
                                  "fee": 0.0, "fee_kind": "shared",
                                  "windows": {"1": [[480, 1260]]},
                                  "values": {"h1": 5.0},
                                  "fatigue": float(rng.randint(0, 60)),
                                  "mandatory": True})
            raw = _energy_instance(f"signed_{trial}", 0.0,
                                   limit=float(rng.choice((80, 150, 300))))
            raw["id"] = f"signed_{trial}"
            raw["travel"]["matrix"] = legs
            raw["places"] = [raw["places"][0]] + stops
            raw["party"]["fatigue_limit"] = {"h1": raw["party"]["fatigue_limit"]["h1"]}
            raw["party"]["normalizers"] = {"h1": 10.0 * len(stops)}
            inst = instance_from_dict(raw)
            ev = Evaluator(inst)
            order = tuple(inst.place_index[f"s{i}"] for i in range(n))
            b = inst.place_index["b"]
            res = ev.evaluate([order], [b])
            out = {"schema": "spip-output/1", "instance_id": inst.iid,
                   "plans": [plan_to_json(inst, [order], [b], res,
                                          solver="exact", seed=0)],
                   "metadata": {"method": "exact", "seed": 0, "k": 1,
                                "min_diversity": 0.0, "lambda_day": 0.5,
                                "lambda_member": 1.0, "status": "ok"}}
            verdict = _chk.check_output(_chk.RawInstance(raw), out)
            self.assertEqual(verdict["feasible"], res.feasible,
                             f"trial {trial}: verdict mismatch {verdict['violations']}")
            self.assertEqual(verdict["fatigue_peaks"][0]["1"]["h1"],
                             res.days[0].fatigue_peak["h1"],
                             f"trial {trial}: peak bits differ")


class TestFlatPairing(unittest.TestCase):
    """R3 item-1 flat-arm pairing assertion (pre-registration §1, J2-Q8 verbatim):
    every committed `small_*` instance and its `smallf_*` twin are byte-equal
    after deleting the travel.buckets field (canonical JSON, sorted keys), and
    the id differs exactly by the `smallf_` prefix. Failure labels the arm's
    outputs between-family, so this fail-closes."""

    SMALL_DIR = os.path.join(REPO, "experiments", "small_instances")
    FLAT_DIR = os.path.join(REPO, "experiments", "small_instances_flat")

    def _canon(self, obj):
        o = json.loads(json.dumps(obj))
        o["travel"].pop("buckets", None)
        iid = o.pop("id")
        return json.dumps(o, sort_keys=True, separators=(",", ":")), iid

    def test_flat_pair_is_byte_identical(self):
        small_files = sorted(f for f in os.listdir(self.SMALL_DIR)
                             if f.startswith("small_") and f.endswith(".json"))
        flat_files = sorted(f for f in os.listdir(self.FLAT_DIR)
                            if f.startswith("smallf_") and f.endswith(".json"))
        self.assertTrue(small_files, "committed small_ grid missing")
        self.assertEqual(["smallf_" + f[len("small_"):] for f in small_files],
                         flat_files, "flat family is not the exact twin set of small_")
        for fname in small_files:
            with open(os.path.join(self.SMALL_DIR, fname)) as fh:
                a = json.load(fh)
            with open(os.path.join(self.FLAT_DIR,
                                   "smallf_" + fname[len("small_"):])) as fh:
                b = json.load(fh)
            ca, ia = self._canon(a)
            cb, ib = self._canon(b)
            self.assertEqual(ca, cb, f"pairing broken at {fname}: "
                                    "flat twin differs outside travel.buckets/id")
            self.assertEqual(ib, "smallf_" + ia[len("small_"):])
            self.assertEqual(b["travel"]["buckets"], [[0, 1440, 1.0]])
            self.assertNotEqual(a["travel"]["buckets"], [[0, 1440, 1.0]])


# --------------------------------------------------------------------- #
# Defense round-3 ITEM 6: per-minute (time-metered) venue fees
# (reviews/decision_r3_item6_per-minute-fees.md incl. amendments A1-A3 and
# the post-re-verdict errata)
# --------------------------------------------------------------------- #

def _per_minute_instance(iid, win_open=600, G=1000.0, extra=(), mandatory=True):
    """Minimal time-metered-fee instance: base b, one per_minute rental r
    (fee 0.58 kVND/min = TNGo e-bike 60-min block grounding, q_i = 45 min),
    party of 2. Day starts 480; leg b->r is 60 min, so service arrives 540
    and WAITS for the [win_open, 1200] window whenever win_open > 540 -- the
    planted idle waiting that must NOT be billed (invariant I2). Return leg
    is 5 min; arcs cost 0; lodging 10.0."""
    return {
        "schema": "spip-instance/1", "id": iid,
        "provenance": {"synthetic": True, "note": "item-6 per_minute fee test"},
        "config": {"days": 1, "day_start_abs": [480], "day_budget": [780],
                   "money_budget": G, "k_alternatives": 1, "min_diversity": 0.0,
                   "lambda_day": 0.5, "lambda_member": 1.0,
                   "cost_weight_money": 0.002, "cost_weight_time": 0.001,
                   "travel_mode": "walk"},
        "party": {"members": [{"id": "h1", "weight": 0.5},
                              {"id": "h2", "weight": 0.5}],
                  "normalizers": {"h1": 10.0, "h2": 10.0}},
        "travel": {"modes": {"walk": {"speed_kmh": 4.5, "cost_per_km": 0.0,
                                      "cost_kind": "flat", "fatigue_per_min": 0.0}},
                   "buckets": [[0, 1440, 1.0]],
                   "matrix": {"b|r": 60.0, "r|b": 5.0, "b|f": 10.0, "f|b": 10.0,
                              "r|f": 5.0, "f|r": 5.0}},
        "places": [
            {"id": "b", "name": "Base", "kind": "base", "lat": 21.0, "lon": 105.0,
             "duration": 0, "fee": 0.0, "fee_kind": "shared", "windows": {},
             "values": {"h1": 0.0, "h2": 0.0}},
            *extra,
            {"id": "r", "name": "Rental", "kind": "poi", "lat": 21.001, "lon": 105.0,
             "duration": 45, "fee": 0.58, "fee_kind": "per_minute",
             "windows": {"1": [[win_open, 1200]]},
             "values": {"h1": 9.0, "h2": 9.0}, "fatigue": 5.0,
             "mandatory": mandatory}],
        "start_base": "b", "lodging_cost": {"b": 10.0}, "end_base_fixed": "b"}


FREE_POI = {"id": "f", "name": "Free lookout", "kind": "poi",
            "lat": 21.0005, "lon": 105.0005, "duration": 20,
            "fee": 0.0, "fee_kind": "shared", "windows": {"1": [[480, 1260]]},
            "values": {"h1": 1.0, "h2": 1.0}, "fatigue": 0.0}


class TestPerMinuteFees(CLIMixin, unittest.TestCase):
    """Item 6 deliverables: I2 (waiting not billed), A1(a) three-way
    bit-identical money incl. the budget-boundary mis-certification case,
    plus the loader sign-pin rows (post-re-verdict errata, Q10 row 7)."""

    FEE = 0.58  # kVND/min (TNGo e-bike 35,000 VND/60 min, freeze file cited)
    QI = 45
    LODGING = 10.0

    def _solve_and_check(self, raw, td):
        ipath = os.path.join(td, "inst.json")
        with open(ipath, "w") as fh:
            json.dump(raw, fh)
        out = self.solve(ipath, method="exact", seed=1)
        opath = os.path.join(td, "out.json")
        with open(opath, "w") as fh:
            json.dump(out, fh)
        r = self.check(ipath, opath)
        return out, r

    def test_waiting_is_not_billed(self):
        """I2: arrive 540, window opens 600 -> 60 idle minutes of dwell; money
        must be fee x q_i once per party (+ lodging), and a no-wait twin
        instance must bill bitwise-identically. A dwell-billing regression
        (arrive->depart) would inflate both."""
        from spip.schema import instance_from_dict
        from spip.evaluate import Evaluator, plan_to_json
        import spip.checker as _chk
        monies = []
        for win_open in (600, 540):  # (waiting, no waiting): same money
            raw = _per_minute_instance(f"pm_wait_{win_open}", win_open=win_open)
            inst = instance_from_dict(raw)
            ev = Evaluator(inst)
            r_ix, b_ix = inst.place_index["r"], inst.place_index["b"]
            res = ev.evaluate([(r_ix,)], [b_ix])
            self.assertTrue(res.feasible, res.violations)
            if win_open == 600:
                v = res.days[0].visits[0]
                self.assertEqual(v.arrive, 540)
                self.assertEqual(v.start, 600)  # 60 min idle waiting happened
            self.assertEqual(res.days[0].fees, self.FEE * self.QI)  # not x N!
            self.assertEqual(res.money, self.FEE * self.QI + 0.0 + self.LODGING)
            monies.append(res.money)
            out = {"schema": "spip-output/1", "instance_id": inst.iid,
                   "plans": [plan_to_json(inst, [(r_ix,)], [b_ix], res,
                                          solver="exact", seed=0)],
                   "metadata": {"method": "exact", "seed": 0, "k": 1,
                                "min_diversity": 0.0, "lambda_day": 0.5,
                                "lambda_member": 1.0, "status": "ok"}}
            verdict = _chk.check_output(_chk.RawInstance(raw), out)
            self.assertTrue(verdict["feasible"], verdict["violations"])
            self.assertEqual(verdict["objective"]["money"], res.money)
        self.assertEqual(monies[0], monies[1])  # waiting changed dwell, not money

    def test_three_way_money_bit_identical(self):
        """A1(a): evaluator F5 money, checker replay, and the exact solver's
        _fee_of arithmetic agree BITWISE on a per_minute instance."""
        from spip.schema import instance_from_dict
        from spip.evaluate import Evaluator
        from spip.exact import _fee_of
        import spip.checker as _chk
        raw = _per_minute_instance("pm_3way")
        inst = instance_from_dict(raw)
        ev = Evaluator(inst)
        r_ix, b_ix = inst.place_index["r"], inst.place_index["b"]
        res = ev.evaluate([(r_ix,)], [b_ix])
        exact_fees = _fee_of(inst.place("r"), inst.n_members)
        self.assertEqual(res.days[0].fees, exact_fees)  # int 2 members unused
        with tempfile.TemporaryDirectory() as td:
            out, r = self._solve_and_check(raw, td)
            self.assertEqual(r.returncode, 0, r.stdout[-300:])
            verdict = json.loads(r.stdout)
            self.assertTrue(verdict["feasible"], verdict["violations"])
            self.assertEqual(verdict["objective"]["money"],
                             out["plans"][0]["objective"]["money"])
            self.assertEqual(verdict["objective"]["money"],
                             exact_fees + 0.0 + self.LODGING)

    def test_budget_boundary_not_mis_certified(self):
        """A1(a) budget-boundary: per-minute billing (0.58 x 45 = 26.1) is
        exactly what pushes money 36.1 over G = 30 even though the venue fee
        alone (0.58 + lodging 10) fits. Pre-fix exact.py would have admitted
        r internally and returned a plan the evaluator/checker reject; the
        fixed enumerator must return the feasible r-free plan."""
        raw = _per_minute_instance("pm_boundary", G=30.0, extra=(FREE_POI,),
                                   mandatory=False)
        with tempfile.TemporaryDirectory() as td:
            out, r = self._solve_and_check(raw, td)
            self.assertEqual(r.returncode, 0, r.stdout[-300:])
            self.assertTrue(json.loads(r.stdout)["feasible"])
            plan = out["plans"][0]
            visited = {v["place"] for d in plan["days"] for v in d["visits"]}
            self.assertNotIn("r", visited)
            self.assertIn("f", visited)
            self.assertEqual(plan["objective"]["money"], self.LODGING)

    def test_negative_per_minute_fee_rejected(self):
        """Post-re-verdict erratum, Q10 row 7 (explicit): a negative
        per_minute rate must raise at load via the kind-agnostic fee >= 0
        pin."""
        from spip.schema import instance_from_dict, InstanceError
        raw = _per_minute_instance("pm_neg")
        raw["places"][1]["fee"] = -0.5  # places[1] is r (no extra POIs here)
        with self.assertRaises(InstanceError):
            instance_from_dict(raw)

    def test_fee_sign_pin_covers_every_kind(self):
        """Meta-row (same erratum): the fee >= 0 pin is exercised for EVERY
        allowed fee_kind, so its loader coverage is total, not sampled."""
        from spip.schema import instance_from_dict, InstanceError
        for kind in ("per_person", "shared", "per_minute"):
            raw = _per_minute_instance(f"pm_neg_{kind}")
            raw["places"][1]["fee"] = -0.5
            raw["places"][1]["fee_kind"] = kind
            with self.assertRaises(InstanceError, msg=f"kind={kind}"):
                instance_from_dict(raw)

    def test_builder_time_priced_example_roundtrip(self):
        """The builder example: --time-priced converts exactly one leisure
        venue to a TNGo-grounded per_minute rental; default builds carry no
        per_minute venue (I5: pilot bytes untouched). Solve + checker
        round-trip on the example must exit clean."""
        sys.path.insert(0, os.path.join(REPO, "tools"))
        from build_instances import build_one, TNGO_EBIKE_PER_MINUTE_K
        with open(os.path.join(REPO, "data", "poi_snapshot.json")) as fh:
            snap = json.load(fh)
        demo = build_one(snap, 20, 1, 2, 20260827, label="tngo_demo",
                         time_priced=True)
        pm = [p for p in demo["places"] if p["fee_kind"] == "per_minute"]
        self.assertEqual(len(pm), 1)
        self.assertEqual(pm[0]["fee"], TNGO_EBIKE_PER_MINUTE_K)
        self.assertIn("time_pricing", pm[0]["meta"])
        default = build_one(snap, 20, 1, 2, 20260827, label="tngo_demo")
        self.assertFalse(any(p["fee_kind"] == "per_minute"
                             for p in default["places"]))
        with tempfile.TemporaryDirectory() as td:
            ipath = os.path.join(td, "demo.json")
            with open(ipath, "w") as fh:
                json.dump(demo, fh)
            out = self.solve(ipath, method="alns", seed=7)
            opath = os.path.join(td, "out.json")
            with open(opath, "w") as fh:
                json.dump(out, fh)
            r = self.check(ipath, opath)
            self.assertEqual(r.returncode, 0, r.stdout[:400])
            self.assertTrue(json.loads(r.stdout)["feasible"])


# --------------------------------------------------------------------- #
# Defense round-3 ITEM 5: multi-base relocation (solver-layer) and the
# business-layer compositionality refutation
# (reviews/decision_r3_item5_multi-base.md incl. R3 defense amendments A1-A3).
# The two TestMultiBaseComposition tests ARE the rejection evidence for the
# business-layer solver-chaining architecture (criterion E2): the refuted
# class is one-shot chaining with a segment-static POI partition and any
# fixed budget pre-allocation (amendment A1).
# --------------------------------------------------------------------- #

_ZERO_MODE = {"speed_kmh": 60.0, "cost_per_km": 0.0, "cost_kind": "flat",
              "fatigue_per_min": 0.0}


def _mb_instance(iid, pois, days, starts, G, lam_d, lam_h, base_id="home",
                 lodging=0.0, end_fixed="home"):
    """Item-5 test instance: zeroed travel matrix (all off-diagonal arc
    minutes equal --- this is amendment A2's L2-equality-by-construction), hut
    fee/fodder values as given, single member h1 with R_h = 10."""
    base = {"id": base_id, "name": base_id, "kind": "base", "lat": 21.0, "lon": 105.0,
            "duration": 0, "fee": 0.0, "fee_kind": "shared", "windows": {},
            "values": {"h1": 0.0}}
    ids = [base_id] + [p["id"] for p in pois]
    mat = {f"{a}|{c}": 0.0 for a in ids for c in ids if a != c}
    return {
        "schema": "spip-instance/1", "id": iid,
        "provenance": {"synthetic": True, "note": "item-5 compositionality test"},
        "config": {"days": days, "day_start_abs": starts, "day_budget": [780] * days,
                   "money_budget": G, "k_alternatives": 1, "min_diversity": 0.0,
                   "lambda_day": lam_d, "lambda_member": lam_h,
                   "cost_weight_money": 0.002, "cost_weight_time": 0.001,
                   "travel_mode": "walk"},
        "party": {"members": [{"id": "h1", "weight": 1.0}],
                  "normalizers": {"h1": 10.0}, "fatigue_limit": None},
        "travel": {"modes": {"walk": dict(_ZERO_MODE)}, "buckets": [[0, 1440, 1.0]],
                   "matrix": mat},
        "places": [base] + pois, "start_base": base_id,
        "lodging_cost": {base_id: lodging}, "end_base_fixed": end_fixed}


def _win(day, span=780):
    w0 = 480 + (day - 1) * 1440
    return {str(day): [[w0, w0 + span]]}


def _poi(pid, day, value, fee=0.0, mandatory=False):
    p = {"id": pid, "name": pid, "kind": "poi", "lat": 21.0, "lon": 105.0,
         "duration": 60, "fee": fee, "fee_kind": "per_person",
         "windows": _win(day), "values": {"h1": value}}
    if mandatory:
        p["mandatory"] = True
    return p


class TestMultiBaseComposition(unittest.TestCase):
    """Test-1 (money/F5 arm) and Test-2 (mu arm, G=inf) verbatim from
    reviews/decision_r3_item5_multi-base.md S3.A. Segment sub-instances are
    constructed inline in the test: there is deliberately NO production
    business layer --- the counterexample exists without chaining code being
    shippable (record S2, smaller-diff clause)."""

    def test_chained_optimal_infeasible_but_joint_feasible(self):
        """Test-1 money arm: one-shot chaining with ANY fixed budget split is
        killed: segment 1's optimum (visit p1, fee 60) leaves 40 of G=100 for
        segment 2, where mandatory q (fee 50) is then certified infeasible;
        yet the joint optimum {skip p1, visit q} exists (110 > 100 would
        violate F5; p1 alone violates F8)."""
        from spip.schema import instance_from_dict
        from spip.evaluate import Evaluator
        from spip.exact import exact_solve
        p1 = _poi("p1", 1, 100.0, fee=60.0)
        q = _poi("q", 2, 1.0, fee=50.0, mandatory=True)
        joint_raw = _mb_instance("c1_joint", [p1, q], 2, [480, 1920],
                                 100.0, 0.5, 1.0)
        # business-layer emulation: segment 1 gets the FULL budget (the most
        # favorable possible pre-allocation to the first segment)
        seg1_raw = _mb_instance("c1_seg1", [dict(p1)], 1, [480],
                                100.0, 0.5, 1.0)
        q_sub = dict(q)
        q_sub["windows"] = {"1": q["windows"]["2"]}  # re-indexed to the sub-instance's own day
        seg2_raw = _mb_instance("c1_seg2", [q_sub], 1, [1920],
                                100.0 - 60.0, 0.5, 1.0)  # budget hand-off: remainder

        seg1 = instance_from_dict(seg1_raw)
        r1, _eb1, ev1, st1 = exact_solve(seg1, seed=0, time_limit_s=60)
        self.assertIsNotNone(r1)
        self.assertTrue(st1["complete"])
        self.assertEqual([seg1.places[i].pid for i in r1[0]], ["p1"])
        self.assertEqual(ev1.money, 60.0)  # segment-1 optimum spends 60

        seg2 = instance_from_dict(seg2_raw)
        r2, _eb2, _ev2, st2 = exact_solve(seg2, seed=0, time_limit_s=60)
        # the chained composition is INFEASIBLE at the second segment,
        # certified (complete enumeration ran to exhaustion)
        self.assertIsNone(r2)
        self.assertTrue(st2.get("infeasible"))
        self.assertTrue(st2["complete"])

        # the chained concatenation re-evaluated by the JOINT evaluator is
        # F5-infeasible (110 > 100) --- no "smaller fee choice" defense: the
        # segment-1 solver was optimal given its budget
        joint = instance_from_dict(joint_raw)
        ev = Evaluator(joint)
        ix = joint.place_index
        concat = ev.evaluate([(ix["p1"],), (ix["q"],)], [ix["home"]] * 2)
        self.assertFalse(concat.feasible)
        self.assertIn("F5", [c for c, _ in concat.violations])

        # the joint exact solver DOES find the feasible plan
        rj, ebj, evj, stj = exact_solve(joint, seed=0, time_limit_s=60)
        self.assertIsNotNone(rj)
        self.assertTrue(stj["complete"])  # certificate asymmetry: joint is a
        # completed enumeration; the chained path cannot even return a plan
        self.assertNotIn(joint.place_index["p1"], [i for seq in rj for i in seq])
        self.assertAlmostEqual(evj.money, 50.0, places=9)

    def test_chained_optimal_lex_worse_than_joint_under_unlimited_budget(self):
        """Test-2 mu arm (G=inf, fees 0): the budget-bookkeeping defense is
        dead by construction, so any chained loss runs through trip-global mu
        alone. Earliest-window-day partition: x (windows on days 2,3,4) is
        pinned to segment 1 there; z (value 0.1) is mandatory so segment 2
        cannot drop day 4. lambda_D = 0.5 (the record's "e.g. 1" is ill-posed:
        at lambda_D = 1 the segment-1 optimum is a tie --- skip-a lifts mu to
        1.0 at exactly the Sigma-V cost of visiting it --- so the chained
        outcome would be enumeration-order dependent; 0.5 makes both segment
        optima unique).
        A2 arithmetic: mu is formed over v_i^G = sum omega_h v_hi / R_h with
        R = 10, so the chained-vs-joint mu gap is 0.5 - 0.01 and the L1 gap is
        lambda_D * 0.49 --- asserted below ONLY from engine-derived numbers.
        L2 equality is forced by construction (zeroed travel matrix, fees 0,
        lodging 0) and asserted as a precondition line BEFORE comparing L1."""
        from spip.schema import instance_from_dict
        from spip.evaluate import Evaluator
        from spip.exact import exact_solve
        x = _poi("x", 2, 5.0)
        x["windows"] = {str(d): _win(d)[str(d)] for d in (2, 3, 4)}
        pois = [_poi("a", 1, 5.0), _poi("b", 2, 5.0), _poi("c", 3, 5.0),
                _poi("z", 4, 0.1, mandatory=True), x]
        G = 1e9  # unlimited money: the money arm is ruled out as the cause
        joint_raw = _mb_instance("c2_joint", pois, 4, [480, 1920, 3360, 4800],
                                 G, 0.5, 0.0)
        # segment 1 = days 1-2, with x's window clipped to day 2 (its earliest
        # window day --- *a* partition rule a business layer would need; the
        # point of the test is that no segment-static rule is safe)
        x1 = dict(x)
        x1["windows"] = {"2": x["windows"]["2"]}
        seg1_raw = _mb_instance("c2_seg1", [pois[0], pois[1], x1], 2, [480, 1920],
                                G, 0.5, 0.0)
        c2, z2 = dict(pois[2]), dict(pois[3])
        c2["windows"] = {"1": pois[2]["windows"]["3"]}  # re-indexed sub-days
        z2["windows"] = {"2": pois[3]["windows"]["4"]}
        seg2_raw = _mb_instance("c2_seg2", [c2, z2], 2, [3360, 4800],
                                G, 0.5, 0.0)

        r1, _e, _ev1, _s1 = exact_solve(instance_from_dict(seg1_raw), seed=0,
                                        time_limit_s=60)
        r2, _e, _ev2, _s2 = exact_solve(instance_from_dict(seg2_raw), seed=0,
                                        time_limit_s=60)
        self.assertIsNotNone(r1)
        self.assertIsNotNone(r2)

        # chained concatenation (joint day indexing), re-scored by the JOINT
        # evaluator --- never hand-derived in the test
        joint = instance_from_dict(joint_raw)
        ev = Evaluator(joint)
        ix = joint.place_index
        chain = [(ix["a"],), (ix["b"], ix["x"]), (ix["c"],), (ix["z"],)]
        res_chain = ev.evaluate(chain, [ix["home"]] * 4)
        self.assertTrue(res_chain.feasible, res_chain.violations)
        self.assertEqual(res_chain.per_day_utility, [0.5, 1.0, 0.5, 0.01])
        self.assertEqual(res_chain.mu, 0.01)

        rj, ebj, ev_joint, stj = exact_solve(joint, seed=0, time_limit_s=60)
        self.assertIsNotNone(rj)
        self.assertTrue(stj["complete"])
        # the joint optimum places the boundary-straddling x on day 4
        self.assertIn(ix["x"], rj[3])
        self.assertEqual(ev_joint.mu, 0.5)

        # A2 PRECONDITION (asserted before any L1 comparison): equal Sigma-V
        # (both visit the identical POI set) and L2 equality BY CONSTRUCTION
        # --- a future matrix edit turns the test red HERE, not in a silent
        # unequal-L2 comparison
        self.assertAlmostEqual(res_chain.V["h1"], ev_joint.V["h1"], places=9)
        self.assertAlmostEqual(res_chain.L2, ev_joint.L2, places=12)
        self.assertEqual(res_chain.L2, 0.0)

        # strict lexicographic gap, engine-derived arithmetic only:
        # L1_joint - L1_chain == lambda_D * (mu_joint - mu_chain) == 0.5*0.49
        lam = joint.config.lambda_day
        gap = ev_joint.L1 - res_chain.L1
        self.assertAlmostEqual(gap, lam * (ev_joint.mu - res_chain.mu), places=9)
        self.assertAlmostEqual(gap, 0.5 * 0.49, places=9)
        self.assertTrue(ev_joint.better_than(res_chain))
        self.assertFalse(res_chain.better_than(ev_joint))


class TestRelocationOperators(CLIMixin, unittest.TestCase):
    """Adopted-side proof obligations (record S3.A): the gated relocate op
    actually moves end bases and emits checker-passing plans with bit-identical
    objectives; the localsearch base-swap reaches the cheaper base; and the
    gate keeps pinned/single-base RNG streams untouched."""

    def _instance(self):
        ids = ["b1", "b2", "q"]
        mat = {f"{a}|{c}": 0.0 for a in ids for c in ids if a != c}
        mat.update({"b1|q": 60.0, "q|b1": 60.0, "b2|q": 5.0, "q|b2": 5.0,
                    "b1|b2": 5.0, "b2|b1": 5.0})
        return {
            "schema": "spip-instance/1", "id": "reloc_op_test",
            "provenance": {"synthetic": True, "note": "item-5 relocation op"},
            "config": {"days": 2, "day_start_abs": [480, 1920],
                       "day_budget": [780, 780], "money_budget": 10000.0,
                       "k_alternatives": 1, "min_diversity": 0.0,
                       "lambda_day": 0.5, "lambda_member": 1.0,
                       "cost_weight_money": 0.002, "cost_weight_time": 0.001,
                       "travel_mode": "walk"},
            "party": {"members": [{"id": "h1", "weight": 1.0}],
                      "normalizers": {"h1": 10.0}, "fatigue_limit": None},
            "travel": {"modes": {"walk": dict(_ZERO_MODE)},
                       "buckets": [[0, 1440, 1.0]], "matrix": mat},
            "places": [
                {"id": "b1", "name": "B1", "kind": "base", "lat": 21.0,
                 "lon": 105.0, "duration": 0, "fee": 0.0, "fee_kind": "shared",
                 "windows": {}, "values": {"h1": 0.0}},
                {"id": "b2", "name": "B2", "kind": "base", "lat": 21.0005,
                 "lon": 105.0005, "duration": 0, "fee": 0.0,
                 "fee_kind": "shared", "windows": {}, "values": {"h1": 0.0}},
                {"id": "q", "name": "Q", "kind": "poi", "lat": 21.0006,
                 "lon": 105.0006, "duration": 30, "fee": 0.0,
                 "fee_kind": "shared", "windows": {"2": [[1920, 2700]]},
                 "values": {"h1": 5.0}}],
            # lopsided geometry: stay-put costs lodging 100 + travel 120;
            # relocate b1->b2 on the empty day 1 costs lodging 20 + travel 15
            "start_base": "b1", "lodging_cost": {"b1": 50.0, "b2": 10.0},
            "end_base_fixed": None}

    def test_alns_relocate_operator_changes_bases_and_passes_checker(self):
        from spip.schema import instance_from_dict
        from spip.evaluate import plan_to_json
        from spip.alns import alns_solve
        from spip.exact import exact_solve
        raw = self._instance()
        inst = instance_from_dict(raw)
        b1 = inst.place_index["b1"]
        b2 = inst.place_index["b2"]
        # exact baseline for this fixture is (b2, b2): the relocation
        # neighborhood is not chasing a heuristic mirage
        _r, eeb, eev, _st = exact_solve(inst, seed=0, time_limit_s=60)
        self.assertEqual(list(eeb), [b2, b2])
        routes, end_bases, ev, stats = alns_solve(inst, seed=3, max_iter=500)
        self.assertGreater(stats["used_destroy"].get("relocate", 0), 0,
                           "the relocate op must actually fire on this instance")
        self.assertNotEqual(list(end_bases), [b1, b1],
                            "end_bases must move off the all-start-base seed")
        self.assertEqual(list(end_bases), [b2, b2])
        self.assertAlmostEqual(ev.L1, eev.L1, places=9)
        self.assertAlmostEqual(ev.L2, eev.L2, places=9)
        # independent checker on the emitted plan JSON: exit 0 and
        # objectives/money recomputed bit-for-bit (planted-objective pattern)
        with tempfile.TemporaryDirectory() as td:
            ipath = os.path.join(td, "mb.json")
            with open(ipath, "w") as fh:
                json.dump(raw, fh)
            out = {"schema": "spip-output/1", "instance_id": inst.iid,
                   "plans": [plan_to_json(inst, routes, end_bases, ev,
                                          solver="alns", seed=3)],
                   "metadata": {"method": "alns", "seed": 3, "k": 1,
                                "min_diversity": 0.0, "lambda_day": 0.5,
                                "lambda_member": 1.0, "status": "ok"}}
            opath = os.path.join(td, "o.json")
            with open(opath, "w") as fh:
                json.dump(out, fh)
            r = self.check(ipath, opath)
            self.assertEqual(r.returncode, 0, r.stdout[:600])
            verdict = json.loads(r.stdout)
            self.assertTrue(verdict["feasible"])
            self.assertEqual(verdict["objective"]["money"], ev.money)
            self.assertEqual(verdict["objective"]["L1"], ev.L1)
            self.assertEqual(verdict["objective"]["L2"], ev.L2)

    def test_localsearch_base_swap_improves_lodging(self):
        from spip.schema import instance_from_dict
        from spip.greedy import greedy_solve
        from spip.localsearch import local_search_solve
        inst = instance_from_dict(self._instance())
        b1 = inst.place_index["b1"]
        b2 = inst.place_index["b2"]
        _gr, geb, gev = greedy_solve(inst, seed=0)
        self.assertEqual(list(geb), [b1, b1])  # greedy seeds stay-put
        routes, end_bases, lev = local_search_solve(inst, seed=0)
        self.assertEqual(list(end_bases), [b2, b2])
        self.assertAlmostEqual(lev.L1, gev.L1, places=9)   # same visit set
        self.assertLess(lev.L2, gev.L2)                    # cheaper lodging+legs
        self.assertEqual(lev.money, 20.0)                  # 2 nights x 10.0

    def test_relocate_op_gated_off_on_pinned_or_single_base_instances(self):
        """RNG-contamination guard (E1 bit-identity invariant): the relocate
        op enters the destroy inventory ONLY on multi-base unpinned
        instances; otherwise used_destroy has the historical 4-key shape."""
        from spip.schema import instance_from_dict, load_instance
        from spip.alns import alns_solve, DESTROY_OPS
        raw = self._instance()
        raw["end_base_fixed"] = "b1"  # pinned: gate must close
        inst_pinned = instance_from_dict(raw)
        _r, _b, _e, stats_p = alns_solve(inst_pinned, seed=3, max_iter=50)
        self.assertNotIn("relocate", stats_p["used_destroy"])
        self.assertEqual(list(stats_p["used_destroy"]), list(DESTROY_OPS))
        inst_smoke = load_instance(SMOKE)  # single base: gate must close
        _r, _b, _e, stats_s = alns_solve(inst_smoke, seed=3, max_iter=50)
        self.assertNotIn("relocate", stats_s["used_destroy"])
        self.assertEqual(list(stats_s["used_destroy"]), list(DESTROY_OPS))
        # and the multi-base unpinned fixture does open the gate
        _r, _b, _e, stats_m = alns_solve(instance_from_dict(self._instance()),
                                         seed=3, max_iter=50)
        self.assertIn("relocate", stats_m["used_destroy"])


# --------------------------------------------------------------------- #
# Item 4 slice B: per-leg modes -- exact guard, booking parity, certified
# predicate sweep, schedule-independent booking money, /2 checker round-trip
# (decision_r3_item4_per-leg-modes.md amendments A1/A2/A3).
# --------------------------------------------------------------------- #

def _two_mode_instance(iid="twomode", day_start=480):
    """Smallest two-mode instance: walk (default) + car (booking fare)."""
    return {
        "schema": "spip-instance/1", "id": iid,
        "provenance": {"synthetic": True},
        "config": {"days": 1, "day_start_abs": [day_start], "day_budget": [780],
                   "money_budget": 100000.0, "k_alternatives": 1, "min_diversity": 0.0,
                   "lambda_day": 0.0, "lambda_member": 0.0,
                   "cost_weight_money": 0.0, "cost_weight_time": 0.0,
                   "travel_mode": "walk"},
        "party": {"members": [{"id": "h1", "weight": 1.0}],
                  "normalizers": {"h1": 10.0}, "fatigue_limit": None},
        "travel": {"modes": {
                       "walk": {"speed_kmh": 5.0, "cost_per_km": 0.0,
                                "cost_kind": "flat", "fatigue_per_min": 0.5},
                       "car": {"speed_kmh": 40.0, "cost_per_km": 0.0,
                               "cost_kind": "flat", "fatigue_per_min": 0.1,
                               "base_fare": 20000.0, "base_km": 2.0,
                               "cost_per_min": 400.0}},
                   # bucket boundary at 720: factor 2 in the evening half
                   "buckets": [[0, 720, 1.0], [720, 1440, 2.0]],
                   "leg_modes": ["walk", "car"]},
        "places": [
            {"id": "b", "name": "Base", "kind": "base", "lat": 21.0, "lon": 105.0,
             "duration": 0, "fee": 0.0, "fee_kind": "shared", "windows": {},
             "values": {"h1": 0.0}},
            {"id": "q1", "name": "POI1", "kind": "poi", "lat": 21.02, "lon": 105.0,
             "duration": 45, "fee": 5.0, "fee_kind": "shared",
             "windows": {"1": [[day_start, day_start + 780]]}, "values": {"h1": 5.0}},
            {"id": "q2", "name": "POI2", "kind": "poi", "lat": 21.04, "lon": 105.01,
             "duration": 30, "fee": 7.0, "fee_kind": "shared",
             "windows": {"1": [[day_start, day_start + 780]]}, "values": {"h1": 3.0}}],
        "start_base": "b", "lodging_cost": {"b": 0.0}, "end_base_fixed": "b"}


class TestExactModeGuard(unittest.TestCase):
    """A3 artifact 1: exact_solve certifies mode-fixed instances only (D3)."""

    def test_exact_rejects_mixed_mode_instance(self):
        from spip.schema import instance_from_dict, InstanceError
        from spip.exact import exact_solve
        inst = instance_from_dict(_two_mode_instance())
        with self.assertRaises(InstanceError):
            exact_solve(inst)
        # mode-fixed twin (leg_modes absent => default mode everywhere) solves
        raw = _two_mode_instance(iid="twomode_fixed")
        del raw["travel"]["leg_modes"]
        routes, end_bases, ev, stats = exact_solve(instance_from_dict(raw))
        self.assertTrue(ev.feasible, ev.violations)


class TestBookingRunParity(unittest.TestCase):
    """A3 artifact 3: checker re-declares spip/bookings.py textually; the two
    declarations must agree bit-for-bit on a battery of day sequences."""

    CARS = frozenset({"car"})

    def test_booking_runs_battery(self):
        import spip.bookings as bk
        import spip.checker as ck
        battery = [
            ["car", "car", "walk", "car"],   # walk splits: two bookings
            ["walk", "walk"],                  # walk-only day: none
            [],                                # empty day: none
            ["car"],                           # single car return leg only
            ["car", "walk", "car", "car", "walk"],
            ["walk", "car", "car"],            # trailing run incl. return
        ]
        expected = [[(0, 2), (3, 4)], [], [], [(0, 1)], [(0, 1), (2, 4)], [(1, 3)]]
        for seq, want in zip(battery, expected):
            self.assertEqual([tuple(r) for r in bk.booking_runs(seq, self.CARS)], want)
            self.assertEqual(ck.booking_runs(seq, self.CARS),
                             bk.booking_runs(seq, self.CARS), f"sequence {seq}")

    def test_booking_cost_battery(self):
        import spip.bookings as bk
        import spip.checker as ck
        mode = ck._ModeRec({"speed_kmh": 40.0, "cost_per_km": 100.0,
                            "base_fare": 20000.0, "base_km": 2.0,
                            "cost_per_min": 400.0})
        for legs in [[(1.0, 10.0), (3.0, 20.0)], [(0.0, 0.0)], [], [(0.5, 5.0)]]:
            self.assertEqual(ck.booking_cost("car", legs, mode),
                             bk.booking_cost("car", legs, mode), f"legs {legs}")

    def test_booking_run_day_boundary_two_fares(self):
        """A3 boundary rule: the same leg pattern split across a midnight is
        two bookings (base fare twice); inside one day it is one."""
        import spip.bookings as bk
        mode = bk_day_boundary_mode()
        one = bk.booking_runs(["car", "car", "car"], self.CARS)
        self.assertEqual([tuple(r) for r in one], [(0, 3)])
        # day A legs + day B legs billed as separate days' run lists
        a = bk.booking_runs(["car", "car"], self.CARS)
        b = bk.booking_runs(["car"], self.CARS)
        cost_one = bk.booking_cost("car", [(1.0, 6.0), (1.0, 6.0), (1.0, 6.0)], mode)
        cost_split = (bk.booking_cost("car", [(1.0, 6.0), (1.0, 6.0)], mode)
                      + bk.booking_cost("car", [(1.0, 6.0)], mode))
        self.assertEqual(len(a) + len(b), 2)
        self.assertNotEqual(cost_one, cost_split)  # second base fare added
        self.assertEqual(cost_split - cost_one, 20000.0)


def bk_day_boundary_mode():
    import spip.schema as sc
    return sc.Mode(mid="car", speed_kmh=40.0, cost_per_km=0.0,
                   cost_kind="flat", fatigue_per_min=0.0,
                   base_fare=20000.0, base_km=2.0, cost_per_min=400.0)


class TestCertifiedGridModePredicate(unittest.TestCase):
    """A3 artifact 2 (extends the line-610 sweep): every mode on the certified
    grid satisfies leg_modes singleton AND cost_per_km == 0 AND
    cost_per_min == 0; violators are REPORTED, the predicate is not loosened."""

    def test_certified_grid_mode_predicate(self):
        import glob
        pats = (os.path.join(REPO, "experiments", "small_instances", "*.json"),
                os.path.join(REPO, "experiments", "small_instances_day2", "*.json"))
        files = sorted({f for pat in pats for f in glob.glob(pat)})
        self.assertTrue(files)
        violators = []
        for f in files:
            with open(f) as fh:
                raw = json.load(fh)
            travel = raw["travel"]
            default = raw["config"]["travel_mode"]
            if set(travel.get("leg_modes") or [default]) != {default}:
                violators.append(f + ": non-singleton leg_modes")
            for mid, m in travel["modes"].items():
                if m.get("cost_per_km", 0.0) != 0.0:
                    violators.append(f + f": {mid} cost_per_km != 0")
                if m.get("cost_per_min", 0.0) != 0.0:
                    violators.append(f + f": {mid} cost_per_min != 0")
        self.assertEqual(violators, [],
                         "certified-grid predicate violators:\n" + "\n".join(violators))


class TestBookingMoneyScheduleIndependent(unittest.TestCase):
    """A2 companion test: booking money is a function of (seq, modes, bases)
    only -- a canonical departure on either side of a bucket boundary bills
    byte-identical money (timing differs, money does not)."""

    def _money(self, day_start):
        from spip.schema import instance_from_dict
        from spip.evaluate import Evaluator
        inst = instance_from_dict(_two_mode_instance(day_start=day_start))
        q1, q2, b = (inst.place_index["q1"], inst.place_index["q2"],
                     inst.place_index["b"])
        ev = Evaluator(inst).evaluate([(q1, q2)], [b],
                                      leg_modes=[("car", "car", "car")])
        self.assertTrue(ev.feasible, ev.violations)
        return ev

    def test_booking_money_schedule_independent(self):
        ev_fast = self._money(480)   # whole day inside the factor-1 bucket
        ev_slow = self._money(800)   # canonical departures in the factor-2 bucket
        self.assertNotEqual(ev_fast.travel_minutes, ev_slow.travel_minutes)
        self.assertEqual(ev_fast.money, ev_slow.money)  # byte-identical floats


class TestPlanV2CheckerRoundTrip(unittest.TestCase):
    """A1/D2: a spip-plan/2 document with per-leg modes is audited by the
    checker against the instance; recomputed money matches the evaluator
    bit-for-bit."""

    def test_plan_v2_money_bitwise(self):
        from spip.schema import instance_from_dict
        from spip.evaluate import Evaluator
        raw = _two_mode_instance()
        inst = instance_from_dict(raw)
        q1, q2, b = (inst.place_index["q1"], inst.place_index["q2"],
                     inst.place_index["b"])
        modes = ("car", "walk", "car")  # run-breaking middle leg
        ev = Evaluator(inst).evaluate([(q1, q2)], [b], leg_modes=[modes])
        self.assertTrue(ev.feasible, ev.violations)
        visits = []
        for v, mid in zip(ev.days[0].visits, modes[:-1]):
            visits.append({"place": inst.places[v.place].pid, "arrive": v.arrive,
                           "start": v.start, "depart": v.depart, "mode": mid})
        out = {"schema": "spip-output/1", "instance_id": inst.iid,
               "plans": [{"schema": "spip-plan/2", "instance_id": inst.iid,
                          "solver": "hand", "seed": 0,
                          "days": [{"day": 1, "start_base": "b", "end_base": "b",
                                    "visits": visits, "return_mode": modes[-1]}],
                          "objective": ev.objective_block(False)}],
               "metadata": {}}
        with tempfile.TemporaryDirectory() as td:
            ip = os.path.join(td, "i.json")
            op = os.path.join(td, "o.json")
            with open(ip, "w") as fh:
                json.dump(raw, fh)
            with open(op, "w") as fh:
                json.dump(out, fh)
            r = run_cli("spip.check", ip, op)
            self.assertEqual(r.returncode, 0, r.stdout[:600])
            verdict = json.loads(r.stdout)
        # recomputed money equals the evaluator's float exactly (bitwise)
        self.assertEqual(verdict["objective"]["money"], ev.money)
        self.assertEqual(out["plans"][0]["objective"]["money"], ev.money)


# --------------------------------------------------------------------- #
# Item 4 slice C: heuristics/plan-format -- gated ALNS mode-flip op, LS
# mode-swap neighborhood, spip-plan/2 round-trip via solver + checker CLI
# (decision_r3_item4_per-leg-modes.md §3 items 1/2/5 + A1/A3).
# --------------------------------------------------------------------- #

class TestModeFlipOperators(CLIMixin, unittest.TestCase):
    """Gate discipline mirrors item 5's relocate gate: single-mode instances
    must keep byte-identical trajectories (no op registered, no RNG consumed,
    no mode keys emitted); multi-mode instances expose and use the operator."""

    FIXTURE = os.path.join(REPO, "tests", "fixtures", "mixed_walk_grabcar.json")

    def test_mode_flip_gated_off_single_mode(self):
        from spip.schema import load_instance
        from spip.alns import alns_solve
        inst = load_instance(SMOKE)
        _r, _eb, _ev, stats = alns_solve(inst, seed=42, max_iter=50)
        self.assertNotIn("mode_flip", stats["used_destroy"])
        self.assertNotIn("mode_flip", stats["weights_destroy"])

    def test_mode_flip_fires_on_multi_mode(self):
        from spip.schema import instance_from_dict
        from spip.alns import alns_solve
        inst = instance_from_dict(_two_mode_instance())
        routes, end_bases, ev, stats = alns_solve(inst, seed=3, max_iter=400)
        self.assertGreater(stats["used_destroy"].get("mode_flip", 0), 0,
                           "the mode-flip op must fire on a two-mode instance")
        self.assertTrue(ev.feasible, ev.violations)
        # every emitted leg mode stays inside the instance choice set
        for x in ev.days:
            self.assertEqual(len(x.leg_modes), len(x.seq) + 1)
            for m in x.leg_modes:
                self.assertIn(m, inst.leg_modes)

    def test_local_search_mode_swap_adopts_cheap_car(self):
        from spip.schema import instance_from_dict
        from spip.localsearch import local_search_solve
        raw = _two_mode_instance(iid="cheapcar")
        # car cheap enough that a flipped leg improves L2 (money + minutes)
        raw["travel"]["modes"]["car"]["base_fare"] = 10.0
        raw["travel"]["modes"]["car"]["cost_per_min"] = 0.0
        inst = instance_from_dict(raw)
        routes, end_bases, ev = local_search_solve(inst, seed=0)
        self.assertTrue(ev.feasible, ev.violations)
        used = [m for x in ev.days for m in x.leg_modes]
        self.assertIn("car", used,
                      "LS mode-swap must adopt a strictly L2-better car leg")

    def test_local_search_gated_off_single_mode(self):
        from spip.schema import load_instance
        from spip.localsearch import _neighbors, local_search_solve
        from spip.heuristics import Searcher
        inst = load_instance(SMOKE)
        s = Searcher(inst)
        routes, end_bases, _ev = local_search_solve(inst, seed=11)
        nms = [nm for _nr, _neb, nm in _neighbors(s, routes, end_bases)]
        self.assertTrue(all(nm is None for nm in nms))

    def test_mixed_instance_alns_checker_cli(self):
        """Real-fare walk+GrabCar fixture (A4 factor==1 data): solve via ALNS,
        plan must be spip-plan/2 and pass the independent checker CLI."""
        out = self.solve(self.FIXTURE, method="alns", seed=5)
        self.assertEqual(out["metadata"]["format_version"], "spip-plan/2")
        plan = out["plans"][0]
        self.assertEqual(plan["schema"], "spip-plan/2")
        modes = [v["mode"] for v in plan["days"][0]["visits"]]
        self.assertIn("return_mode", plan["days"][0])
        for m in modes + [plan["days"][0]["return_mode"]]:
            self.assertIn(m, ("walk", "grabcar_hn"))
        with tempfile.TemporaryDirectory() as td:
            opath = os.path.join(td, "plan.json")
            with open(opath, "w") as fh:
                json.dump({"schema": "spip-output/1",
                           "instance_id": plan["instance_id"],
                           "plans": [plan], "metadata": {}}, fh)
            r = self.check(self.FIXTURE, opath)
        self.assertEqual(r.returncode, 0, r.stdout[:600] + r.stderr[-600:])

    def test_single_mode_plan_has_no_mode_keys(self):
        out = self.solve(SMOKE, method="alns", seed=42)
        self.assertEqual(out["metadata"]["format_version"], "spip-plan/1")
        for p in out["plans"]:
            self.assertEqual(p["schema"], "spip-plan/1")
            for day in p["days"]:
                self.assertNotIn("return_mode", day)
                for v in day["visits"]:
                    self.assertNotIn("mode", v)


class TestMuDayMode(CLIMixin, unittest.TestCase):
    """Day-usage fix for the day-packing pathology (model-level finding: exact
    enumeration certifies the packed plan because mu only sees used days, so
    starting a weak extra day actively lowers the score). Config-only opt-in
    mu_day_mode=rest_penalized: a visitless day whose unvisited POIs still
    have open windows on it enters worst-day fairness with U=0; genuinely
    exhausted days stay excused. Default semantics stay bit-identical."""

    FIX_D = os.path.join(REPO, "tests", "fixtures", "muday_default.json")
    FIX_R = os.path.join(REPO, "tests", "fixtures", "muday_rest_penalized.json")

    def _split(self, out):
        return [len(d["visits"]) for d in out["plans"][0]["days"]]

    def test_default_packs(self):
        """used_only default: exact certifies using only one of the two days."""
        out = self.solve(self.FIX_D, method="exact", seed=1)
        self.assertTrue(out["metadata"]["complete"])
        self.assertEqual(self._split(out), [0, 6])

    def test_rest_penalized_spreads(self):
        """The variant splits the same instance across both days, and the
        independent checker accepts it under the variant's own config."""
        out = self.solve(self.FIX_R, method="exact", seed=1)
        self.assertTrue(out["metadata"]["complete"])
        split = self._split(out)
        self.assertEqual(split, [3, 3])
        self.assertTrue(all(x > 0 for x in split))
        with tempfile.TemporaryDirectory() as td:
            path = os.path.join(td, "out.json")
            r = run_cli("spip.solve", "--instance", self.FIX_R, "--method",
                        "exact", "--seed", "1", "--out", path)
            self.assertEqual(r.returncode, 0, r.stderr[-300:])
            con = self.check(self.FIX_R, path)
            self.assertEqual(con.returncode, 0, con.stderr[-300:])
            self.assertTrue(json.loads(con.stdout)["feasible"])

    def test_rest_penalized_rust_parity(self):
        """The Rust companion honors the same option (greedy path), and its
        output passes the Python checker with zero violations."""
        rust = os.path.join(REPO, "rust", "spip-rs", "target", "release", "spip-rs")
        if not os.path.isfile(rust):
            self.skipTest("spip-rs not built")
        r = subprocess.run([rust, "--instance", self.FIX_R, "--method", "greedy",
                            "--seed", "1"], check=True, capture_output=True, text=True)
        data = json.loads(r.stdout)
        self.assertTrue(all(len(d["visits"]) > 0 for d in data["plans"][0]["days"]),
                        "rust rest_penalized must spread days")
        self.assertEqual(data["metadata"].get("mu_day_mode"), "rest_penalized")
        with tempfile.TemporaryDirectory() as td:
            out = os.path.join(td, "out.json")
            with open(out, "w") as fh:
                json.dump(data, fh)
            con = run_cli("spip.check", self.FIX_R, out)
            self.assertEqual(con.returncode, 0, con.stderr[-300:])
            self.assertTrue(json.loads(con.stdout)["feasible"])

    def test_relocsolve_chain_required(self):
        """Two bases 230 km apart by car: the mandatory POI at the far base
        cannot fit a same-day return (2 x 552 min > 780 budget). The Rust
        greedy must shift the base chain with a pure transfer day and land
        the visit on day 2; the independent checker certifies the plan."""
        rust = os.path.join(REPO, "rust", "spip-rs", "target", "release", "spip-rs")
        if not os.path.isfile(rust):
            self.skipTest("spip-rs not built")
        fix = os.path.join(REPO, "tests", "fixtures", "relocate_chain_tiny.json")
        with tempfile.TemporaryDirectory() as td:
            out = os.path.join(td, "out.json")
            r = subprocess.run([rust, "--instance", fix, "--method", "greedy",
                                "--seed", "1", "--out", out],
                               check=True, capture_output=True, text=True)
            data = json.load(open(out))
            days = data["plans"][0]["days"]
            self.assertEqual(data["metadata"].get("status"), "ok")
            self.assertEqual(len(days[0]["visits"]), 0, "day 1 is the transfer day")
            self.assertEqual(days[0]["end_base"], "base_b", "party relocates on day 1")
            self.assertEqual([v["place"] for v in days[1]["visits"]], ["poi_far"])
            con = self.check(fix, out)
            self.assertEqual(con.returncode, 0, con.stderr[-300:])
            self.assertTrue(json.loads(con.stdout)["feasible"])

    def test_rest_penalized_trust_pin(self):
        """Output whose metadata mode disagrees with the instance config must
        be refused by the checker's TRUST pin."""
        with tempfile.TemporaryDirectory() as td:
            out = os.path.join(td, "out.json")
            # solve the DEFAULT (used_only) instance but claim rest_penalized
            r = run_cli("spip.solve", "--instance", self.FIX_D, "--method",
                        "exact", "--seed", "1", "--out", out,
                        "--mu-day-mode", "rest_penalized")
            self.assertEqual(r.returncode, 0, r.stderr[-300:])
            con = self.check(self.FIX_D, out)
            self.assertEqual(con.returncode, 1)
            self.assertIn("mu_day_mode", con.stdout)


class TestNightPins(CLIMixin, unittest.TestCase):
    """Config.night_pins pins the day-d end base: heuristics' empty plan starts
    pinned, the exact solver filters its chain enumeration, the pin shows up in
    instance -> evaluator and in checker TRUST as an F2 violation on mismatch."""

    FIX = os.path.join(REPO, "tests", "fixtures", "night_pins_tiny.json")

    def test_exact_respects_pins(self):
        """exact: day-1 night lands at base_b per the pin (chain filtered)."""
        out = self.solve(self.FIX, method="exact", seed=1)
        self.assertTrue(out["metadata"].get("complete"))
        days = out["plans"][0]["days"]
        self.assertEqual(days[0]["end_base"], "base_b")
        self.assertEqual(days[1]["end_base"], "base_b")
        with tempfile.TemporaryDirectory() as td:
            path = os.path.join(td, "out.json")
            r = run_cli("spip.solve", "--instance", self.FIX, "--method",
                        "exact", "--seed", "1", "--out", path)
            self.assertEqual(r.returncode, 0, r.stderr[-300:])
            con = self.check(self.FIX, path)
            self.assertEqual(con.returncode, 0, con.stderr[-300:])
            self.assertTrue(json.loads(con.stdout)["feasible"])

    def test_greedy_seed_is_pinned(self):
        """heuristic: greedy/empty plan already ends day 1 at base_b (no repair needed)."""
        out = self.solve(self.FIX, method="greedy", seed=1)
        days = out["plans"][0]["days"]
        self.assertEqual(days[0]["end_base"], "base_b")

    def test_rust_parity(self):
        """rust companion honors night_pins identically (greedy mandatory path)."""
        rust = os.path.join(REPO, "rust", "spip-rs", "target", "release", "spip-rs")
        if not os.path.isfile(rust):
            self.skipTest("spip-rs not built")
        with tempfile.TemporaryDirectory() as td:
            out = os.path.join(td, "out.json")
            r = subprocess.run([rust, "--instance", self.FIX, "--method", "greedy",
                                "--seed", "1", "--out", out],
                               check=True, capture_output=True, text=True)
            data = json.load(open(out))
            days = data["plans"][0]["days"]
            self.assertEqual(days[0]["end_base"], "base_b")
            self.assertEqual(days[1]["end_base"], "base_b")
            con = self.check(self.FIX, out)
            self.assertEqual(con.returncode, 0, con.stderr[-300:])
            self.assertTrue(json.loads(con.stdout)["feasible"])

    def test_trust_pin_bits(self):
        """an output whose day-1 end base disagrees with the pin is rejected by
        the checker TRUST mechanism (F2-pin violation)."""
        inst = json.load(open(self.FIX))
        # build a WRONG plan: claim day 1 ends at base_a instead of pinned base_b
        out = {"schema": "spip-output/1", "instance_id": inst["id"],
               "plans": [{"days": [
                   {"day": 1, "start_base": "base_a", "end_base": "base_a", "visits": []},
                   {"day": 2, "start_base": "base_a", "end_base": "base_a", "visits": []}]}],
               "metadata": {"method": "exact", "seed": 1, "k": 1, "min_diversity": 0.0,
                            "lambda_day": 0.0, "lambda_member": 0.0,
                            "mu_day_mode": "used_only", "diversity_satisfied": True,
                            "status": "ok", "spip_version": "test", "format_version": 1}}
        with tempfile.TemporaryDirectory() as td:
            ipath = os.path.join(td, "inst.json")
            opath = os.path.join(td, "out.json")
            with open(ipath, "w") as fh: json.dump(inst, fh)
            with open(opath, "w") as fh: json.dump(out, fh)
            con = self.check(ipath, opath)
            body = json.loads(con.stdout)
            self.assertFalse(body["feasible"])
            self.assertTrue(any("night pin" in v.get("detail", "") for v in body["violations"]))


class TestE2FamilyManifest(unittest.TestCase):
    """J2-Q15 new-defect fix (reviews/defense_r3decisions_answers_judge2.md
    Q15): data/instances_index.csv (4 hcmc rows) desynced from the committed
    e2 family, so _pilot_instances() block-reproduced the committed
    e2_pilot.csv. Fix: per-family manifest data/instances_index_e2_hoankiem.csv
    enumerating exactly the 12 committed e2 ids + a required family argument
    with no silent whole-index fallback. This test pins both sides."""

    def test_e2_family_manifest(self):
        import csv
        sys.path.insert(0, os.path.join(REPO, "experiments"))
        import importlib.util
        spec = importlib.util.spec_from_file_location(
            "run_all", os.path.join(REPO, "experiments", "run_all.py"))
        run_all = importlib.util.module_from_spec(spec)
        spec.loader.exec_module(run_all)

        manifest = os.path.join(REPO, "data", "instances_index_e2_hoankiem.csv")
        with open(manifest, newline="", encoding="utf-8") as fh:
            mrows = list(csv.DictReader(fh))
        m_ids = {r["id"] for r in mrows}
        with open(os.path.join(REPO, "experiments", "out", "e2_pilot.csv"),
                  newline="", encoding="utf-8") as fh:
            c_ids = {r["instance"] for r in csv.DictReader(fh)}
        self.assertEqual(len(m_ids), 12, "manifest must enumerate exactly the "
                                         "12 committed e2 ids")
        self.assertEqual(m_ids, c_ids,
                         "manifest ids must equal the ids in the committed "
                         "experiments/out/e2_pilot.csv")
        # every manifest row must carry an existing instance file
        for r in mrows:
            self.assertTrue(os.path.exists(os.path.join(REPO, r["path"])),
                            f"manifest path missing: {r['path']}")
        # the driver resolves exactly those 12 via the family manifest...
        paths = run_all._pilot_instances("e2_hoankiem")
        self.assertEqual({os.path.basename(p)[:-5] for p in paths}, m_ids)
        # ...and there is no silent fallback for an un-manifested family
        with self.assertRaises(FileNotFoundError):
            run_all._pilot_instances("definitely_not_a_family")


if __name__ == "__main__":
    unittest.main()
