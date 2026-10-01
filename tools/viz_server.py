#!/usr/bin/env python3
"""Tiny stdlib web UI for the SPIP solver.

    python3 tools/viz_server.py [--port 8777]

Serves tools/viz/index.html and JSON endpoints that list instances,
return raw instance JSON, and run `python3 -m spip.solve` per request.
"""
import argparse
import hashlib
import json
import subprocess
import sys
import tempfile
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from pathlib import Path
from urllib.parse import urlparse, parse_qs

ROOT = Path(__file__).resolve().parent.parent
sys.path.insert(0, str(ROOT))  # server runs from tools/; spip needs the repo root
STATIC = Path(__file__).resolve().parent / "viz"
INSTANCE_DIRS = [ROOT / "data" / "instances", ROOT / "experiments" / "small_instances",
                 ROOT / "experiments" / "multibase_instances"]
METHODS = {"greedy", "local", "alns", "exact", "alns-rust", "greedy-rust"}
RUST_BIN = ROOT / "rust" / "spip-rs" / "target" / "release" / "spip-rs"

# member generation recipe, copied 1:1 from tools/build_instances.py so added
# party members are byte-identical to what the pilot builder would produce
ARCH = ["culture-lover", "foodie-stroller", "sightseer", "all-rounder"]
AFF = {"culture-lover": {"culture": 1.0, "art": 0.7, "history": 0.9, "leisure": 0.3, "view": 0.4},
       "foodie-stroller": {"culture": 0.4, "art": 0.4, "history": 0.5, "leisure": 0.9, "view": 0.6},
       "sightseer": {"culture": 0.6, "art": 0.7, "history": 0.7, "leisure": 0.5, "view": 1.0},
       "all-rounder": {"culture": 0.7, "art": 0.6, "history": 0.6, "leisure": 0.6, "view": 0.6}}
# Same conceptual constant as tools/build_instances.py FATIGUE_LIMIT (R3 item-2
# energy recast, frozen prereg experiments/PREREGISTRATION_r3_energy.md S2).
FAT = {"culture-lover": 1571.6, "foodie-stroller": 1276.5, "sightseer": 710.4, "all-rounder": 1031.8}


def _u01(*parts):
    h = hashlib.sha256("|".join(str(p) for p in parts).encode()).hexdigest()
    return int(h[:10], 16) / float(0xFFFFFFFFFF)


# day-extension recipe, copied 1:1 from tools/build_instances.py windows_for()
B_DAY1, B_DAYBUD, MAX_DAYS = 480, 780, 10


def windows_for_day(cat, day, seed, osm_id):
    off = (day - 1) * 1440
    lo_day, hi_day = B_DAY1 + off, B_DAY1 + B_DAYBUD + off
    def j(lo, hi):
        e = max(lo_day, int(lo + off))
        l = min(hi_day, int(hi + off))
        return [e, max(e + 30, l)]
    jit = int(30 * (_u01(seed, osm_id, "win", day) - 0.5))
    if cat == "history":
        return [j(480 + jit, 1080 - jit)]
    if cat == "view":
        return [j(480 + jit, 1200 - jit)]
    if cat in ("culture", "art"):
        return [j(510 + jit, 690), j(810, 1020 - jit)]
    if cat == "leisure":
        return [j(600 + jit, 1255 - jit)]
    return [j(480, 1080)]


def extend_days(inst, want):
    """Mint extra days for pilot instances via the builder's own window recipe."""
    cfg = inst["config"]
    cur = int(cfg["days"])
    seed = inst.get("provenance", {}).get("master_seed")
    if want <= cur or seed is None:
        return
    want = min(want, MAX_DAYS)
    for d in range(cur + 1, want + 1):
        cfg["day_start_abs"].append(B_DAY1 + 1440 * (d - 1))
        cfg["day_budget"].append(B_DAYBUD)
        for p in inst["places"]:
            if p["kind"] != "base":
                oid = (p.get("meta") or {}).get("osm_id", p["id"])
                p.setdefault("windows", {})[str(d)] = \
                    windows_for_day(p.get("category", "leisure"), d, seed, oid)
    cfg["days"] = len(cfg["day_start_abs"])
    prov = inst.setdefault("provenance", {})
    prov["viz_augmentation"] = "; ".join(filter(None, [prov.get("viz_augmentation"),
        f"days {cur}->{cfg['days']} extended by viz (build_instances windows recipe)"]))


def resize_party(inst, n):
    cur = len(inst["party"]["members"])
    n = max(1, min(8, n))
    if n == cur:
        return
    prov = inst.get("provenance", {})
    seed = prov.get("master_seed", prov.get("seed", inst.get("id", "viz")))
    members = inst["party"]["members"][:n]
    members += [{"id": f"h{j + 1}", "weight": 0.0} for j in range(cur, n)]
    for m in members:
        m["weight"] = round(1.0 / n, 6)
    ids = {m["id"] for m in members}
    flim = inst["party"].get("fatigue_limit") or {}
    inst["party"]["fatigue_limit"] = {m["id"]: flim.get(m["id"], FAT[ARCH[i % 4]])
                                      for i, m in enumerate(members)}
    norm = inst["party"].get("normalizers") or {}
    for j in range(cur, n):  # values + normalizer for new members
        h, arch = f"h{j + 1}", ARCH[j % 4]
        total = 0.0
        for p in inst["places"]:
            vals = p.setdefault("values", {})
            if p["kind"] == "base":
                vals[h] = 0.0
                continue
            oid = (p.get("meta") or {}).get("osm_id", p["id"])
            v = round(10.0 * AFF[arch].get(p.get("category", "leisure"), 0.5)
                      * (0.75 + 0.5 * _u01(oid, h, "value", seed)), 2)
            vals[h] = v
            total += v
        norm[h] = round(total, 2)
    inst["party"]["normalizers"] = {h: norm[h] for h in ids if h in norm}
    for p in inst["places"]:  # drop removed members everywhere
        for key in ("values", "accessible"):
            if key in p:
                p[key] = {h: v for h, v in p[key].items() if h in ids}
    prov["viz_augmentation"] = (f"party {cur}->{n} by viz_server; added members "
                                "use the build_instances.py archetype recipe")
    inst["party"]["members"] = members


def list_instances():
    out = []
    for d in INSTANCE_DIRS:
        if d.is_dir():
            group = ("pilot" if "instances" == d.name and "data" in str(d)
                     else "multibase" if d.name == "multibase_instances" else "small")
            for f in sorted(d.glob("*.json")):
                out.append({"path": str(f.relative_to(ROOT)), "id": f.stem, "group": group})
    return out


def load_instance(path):
    inst = (ROOT / path).resolve()
    if not inst.is_file() or ROOT not in inst.parents:
        return None
    return json.loads(inst.read_text())


def apply_overrides(inst, q):
    """Mutate a copy of the instance from UI 'condition' controls."""
    inst = json.loads(json.dumps(inst))  # deep copy
    cfg = inst["config"]
    if q.get("money_budget"):
        cfg["money_budget"] = float(q["money_budget"][0])
    days = int(q.get("days", [str(cfg["days"])])[0])
    extend_days(inst, days)  # no-op unless pilot + beyond file days
    if q.get("day_start"):  # "13:00" (all days) or per-day csv "13:00,08:00,,10:00" ('' = file value)
        nd = len(cfg["day_start_abs"])
        parts = q["day_start"][0].split(",")
        if len(parts) == 1 and parts[0]:
            parts = parts * nd
        for k in range(nd):
            tok = parts[k].strip() if k < len(parts) else ""
            if not tok:
                continue
            hh, mm = tok.split(":")
            cfg["day_start_abs"][k] = max(0, min(1380, int(hh) * 60 + int(mm))) + 1440 * k
    days = max(1, min(days, len(cfg["day_start_abs"])))
    cfg["days"] = days
    cfg["day_start_abs"] = cfg["day_start_abs"][:days]
    cfg["day_budget"] = cfg["day_budget"][:days]
    if q.get("day_budget"):
        cfg["day_budget"] = [int(q["day_budget"][0])] * days
    # keep windows consistent with the (possibly cut) days and day horizons
    for p in inst["places"]:
        wins = {}
        for dstr, wl in p.get("windows", {}).items():
            d = int(dstr)
            if d > days:
                continue
            lo, hi = cfg["day_start_abs"][d - 1], cfg["day_start_abs"][d - 1] + cfg["day_budget"][d - 1]
            clipped = [[max(e, lo), min(l, hi)] for e, l in wl if max(e, lo) < min(l, hi)]
            if clipped:
                wins[dstr] = clipped
        p["windows"] = wins
    if q.get("pois"):
        keep = set(q["pois"][0].split(","))
        keep |= {p["id"] for p in inst["places"] if p.get("mandatory")}  # F8: mandatory can't be dropped
        inst["places"] = [p for p in inst["places"] if p["kind"] == "base" or p["id"] in keep]
    if q.get("must"):  # F8: mandatory places
        must = set(q["must"][0].split(","))
        for p in inst["places"]:
            if p["id"] in must:
                p["mandatory"] = True
    if q.get("nightpins"):  # F2-pin: per-day lodging pins (grand-tour UI)
        base_ids = {p["id"] for p in inst["places"] if p["kind"] == "base"}
        pins = {}
        for tok in q["nightpins"][0].split(","):
            ds, _, b = tok.partition(":")
            d = int(ds)
            if b and b in base_ids:
                pins[str(d)] = b
        if pins:
            inst["config"]["night_pins"] = pins
    if q.get("party"):
        resize_party(inst, int(q["party"][0]))
    member_ids = {m["id"] for m in inst["party"]["members"]}
    for k, v in q.items():  # F7 per member: fatigue_h1=4&fatigue_h2=6
        if k.startswith("fatigue_") and v and v[0] and k[8:] in member_ids:
            inst["party"].setdefault("fatigue_limit", {})[k[8:]] = float(v[0])
    if q.get("acc") == ["ignore"]:  # F6: absent flag = accessible to all (schema.py)
        for p in inst["places"]:
            p.pop("accessible", None)
    aug = []
    if q.get("mode") in (["car"], ["mixed"]):  # viz-added mode: GrabCar 4-seat Hanoi.
        # Item-4 booking fares, frozen from the official page (grab.com/vn/car/,
        # retrieved 2026-09-26; data/external/grab_vn_car_fares_2026-09-26.txt):
        # 25k VND min covering 2 km + 8.5k VND/km + 400 VND/min — billed per maximal
        # same-mode run on bucket-free base minutes (schema bookings semantics).
        inst["travel"]["modes"]["grabcar_hn"] = {
            "speed_kmh": 20.0,       # Hanoi traffic, straight-line — no road network
            "cost_per_km": 8.5,      # kVND/km beyond the 2 km base (freeze, 2026-09-26)
            "base_fare": 25.0,       # kVND per booking run, first 2 km included
            "base_km": 2.0,
            "cost_per_min": 0.4,     # kVND/min-of-base-traversal (freeze)
            "cost_kind": "flat",     # one Grab booking covers the whole party
            "fatigue_per_min": 1.0,  # psi^riding = 1.0 kcal/min (2.0 MET, prereg)
        }
        if q.get("mode") == ["mixed"]:
            # per-leg mode choice (item 4): walk in-cluster, Grab between clusters;
            # heuristic lane only (exact rejects mixed instances by design)
            inst["travel"]["leg_modes"] = ["walk", "grabcar_hn"]
            aug.append("per-leg mode choice (walk + GrabCar HN, heuristic-lane only): "
                       "official GrabCar fares billed per booking run on base durations "
                       "(25k/2km + 8.5k/km + 0.4k/min; freeze 2026-09-26); haversine "
                       "distance, instance rush-hour factors reused")
        else:
            cfg["travel_mode"] = "grabcar_hn"
            aug.append("car mode = GrabCar 4-seat HN at official fares (25k min/2km + "
                       "8.5k/km + 0.4k/min, billed on base durations; grab.com/vn/car/ "
                       "retrieved 2026-09-26, freeze in data/external/), haversine "
                       "distance, instance rush-hour factors reused")
    if q.get("speed"):
        mode = cfg["travel_mode"]
        m = (inst.get("travel") or {}).get("matrix") or {}
        has_matrix_for_mode = (mode in m) if m and isinstance(
            next(iter(m.values())), dict) else bool(m)
        if has_matrix_for_mode:
            aug.append(
                f"speed override ignored: mode '{mode}' is governed by the real "
                f"OSRM time matrix (you cannot out-drive real roads)")
        else:
            inst["travel"]["modes"][mode]["speed_kmh"] = float(q["speed"][0])
    if q.get("base"):  # swap the home base: either an existing base place in
        oid = q["base"][0]   # this file (multibase), or a hotel from the snapshot
        existing = next((p for p in inst["places"]
                         if p["kind"] == "base" and p["id"] == oid), None)
        if existing is not None:
            inst["start_base"] = oid
            aug.append(f"start base moved to {existing.get('name', oid)} (in-file base)")
        else:
            snap_rel = (inst.get("provenance") or {}).get("source_snapshot")
            snap = (ROOT / snap_rel).resolve() if snap_rel else None
            if not (snap and snap.is_file() and ROOT in snap.parents):
                raise ValueError("no source snapshot — base swap needs a pilot instance")
            hotels = json.loads(snap.read_text()).get("hotels", [])
            hotel = next((h for h in hotels if str(h["osm_id"]) == oid), None)
            if hotel is None:
                raise ValueError(f"hotel {oid} not in snapshot")
            old_base = inst["start_base"]
            old_lodging = inst.get("lodging_cost", {}).get(old_base)
            newp = {
                "id": f"base_{hotel['osm_id']}", "name": hotel["name"] + " (base)",
                "kind": "base", "lat": hotel["lat"], "lon": hotel["lon"],
                "duration": 0, "fee": 0.0, "fee_kind": "shared", "windows": {},
                "values": {m["id"]: 0.0 for m in inst["party"]["members"]},
                "category": "base",
                "meta": {"osm_type": hotel["osm_type"], "osm_id": hotel["osm_id"]},
            }
            inst["places"] = [newp] + [p for p in inst["places"] if p["id"] != old_base]
            inst["start_base"] = newp["id"]
            if inst.get("end_base_fixed") == old_base or inst.get("end_base_fixed"):
                inst["end_base_fixed"] = newp["id"] if inst.get("end_base_fixed") else None
            inst["lodging_cost"] = {newp["id"]: old_lodging if old_lodging is not None else 300.0}
            aug.append(f"home base swapped to {hotel['name']} (real OSM {hotel['osm_type']}/"
                       f"{hotel['osm_id']}; lodging price reused from previous base)")
    if q.get("values"):  # preference values: "flat:5" (unknown) or "custom:7,4,..." (per-member)
        spec = q["values"][0]
        kind, _, arg = spec.partition(":")
        ids = [m["id"] for m in inst["party"]["members"]]
        if kind == "flat":
            x = float(arg or 5.0)
            vals_by_member = {h: x for h in ids}
        elif kind == "custom":
            parts = [float(t) for t in arg.split(",")]
            vals_by_member = {h: parts[k] for k, h in enumerate(ids) if k < len(parts)}
        else:
            raise ValueError("values must be flat:<x> or custom:<a,b,...>")
        vals_by_member = {h: max(0.0, vals_by_member.get(h, 0.0)) for h in ids}
        for p in inst["places"]:
            if p["kind"] != "base":
                p["values"] = dict(vals_by_member)
        totals = {h: 0.0 for h in ids}
        for p in inst["places"]:
            for h, v in p.get("values", {}).items():
                totals[h] = totals.get(h, 0.0) + v
        inst["party"]["normalizers"] = {h: round(max(totals[h], 1e-9), 2) for h in ids}
        aug.append(f"preference values overridden by viz ({kind}: "
                   f"{vals_by_member}) — normalizers recomputed")
    if aug:
        prov = inst.setdefault("provenance", {})
        prov["viz_augmentation"] = "; ".join(filter(None, [prov.get("viz_augmentation"), *aug]))
    inst["id"] += " (custom)"
    return inst


def build_solve_job(q):
    """Returns (cmd, inst_path, out_path, data) or raises ValueError with a user message."""
    data = load_instance(q.get("instance", [""])[0])
    if data is None:
        raise ValueError("unknown instance")
    method = q.get("method", ["alns"])[0]
    if method not in METHODS:
        raise ValueError("bad method")
    try:
        data = apply_overrides(data, q)
    except (ValueError, KeyError) as e:
        raise ValueError(f"bad override: {e}")
    with tempfile.NamedTemporaryFile("w", suffix=".json", delete=False) as tf:
        json.dump(data, tf)
        inst_path = tf.name
    n_pois = sum(1 for p in data["places"] if p["kind"] != "base")
    if method == "exact" and n_pois > 12:
        raise ValueError(
            f"exact is exponential — for toy instances (≤10 POIs), this one has {n_pois}. "
            "Use greedy/alns.")
    if method == "exact" and len((data.get("travel") or {}).get("leg_modes") or []) > 1:
        raise ValueError(
            "exact certifies mode-fixed instances only (paper §exactness scope): this "
            "view has per-leg mode choice. Use alns/local — mixed-mode results are "
            "heuristic-lane by design.")
    if method.endswith("-rust"):
        if not RUST_BIN.is_file():
            raise ValueError("Rust companion not built: cd rust/spip-rs && cargo build --release")
        cmd = [str(RUST_BIN), "--instance", inst_path, "--method", method[:-5],
               "--seed", q.get("seed", ["1"])[0]]
    else:
        cmd = [sys.executable, "-m", "spip.solve", "--instance", inst_path,
               "--method", method, "--seed", q.get("seed", ["1"])[0]]
    D = max(1, int(data["config"]["days"]))
    if "alns" in method:
        cmd += ["--progress"]  # both implementations emit PROGRESS i/total on stderr
    if q.get("iters"):
        cmd += ["--iters", q["iters"][0]]
    elif "alns" in method:
        # default iterations mirror the UI tooltip: min(2000, max(1500, 40·n·D));
        # n>200 also gets a 90 s wall cap, so whichever binds first wins.
        auto_iters = min(2000, max(1500, 40 * n_pois * D))
        cmd += ["--iters", str(auto_iters)]
        if n_pois > 200:
            cmd += ["--time-limit", "90"]  # big instance without explicit iters: cap wall time
    elif n_pois > 200:
        cmd += ["--time-limit", "90"]  # big instance without explicit iters: cap wall time
    if q.get("lambda_member"):
        cmd += ["--lambda-member", q["lambda_member"][0]]
    k = int(q.get("k", ["1"])[0] or "1")
    if k > 1 and not method.endswith("-rust"):
        cmd += ["--k", str(k)]
        if q.get("dmin"):
            cmd += ["--dmin", q["dmin"][0]]
    if q.get("lambda_day"):
        cmd += ["--lambda-day", q["lambda_day"][0]]
    if q.get("mu_day_mode") in (["used_only"], ["rest_penalized"]):
        cmd += ["--mu-day-mode", q["mu_day_mode"][0]]
    with tempfile.NamedTemporaryFile(suffix=".json", delete=False) as tf:
        out_path = tf.name
    return cmd, inst_path, out_path, data


def run_solve(q):
    try:
        cmd, _inst_path, out_path, data = build_solve_job(q)
    except ValueError as e:
        return {"error": str(e)}, 400
    method = q.get("method", ["alns"])[0]
    k = int(q.get("k", ["1"])[0] or "1")
    dmin = float(q.get("dmin", ["0.4"])[0] or "0.4")
    if method.endswith("-rust") and k > 1:
        result = rust_k_sweep(cmd, k, dmin)
        return _finish_result(result, data), 200
    proc = subprocess.run(cmd + ["--out", out_path], cwd=ROOT,
                          capture_output=True, text=True, timeout=600)
    if proc.returncode != 0:
        return {"error": proc.stderr.strip()[-500:] or proc.stdout.strip()[-500:]}, 500
    return _finish_result(out_path, data), 200


def rust_k_sweep(cmd, k, dmin, emit=None):
    """Sequential-K for the Rust companion: re-seed deterministically, keep plans
    whose (place,day) assignment sets are >= dmin Jaccard apart from accepted ones.
    Honest note: python's --k steers search via diversity penalty; this only filters."""
    from spip.diversity import jaccard_distance
    accepted, banned_pairs = [], []
    si = cmd.index("--seed")
    seed0 = int(cmd[si + 1])
    attempts = 0
    while len(accepted) < k and attempts < max(8, 8 * k):
        attempts += 1
        c2 = cmd[:]
        c2[si + 1] = str(seed0 + 7919 * attempts)
        if emit:
            emit("stage", {"msg": f"variant {len(accepted) + 1}/{k} — attempt {attempts}"})
        with tempfile.NamedTemporaryFile(suffix=".json", delete=False) as tf:
            out = tf.name
        # stream the attempt's stderr so ALNS iterations reach the UI bar
        proc = subprocess.Popen(c2 + ["--out", out], cwd=ROOT,
                                stdout=subprocess.DEVNULL, stderr=subprocess.PIPE,
                                text=True)
        try:
            for line in proc.stderr or []:
                if emit and line.startswith("PROGRESS "):
                    try:
                        a, b = line.split()[1].split("/")
                        emit("progress", {"i": int(a), "total": int(b),
                                          "pct": round(100 * int(a) / int(b), 1),
                                          "variant": len(accepted) + 1, "k": k,
                                          "attempt": attempts})
                    except (ValueError, IndexError):
                        pass
            rc_return = proc.wait(timeout=600)
        except subprocess.TimeoutExpired:
            proc.kill()
            proc.wait()
            continue
        if rc_return != 0:
            continue
        r = json.loads(Path(out).read_text())
        if not r.get("plans"):
            continue
        plan = r["plans"][0]
        if not any(d["visits"] for d in plan["days"]):
            # ok-but-empty plan: reseeds can't fix a budget/feasibility wall
            if emit:
                emit("stage", {"msg": "n/a plan attempts: empty plan — stopping sweep"})
            break
        pairs = {(v["place"], d["day"]) for d in plan["days"] for v in d["visits"]}
        if all(jaccard_distance(pairs, b) >= dmin - 1e-9 for b in banned_pairs):
            accepted.append(plan)
            banned_pairs.append(pairs)
    note = ("sequential-K via deterministic seed sweep + dmin filter "
            "(rust companion: no in-search diversity steering)")
    if "greedy" in cmd:
        note += ("; greedy construction is deterministic per seed — variants are "
                 "identical by construction, so dmin rejects them. Use alns*(randomized).")
    return {
        "schema": "spip-output/1",
        "instance_id": accepted[0]["instance_id"] if accepted else "",
        "plans": accepted,
        "metadata": {"method": cmd[cmd.index("--method") + 1] + "-rust", "k": k,
                     "min_diversity": dmin,
                     "diversity_satisfied": len(accepted) == k,
                     "note": note,
                     "attempts": attempts},
    }


def _finish_result(out_path, data):
    """Shared post-processing for sync + SSE solve paths (path OR result dict)."""
    result = out_path if isinstance(out_path, dict) else json.loads(Path(out_path).read_text())
    result["instance"] = data
    try:
        from spip.schema import instance_from_dict
        from spip.evaluate import Evaluator
        ev = Evaluator(instance_from_dict(data))
        pi = {p["id"]: i for i, p in enumerate(data["places"])}
        for plan in result.get("plans", []):
            evd = ev.evaluate([tuple(pi[v["place"]] for v in d["visits"]) for d in plan["days"]],
                              [pi[d["end_base"]] for d in plan["days"]])
            plan["money_breakdown"] = {
                "fees": round(sum(d.fees for d in evd.days), 2),
                "travel": round(sum(d.travel_cost for d in evd.days), 2),
                "lodging": round(sum(d.lodging for d in evd.days), 2),
            }
            mode = instance_from_dict(data).mode
            flim = data["party"].get("fatigue_limit") or {}
            plan["day_stats"] = []
            for de, dj in zip(evd.days, plan["days"]):
                # Energy recast: the binding metric is the running PEAK of the
                # kcal ledger (leg-then-stop order, signed meal credits), not
                # the day total — read it straight from the evaluator.
                used = {h: round(de.fatigue_peak.get(h, 0.0), 2)
                        for h in [m["id"] for m in data["party"]["members"]]}
                plan["day_stats"].append({
                    "return_base": round(float(de.arrive_end), 1),
                    "fatigue": used,
                    "fatigue_limit": {h: flim[h] for h in used if h in flim},
                })
    except Exception:
        pass
    return result


class Handler(BaseHTTPRequestHandler):
    def stream_solve(self, q):
        """GET /api/solve_stream: SSE — stage/progress/result/error events."""
        import select
        import time
        self.send_response(200)
        self.send_header("Content-Type", "text/event-stream")
        self.send_header("Cache-Control", "no-store")
        self.send_header("Connection", "close")
        self.end_headers()

        def emit(event, obj):
            self.wfile.write(f"event: {event}\ndata: {json.dumps(obj)}\n\n".encode())
            self.wfile.flush()

        try:
            cmd, _p, out_path, data = build_solve_job(q)
        except ValueError as e:
            emit("error", {"error": str(e)})
            return
        method = q.get("method", ["alns"])[0]
        k = int(q.get("k", ["1"])[0] or "1")
        if method.endswith("-rust") and k > 1:
            emit("stage", {"msg": f"started {method} · sequential-K={k} (seed sweep)", "pct": 0})
            dmin = float(q.get("dmin", ["0.4"])[0] or "0.4")
            try:
                result = rust_k_sweep(cmd, k, dmin, emit=emit)
                emit("result", _finish_result(result, data))
            except Exception as e:  # noqa: BLE001
                emit("error", {"error": str(e)})
            return
        emit("stage", {"msg": f"started {method}", "pct": 0})
        proc = subprocess.Popen(cmd + ["--out", out_path], cwd=ROOT,
                                stdout=subprocess.DEVNULL, stderr=subprocess.PIPE,
                                text=True, bufsize=1)
        t0 = time.monotonic()
        tail = []
        last_prog: dict = {}  # last known i/total/pct — merged into every tick so
        while proc.poll() is None:  # the UI status line never alternates formats
            r, _, _ = select.select([proc.stderr], [], [], 1.0)
            if r:
                line = proc.stderr.readline()
                if line:
                    tail.append(line.rstrip())
                    if line.startswith("PROGRESS "):
                        try:
                            a, b = line.split()[1].split("/")
                            last_prog = {"i": int(a), "total": int(b),
                                         "pct": round(100 * int(a) / int(b), 1)}
                        except (ValueError, IndexError):
                            pass
                    continue
            emit("progress", {**last_prog,
                              "elapsed": round(time.monotonic() - t0)})
        for line in proc.stderr:  # drain
            tail.append(line.rstrip())
        if proc.returncode != 0:
            emit("error", {"error": (tail or ["solver failed"])[-1][-500:]})
            return
        emit("result", _finish_result(out_path, data))


    def _send(self, body, ctype="application/json", code=200):
        data = body if isinstance(body, bytes) else json.dumps(body).encode()
        self.send_response(code)
        self.send_header("Content-Type", ctype)
        self.send_header("Cache-Control", "no-store")  # toy server, always fresh
        self.send_header("Content-Length", str(len(data)))
        self.end_headers()
        self.wfile.write(data)

    def do_GET(self):
        url = urlparse(self.path)
        q = parse_qs(url.query)
        try:
            if url.path == "/api/solve_stream":
                return self.stream_solve(q)
            if url.path == "/api/instances":
                return self._send({"instances": list_instances()})
            if url.path == "/api/instance":
                data = load_instance(q.get("path", [""])[0])
                if not data:
                    return self._send({"error": "unknown instance"}, code=400)
                # attach the snapshot's real hotel records (OSM) for the base picker
                snap_rel = (data.get("provenance") or {}).get("source_snapshot")
                if snap_rel:
                    snap = (ROOT / snap_rel).resolve()
                    if snap.is_file() and ROOT in snap.parents:
                        sh = json.loads(snap.read_text())
                        data["_hotels"] = [{"osm_id": h["osm_id"], "name": h["name"],
                                            "osm_type": h["osm_type"]}
                                           for h in sh.get("hotels", [])]
                # the road-time matrix can be ~13 MB; summarize for the picker
                m = (data.get("travel") or {}).get("matrix")
                if m:
                    if any(isinstance(v, dict) for v in m.values()):
                        data["_matrix_summary"] = {k: len(v) for k, v in m.items()}
                    else:
                        data["_matrix_summary"] = {"(active mode)": len(m)}
                    data["travel"]["matrix"] = None
                return self._send(data)
            if url.path == "/api/solve":
                body, code = run_solve(q)
                return self._send(body, code=code)
            # static
            name = url.path.lstrip("/") or "index.html"
            f = (STATIC / name).resolve()
            if f.is_file() and STATIC in f.parents or f == STATIC / "index.html":
                ctype = {".html": "text/html", ".js": "text/javascript",
                         ".css": "text/css", ".png": "image/png",
                         ".svg": "image/svg+xml"}.get(f.suffix, "text/plain")
                return self._send(f.read_bytes(), ctype)
            self._send({"error": "not found"}, code=404)
        except subprocess.TimeoutExpired:
            self._send({"error": "solver timed out (300s)"}, code=504)
        except Exception as e:  # noqa: BLE001 - never crash the toy server
            self._send({"error": str(e)}, code=500)

    def log_message(self, fmt, *args):
        pass


if __name__ == "__main__":
    ap = argparse.ArgumentParser()
    ap.add_argument("--port", type=int, default=8777)
    args = ap.parse_args()
    print(f"SPIP viz → http://localhost:{args.port}")
    try:
        ThreadingHTTPServer(("127.0.0.1", args.port), Handler).serve_forever()
    except OSError as e:
        if getattr(e, "errno", None) == 48:
            print(f"port {args.port} is busy — a viz server is probably already running:\n"
                  f"  → just use http://localhost:{args.port}\n"
                  f"  → or restart with: tools/viz.sh")
            raise SystemExit(0)
        raise
