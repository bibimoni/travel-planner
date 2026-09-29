"""Instance loading and validation for the SPEC_CORE `spip-instance/1` schema.

Semantics follow SPEC_CORE.md (the single source of truth): integer absolute
minutes, haversine distances, bucket-based departure-dependent travel times
t[i,j,m](tau), per-day opening windows in absolute minutes, per-member
utilities normalized by R_h, party-effective costs, and a lexicographic
objective (L1 then L2). Only the constraints listed in SPEC_CORE §4 are part
of the implemented core; visa chains, robustness buffers, split/rejoin, and
multi-modal routing are out of scope here.
"""

from __future__ import annotations

import json
import math
from dataclasses import dataclass, field
from pathlib import Path

EARTH_RADIUS_KM = 6371.0088
MINUTES_PER_DAY = 1440
# Unified per-day ledger (F7 fatigue, F5 money) comparison tolerance, shared
# with the independent checker by literal re-declaration (decision_r3_item2
# amendment B3 / J1-Q3): 1e-9 sits >= 1 decade above the float noise floor of
# a day ledger (~2e-11) and 3 decades tighter than the old 1e-6 gate.
LEDGER_TOL = 1e-9


class InstanceError(ValueError):
    """Raised when an instance violates the schema or its static invariants."""


def haversine_km(lat1: float, lon1: float, lat2: float, lon2: float) -> float:
    """Great-circle distance in kilometers (WGS84 mean radius)."""
    phi1, phi2 = math.radians(lat1), math.radians(lat2)
    dphi = math.radians(lat2 - lat1)
    dlmb = math.radians(lon2 - lon1)
    a = math.sin(dphi / 2.0) ** 2 + math.cos(phi1) * math.cos(phi2) * math.sin(dlmb / 2.0) ** 2
    return 2.0 * EARTH_RADIUS_KM * math.asin(math.sqrt(a))


@dataclass(frozen=True)
class Mode:
    mid: str
    speed_kmh: float
    cost_per_km: float
    cost_kind: str  # "flat" (one charge per party) or "per_seat" (x N)
    fatigue_per_min: object  # float, or per-member dict {member id: float} (kcal/min)
    # Booking-fare fields (decision_r3_item4, amendments A1/A2): a mode with
    # base_fare > 0 or cost_per_min > 0 is a "car" mode billed per BOOKING --
    # one base fare per maximal same-mode run of legs within a day (first
    # base_km km of the run included), plus cost_per_km on excess km and
    # cost_per_min on the bucket-FREE base duration. All-0.0 defaults keep
    # every committed instance on the old per-leg billing, byte-identical.
    base_fare: float = 0.0
    base_km: float = 0.0
    cost_per_min: float = 0.0

    def fatigue_rate(self, member: str) -> float:
        """Per-member per-minute leg fatigue (kcal/min; psi_h). A float value
        is uniform across the party (backwards-compatible flat form)."""
        f = self.fatigue_per_min
        if isinstance(f, dict):
            return float(f.get(member, 0.0))
        return float(f)


@dataclass(frozen=True)
class Place:
    pid: str
    idx: int
    name: str
    kind: str  # "poi" | "base"
    lat: float
    lon: float
    duration: int  # q_i minutes (0 for bases)
    fee: float
    fee_kind: str  # "per_person" (x N) | "shared" (x 1) | "per_minute" (fee x q_i, once per party)
    windows: dict  # day (int, 1-based) -> list of (open, close) absolute minutes
    capacity: float  # math.inf when unbounded
    accessible: dict  # member id -> bool (absent = True)
    mandatory: bool
    fatigue: dict  # member id -> float
    values: dict  # member id -> float
    category: str
    incompatible_with: frozenset
    meta: dict = field(default_factory=dict)
    # Energy-restoration stops (F7 energy recast, decision_r3_item2 rev2):
    # a `recovers: true` place may carry a SIGNED stop fatigue phi in
    # [-recovery_cap, 0] (a meal restores energy); recovery_cap is then
    # required. Unflagged places keep the phi >= 0 pin.
    recovers: bool = False
    recovery_cap: float | None = None


@dataclass(frozen=True)
class Config:
    days: int
    day_start_abs: tuple  # A_d per day (absolute minutes)
    day_budget: tuple  # B_d per day
    money_budget: float  # G
    k_alternatives: int
    min_diversity: float  # D_min
    lambda_day: float
    lambda_member: float
    cost_weight_money: float
    cost_weight_time: float
    travel_mode: str
    # day-fairness (mu) semantics: 'used_only' (R1 default: rest days are
    # invisible to mu) or 'rest_penalized' (a visitless day still counts
    # toward mu with U=0 whenever an unvisited POI has an open window that
    # day -- prevents the 'pack everything into day 1' optimum while keeping
    # genuinely exhausted days excused from fairness). Opt-in; committed
    # instances keep default behavior.
    mu_day_mode: str = "used_only"
    # Per-day night pins (travel-day pinning): {day (1-based): base pid}. For each
    # entry the instance REQUIRES that day d ends at that base; otherwise free.
    # The exact solver filters its end-base combos by it; the heuristics learn it
    # as a day-shift constraint and verify it at the TRUST boundary. A day-d pin
    # is equivalent to night-d lodging choice; it must be consistent with
    # `end_base_fixed` (pinning day=D to a base other than end is an error).
    night_pins: tuple = ()  # tuple of (day:int, base:str) pairs, sorted


@dataclass
class Instance:
    iid: str
    config: Config
    members: tuple  # member ids
    weights: dict  # member id -> omega_h
    normalizers: dict  # member id -> R_h
    fatigue_limit: dict  # member id -> float or None
    mode: Mode
    buckets: tuple  # ((start, end, factor), ...) on minutes-of-day
    matrix: dict  # "i|j" -> minutes override (base time), or {}
    places: tuple
    place_index: dict  # pid -> Place.idx
    start_base: str
    lodging_cost: dict  # base pid -> party cost per night
    end_base_fixed: str | None
    provenance: dict
    matrix_km: dict = field(default_factory=dict)  # "i|j" -> real road km (same keyspace)
    # Derived from Config.night_pins: {0-based day idx -> base place idx}; used by
    # heuristics' day-shift operator and by the exact solver's combo filter.
    night_pin_idx: dict = field(default_factory=dict)
    member_mass: dict = field(default_factory=dict)  # member id -> mass_kg (optional, F7 energy recast)
    # Per-leg multi-modal arc choice (decision_r3_item4, rev §1c): every parsed
    # mode keyed by id (`mode` stays the default config.travel_mode entry), and
    # the instance-level leg-mode choice set; default (travel_mode,) keeps
    # every committed instance a single-mode (= spip-plan/1) instance.
    modes: dict = field(default_factory=dict)
    leg_modes: tuple = ()

    # ------------------------------------------------------------------ #
    # Derived accessors
    # ------------------------------------------------------------------ #
    @property
    def n_members(self) -> int:
        return len(self.members)

    def place(self, pid: str) -> Place:
        return self.places[self.place_index[pid]]

    @property
    def pois(self) -> list:
        return [p for p in self.places if p.kind == "poi"]

    @property
    def bases(self) -> list:
        return [p for p in self.places if p.kind == "base"]

    def dist_km(self, i: int, j: int) -> float:
        """Effective distance: SPEC_CORE §2. A matrix override stores the base
        travel minutes; the implied distance is override × speed/60, so cost,
        time, and distance stay consistent on matrix-based instances."""
        a, b = self.places[i], self.places[j]
        override = self.matrix.get(f"{a.pid}|{b.pid}")
        if override is not None:
            real_km = self.matrix_km.get(f"{a.pid}|{b.pid}")
            if real_km is not None:
                return float(real_km)  # real road distance — immune to speed overrides
            return float(override) * self.mode.speed_kmh / 60.0
        return haversine_km(a.lat, a.lon, b.lat, b.lon)

    _base_cache: dict = field(default_factory=dict, repr=False)

    def base_time_min(self, i: int, j: int) -> float:
        """Distance-based base travel time in minutes (bucket factor NOT applied)."""
        key = (i, j)
        hit = self._base_cache.get(key)
        if hit is not None:
            return hit
        a, b = self.places[i], self.places[j]
        override = self.matrix.get(f"{a.pid}|{b.pid}")
        if override is not None:
            val = float(override)
        else:
            val = 60.0 * self.dist_km(i, j) / self.mode.speed_kmh
        self._base_cache[key] = val
        return val

    def bucket_factor(self, tau: float) -> float:
        """Speed divisor in force at absolute minute tau (time-of-day bucket)."""
        tod = tau % MINUTES_PER_DAY
        for start, end, factor in self.buckets:
            if start <= tod < end:
                return factor
        raise InstanceError(f"buckets do not cover time-of-day {tod}")

    def base_time_min_m(self, i: int, j: int, mode: "Mode") -> float:
        """Bucket-free base duration of arc (i,j) under `mode` (decision record
        item 4, per-leg modes). Haversine arcs: 60*dist/mode.speed exactly.
        Matrix overrides are stored at the DEFAULT mode's base minutes
        (travel.matrix[arc]); a non-default mode scales them by the speed
        ratio -- pinned convention, keeps committed overrides exact. For the
        default mode itself the ratio is exactly 1.0 (x/x), so this reduces
        to base_time_min bit-for-bit."""
        return self.base_time_min(i, j) * self.mode.speed_kmh / mode.speed_kmh

    def travel_min(self, i: int, j: int, tau: float) -> float:
        """t[i,j,m](tau): exact traversal time (real-valued minutes) under the
        time-of-day speed profile v(t) = speed_kmh / factor(t mod 1440),
        integrated across bucket boundaries (SPEC_CORE §2, revision 2).
        FIFO by construction (positive speeds)."""
        return self._integrate(self.base_time_min(i, j), tau)

    def travel_min_m(self, i: int, j: int, tau: float, mode: "Mode") -> float:
        """travel_min under an arbitrary mode: the bucket profile stays
        instance-global (SPEC_CORE §2); only the base duration scales with the
        mode's speed (base_time_min_m)."""
        return self._integrate(self.base_time_min_m(i, j, mode), tau)

    def _integrate(self, base_minutes: float, tau: float) -> float:
        """Exact traversal minutes for an arc of `base_minutes` bucket-free
        duration under the time-of-day factor profile, integrated across
        bucket boundaries (SPEC_CORE §2, revision 2). FIFO by construction
        (positive speeds). base_minutes = 60*dist/speed of the chosen mode;
        `remaining` is tracked in those base minutes."""
        remaining = base_minutes
        t = float(tau)
        dur = 0.0
        # guard: at most len(buckets)+2 boundary crossings can occur per arc at city scale
        for _ in range(100):
            tod = t % MINUTES_PER_DAY
            for (a, b, f) in self.buckets:
                if a <= tod < b:
                    span = b - tod
                    cover = span / f  # base-minutes of distance coverable in this bucket span
                    if cover >= remaining - 1e-12:
                        return dur + remaining * f
                    remaining -= cover
                    dur += span
                    t += span
                    break
            else:
                raise InstanceError(f"buckets do not cover time-of-day {tod}")
        raise InstanceError("travel_min did not converge (degenerate buckets)")

    def arc_cost(self, i: int, j: int) -> float:
        """Party-effective money cost of one arc traversal (time-independent part)."""
        mult = 1.0 if self.mode.cost_kind == "flat" else float(self.n_members)
        return self.mode.cost_per_km * self.dist_km(i, j) * mult

    def check_fifo(self) -> None:
        """Sampled FIFO sanity scan: under speed integration (SPEC_CORE §2) arrival
        is strictly increasing by construction; this guards against degenerate
        factor specifications (e.g. factor <= 0, zero-width buckets)."""
        for (_a, _b, f) in self.buckets:
            if f <= 0:
                raise InstanceError(f"bucket factor must be > 0, got {f}")
        edges = sorted({e for (_, e, _) in self.buckets})
        taus = []
        for e in edges:
            for tau in (e - 1.0, float(e), e + 1.0):
                if 0.0 <= tau < MINUTES_PER_DAY:
                    taus.append(tau)
        taus = sorted(set(taus))
        for i in range(len(self.places)):
            for j in range(len(self.places)):
                if i == j:
                    continue
                arrivals = [tau + self.travel_min(i, j, tau) for tau in taus]
                for a, b in zip(arrivals, arrivals[1:]):
                    if b < a - 1e-9:
                        raise InstanceError(
                            f"FIFO violation on arc {self.places[i].pid}->{self.places[j].pid}"
                        )


# ---------------------------------------------------------------------- #
# Loading / validation
# ---------------------------------------------------------------------- #

def _require(obj: dict, key: str, ctx: str):
    if key not in obj:
        raise InstanceError(f"missing key '{key}' in {ctx}")
    return obj[key]


def load_instance(path: str | Path) -> Instance:
    with open(path, "r", encoding="utf-8") as fh:
        raw = json.load(fh)
    return instance_from_dict(raw)


def instance_from_dict(raw: dict) -> Instance:
    if raw.get("schema") != "spip-instance/1":
        raise InstanceError(f"schema must be 'spip-instance/1', got {raw.get('schema')!r}")
    iid = str(_require(raw, "id", "root"))
    c = _require(raw, "config", "root")
    days = int(_require(c, "days", "config"))
    day_start_abs = tuple(int(x) for x in _require(c, "day_start_abs", "config"))
    day_budget = tuple(int(x) for x in _require(c, "day_budget", "config"))
    if len(day_start_abs) != days or len(day_budget) != days:
        raise InstanceError("day_start_abs/day_budget must have length == days")
    config = Config(
        days=days,
        day_start_abs=day_start_abs,
        day_budget=day_budget,
        money_budget=float(_require(c, "money_budget", "config")),
        k_alternatives=int(c.get("k_alternatives", 1)),
        min_diversity=float(c.get("min_diversity", 0.0)),
        lambda_day=float(c.get("lambda_day", 0.0)),
        lambda_member=float(c.get("lambda_member", 0.0)),
        cost_weight_money=float(c.get("cost_weight_money", 0.0)),
        cost_weight_time=float(c.get("cost_weight_time", 0.0)),
        travel_mode=str(_require(c, "travel_mode", "config")),
        mu_day_mode=str(c.get("mu_day_mode", "used_only")),
        night_pins=tuple(sorted(
            (int(d), str(b)) for d, b in (c.get("night_pins") or {}).items())),
    )

    party = _require(raw, "party", "root")
    members = tuple(str(m["id"]) for m in _require(party, "members", "party"))
    if len(set(members)) != len(members):
        raise InstanceError("duplicate member ids")
    weights = {str(m["id"]): float(m.get("weight", 1.0)) for m in party["members"]}
    wsum = sum(weights.values())
    if wsum <= 0:
        raise InstanceError("member weights must sum to > 0")
    weights = {h: w / wsum for h, w in weights.items()}  # normalize defensively
    member_mass = {}
    for m in party["members"]:
        if "mass_kg" in m:
            mm_kg = float(m["mass_kg"])
            if not (mm_kg > 0):
                raise InstanceError(f"member {m['id']}: mass_kg must be > 0")
            member_mass[str(m["id"])] = mm_kg
    normalizers = {h: float(v) for h, v in _require(party, "normalizers", "party").items()}
    for h in members:
        if normalizers.get(h, 0.0) <= 0:
            raise InstanceError(f"normalizer R_h must be > 0 for member {h}")
    fatigue_limit = {h: (None if v is None else float(v))
                     for h, v in (party.get("fatigue_limit") or {}).items()}

    travel = _require(raw, "travel", "root")
    modes_raw = _require(travel, "modes", "travel")
    if config.travel_mode not in modes_raw:
        raise InstanceError(f"travel_mode {config.travel_mode!r} not in travel.modes")
    for mid, mm in modes_raw.items():
        if float(mm.get("speed_kmh", 0.0)) <= 0:
            raise InstanceError(f"mode {mid}: speed_kmh must be > 0")
        if float(mm.get("cost_per_km", 0.0)) < 0:
            raise InstanceError(f"mode {mid}: cost_per_km must be >= 0")
        fpm_raw = mm.get("fatigue_per_min", 0.0)
        if isinstance(fpm_raw, dict):
            for mh, mv in fpm_raw.items():
                if float(mv) < 0:
                    raise InstanceError(
                        f"mode {mid}: fatigue_per_min must be >= 0 (member {mh}: {mv})")
        elif float(fpm_raw) < 0:
            raise InstanceError(f"mode {mid}: fatigue_per_min must be >= 0")
        for _key in ("base_fare", "base_km", "cost_per_min"):
            if float(mm.get(_key, 0.0)) < 0:
                raise InstanceError(f"mode {mid}: {_key} must be >= 0")
        if float(mm.get("base_km", 0.0)) > 0 and float(mm.get("base_fare", 0.0)) == 0:
            # free "included km" without a base fare is silently unmetered;
            # pin it at load (decision_r3_item4 booking-fare fields)
            raise InstanceError(f"mode {mid}: base_km > 0 requires base_fare > 0")
    if config.money_budget < 0:
        raise InstanceError("money_budget must be >= 0")
    # Parse EVERY mode in travel.modes (per-leg arc choice, decision_r3_item4);
    # `mode` stays the default config.travel_mode entry for back-compat.
    all_modes = {}
    for mid, mm in modes_raw.items():
        fpm_val = mm.get("fatigue_per_min", 0.0)
        if isinstance(fpm_val, dict):
            fpm_val = {h: float(v) for h, v in fpm_val.items()}
        else:
            fpm_val = float(fpm_val)
        all_modes[mid] = Mode(
            mid=mid,
            speed_kmh=float(_require(mm, "speed_kmh", "mode")),
            cost_per_km=float(mm.get("cost_per_km", 0.0)),
            cost_kind=str(mm.get("cost_kind", "flat")),
            fatigue_per_min=fpm_val,
            base_fare=float(mm.get("base_fare", 0.0)),
            base_km=float(mm.get("base_km", 0.0)),
            cost_per_min=float(mm.get("cost_per_min", 0.0)),
        )
        if all_modes[mid].cost_kind not in ("flat", "per_seat"):
            raise InstanceError("cost_kind must be 'flat' or 'per_seat'")
    mode = all_modes[config.travel_mode]
    # Instance-level leg-mode choice set (§1c of the item-4 record): absent
    # => every leg uses the default mode and the plan format stays /1.
    leg_modes = tuple(str(x) for x in (travel.get("leg_modes") or [config.travel_mode]))
    for mid in leg_modes:
        if mid not in all_modes:
            raise InstanceError(f"leg_modes entry {mid!r} not in travel.modes")
    buckets = tuple((int(a), int(b), float(f)) for a, b, f in _require(travel, "buckets", "travel"))
    # Coverage of [0,1440): walk the sorted intervals.
    ordered = sorted(buckets)
    cursor = 0
    for a, b, _f in ordered:
        if a != cursor:
            raise InstanceError(f"buckets must tile [0,1440) without gaps/overlap; gap at {a}")
        cursor = b
    if cursor != MINUTES_PER_DAY:
        raise InstanceError(f"buckets must end at {MINUTES_PER_DAY}, got {cursor}")
    matrix = travel.get("matrix") or {}
    matrix_km = travel.get("matrix_km") or {}
    mode_name = config.travel_mode
    if matrix and isinstance(next(iter(matrix.values())), dict):
        matrix = matrix.get(mode_name) or {}
    if matrix_km and isinstance(next(iter(matrix_km.values())), dict):
        matrix_km = matrix_km.get(mode_name) or {}

    places = []
    for idx, praw in enumerate(_require(raw, "places", "root")):
        pid = str(_require(praw, "id", "place"))
        kind = str(_require(praw, "kind", "place"))
        if kind not in ("poi", "base"):
            raise InstanceError(f"place {pid}: kind must be 'poi' or 'base'")
        windows = {}
        for dstr, wins in praw.get("windows", {}).items():
            d = int(dstr)
            if not (1 <= d <= days):
                raise InstanceError(f"place {pid}: window day {d} out of range 1..{days}")
            wl = []
            for w in wins:
                e, l = int(w[0]), int(w[1])
                if not (day_start_abs[d - 1] <= e < l <= day_start_abs[d - 1] + day_budget[d - 1]):
                    raise InstanceError(
                        f"place {pid}: window {[e, l]} not inside day {d} horizon")
                wl.append((e, l))
            windows[d] = sorted(wl)
        fee_kind = str(praw.get("fee_kind", "per_person"))
        # per_minute: bills fee x q_i once per party (decision record
        # reviews/decision_r3_item6_per-minute-fees.md, A3/Q8(iii))
        if fee_kind not in ("per_person", "shared", "per_minute"):
            raise InstanceError(f"place {pid}: bad fee_kind {fee_kind!r}")
        cap = praw.get("capacity")
        values = {h: float(v) for h, v in praw.get("values", {}).items()}
        if kind == "base" and any(v != 0.0 for v in values.values()):
            raise InstanceError(f"base {pid} must have zero values")
        # kind-agnostic sign pin: covers per_minute rates too (R3 item-6
        # erratum, Q10 row 7 -- negative per_minute must raise at load)
        if float(praw.get("fee", 0.0)) < 0:
            raise InstanceError(f"place {pid}: fee must be >= 0")
        fatigue_raw = praw.get("fatigue", 0.0)
        if isinstance(fatigue_raw, dict):
            fatigue = {h: float(v) for h, v in fatigue_raw.items()}
        else:
            fatigue = {h: float(fatigue_raw) for h in members}
        recovers = bool(praw.get("recovers", False))
        cap_raw = praw.get("recovery_cap")
        recovery_cap = None if cap_raw is None else float(cap_raw)
        if recovery_cap is not None and recovery_cap < 0:
            raise InstanceError(f"place {pid}: recovery_cap must be >= 0")
        if recovery_cap is not None and not recovers:
            raise InstanceError(f"place {pid}: recovery_cap requires 'recovers': true")
        if recovers and recovery_cap is None:
            raise InstanceError(f"place {pid}: recovers stops must declare recovery_cap")
        # Sign discipline (F7 running-peak recast, decision_r3_item2 amendment B1):
        # prefix-prune soundness now rests on PREFIX CAUSALITY (a violated
        # running peak cannot be un-happened by any later increment, of any
        # sign), not on a global phi >= 0 pin. What the prune still needs is
        # the per-mode psi >= 0 pin (within-leg monotonicity), enforced above.
        # Signed stop fatigue is admitted ONLY at `recovers: true` places and
        # must lie in [-recovery_cap, 0]; unflagged stops keep the >= 0 pin, so
        # every committed instance stays loader-valid and negfat_trap.json
        # (phi = -5 without the flag) still raises.
        for h, v in fatigue.items():
            if recovers:
                if not (-recovery_cap <= v <= 0.0):
                    raise InstanceError(
                        f"place {pid}: recovery fatigue must lie in "
                        f"[-recovery_cap, 0] (member {h}: {v})")
            elif v < 0:
                raise InstanceError(f"place {pid}: fatigue must be >= 0 (member {h}: {v})")
        places.append(Place(
            pid=pid, idx=idx, name=str(praw.get("name", pid)), kind=kind,
            lat=float(_require(praw, "lat", "place")),
            lon=float(_require(praw, "lon", "place")),
            duration=int(praw.get("duration", 0)),
            fee=float(praw.get("fee", 0.0)),
            fee_kind=fee_kind,
            windows=windows,
            capacity=math.inf if cap is None else float(cap),
            accessible={h: bool(v) for h, v in praw.get("accessible", {}).items()},
            mandatory=bool(praw.get("mandatory", False)),
            fatigue=fatigue,
            values=values,
            category=str(praw.get("category", "")),
            incompatible_with=frozenset(praw.get("incompatible_with", [])),
            meta=praw.get("meta", {}),
            recovers=recovers,
            recovery_cap=recovery_cap,
        ))
    pids = [p.pid for p in places]
    if len(set(pids)) != len(pids):
        raise InstanceError("duplicate place ids")
    place_index = {p.pid: p.idx for p in places}

    start_base = str(_require(raw, "start_base", "root"))
    if start_base not in place_index or places[place_index[start_base]].kind != "base":
        raise InstanceError("start_base must reference a place of kind 'base'")
    lodging = {str(k): float(v) for k, v in raw.get("lodging_cost", {}).items()}
    if any(v < 0 for v in lodging.values()):
        raise InstanceError("lodging_cost (h_b) must be >= 0 everywhere")
    for b in places:
        if b.kind == "base" and b.pid not in lodging:
            raise InstanceError(f"base {b.pid} missing lodging_cost entry")
    end_fixed = raw.get("end_base_fixed")
    if end_fixed is not None:
        end_fixed = str(end_fixed)
        if end_fixed not in place_index or places[place_index[end_fixed]].kind != "base":
            raise InstanceError("end_base_fixed must reference a base")
    for d, b in config.night_pins:
        if not 1 <= d <= config.days:
            raise InstanceError(f"night_pins day {d} out of range 1..{config.days}")
        if b not in place_index or places[place_index[b]].kind != "base":
            raise InstanceError(f"night_pins day {d}: {b} must reference a base")
    pin_last = dict(config.night_pins).get(config.days)
    if end_fixed is not None and pin_last is not None and pin_last != end_fixed:
        raise InstanceError(
            f"night_pins day {config.days}={pin_last} contradicts end_base_fixed={end_fixed}")

    inst = Instance(
        iid=iid, config=config, members=members, weights=weights,
        normalizers=normalizers, fatigue_limit=fatigue_limit, mode=mode,
        buckets=buckets, matrix=matrix, matrix_km=matrix_km, places=tuple(places),
        place_index=place_index, start_base=start_base,
        lodging_cost=lodging, end_base_fixed=end_fixed,
        provenance=raw.get("provenance", {}),
        member_mass=member_mass,
        modes=all_modes,
        leg_modes=leg_modes,
        night_pin_idx={d - 1: place_index[b] for d, b in config.night_pins},
    )
    inst.check_fifo()

    # Symmetrize incompatibilities: listing one direction is enough.
    for p in places:
        for q in p.incompatible_with:
            if q not in place_index:
                raise InstanceError(f"place {p.pid}: unknown incompatible id {q!r}")
    return inst


def plan_format_version(inst: Instance) -> str:
    """Plan schema id to emit (decision_r3_item4 §1c): spip-plan/2 carries a
    per-leg `mode` on each visit record plus a per-day `return_mode`; single-
    mode instances keep emitting spip-plan/1 (the checker infers the leg mode
    as the instance's lone mode). Emitted by plan writers in evaluate.py."""
    return "spip-plan/2" if len(inst.leg_modes) > 1 else "spip-plan/1"
