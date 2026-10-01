/* SPIP viz — Vue 3 (global CDN build, no bundler). Leaflet managed imperatively. */
const DAYCOLORS = ['#0b7fab', '#d1600d', '#5b9a3c', '#8b4fbf'];
const clock = t => `${String(Math.floor(t / 60) % 24).padStart(2, '0')}:${String(Math.round(t % 60)).padStart(2, '0')}`;
const fmt = (x, d = 3) => typeof x === 'number' ? +x.toFixed(d) : x;

async function jget(url) {
  const r = await fetch(url);
  const j = await r.json();
  if (!r.ok) throw new Error(j.error || r.statusText);
  return j;
}

// ---- BM25 over POIs (folded accents) ----------------------------------------
const fold = s => s.toLowerCase().normalize('NFD')
  .replace(/\p{M}/gu, '').replace(/đ/g, 'd').replace(/Đ/g, 'd');
const tokenize = s => fold(s).split(/[^\p{L}\p{N}_]+/u).filter(Boolean);

function buildPoiSearch(inst) {
  const docs = inst.places.filter(p => p.kind !== 'base').map(p => {
    const folded = fold(p.name + ' ' + p.id);
    const toks = tokenize(`${p.name} ${p.category} ${p.id} ${(p.meta && p.meta.category_raw) || ''}`);
    const tf = new Map();
    toks.forEach(t => tf.set(t, (tf.get(t) || 0) + 1));
    return { p, folded, tf, len: toks.length };
  });
  const df = new Map();
  docs.forEach(d => d.tf.forEach((_, t) => df.set(t, (df.get(t) || 0) + 1)));
  const N = docs.length || 1;
  const idf = new Map([...df].map(([t, f]) => [t, Math.log(1 + (N - f + 0.5) / (f + 0.5))]));
  const avgdl = docs.reduce((a, d) => a + d.len, 0) / N;
  return { docs, idf, avgdl };
}

function searchPois(P25, q) {
  const qts = tokenize(q);
  if (!qts.length) return null;
  const k1 = 1.2, b = 0.75, fq = fold(q), out = [];
  for (const d of P25.docs) {
    let s = 0;
    for (const t of qts) {
      const tf = d.tf.get(t) || 0;
      if (!tf) continue;
      s += (P25.idf.get(t) || 0) * (tf * (k1 + 1)) / (tf + k1 * (1 - b + b * d.len / (P25.avgdl || 1)));
    }
    if (d.folded.includes(fq)) s += 2;
    if (s > 0) out.push([s, d.p]);
  }
  out.sort((a, b2) => b2[0] - a[0]);
  return out;
}

// ---- Leaflet map -------------------------------------------------------------
let MAP = null, LAYER = null;

function updateMap(res, planIdx = 0) {
  if (!window.L) return;
  const inst = res.instance, plan = res.plans[planIdx];
  const places = Object.fromEntries(inst.places.map(p => [p.id, p]));
  const visited = new Set(plan.days.flatMap(d => d.visits.map(v => v.place)));
  const el = document.getElementById('osmmap');
  if (!el) return;
  // Vue unmounts <main> (and #osmmap) whenever res is null — a MAP bound to a
  // dead container must be dropped and rebuilt against the fresh node.
  if (MAP && MAP.getContainer() !== el) {
    MAP.remove();
    MAP = null;
    LAYER = null;
  }
  if (!MAP) {
    MAP = L.map(el);
    L.tileLayer('https://tile.openstreetmap.org/{z}/{x}/{y}.png',
      { attribution: '© OpenStreetMap contributors', maxZoom: 19 }).addTo(MAP);
    LAYER = L.layerGroup().addTo(MAP);
  } else LAYER.clearLayers();

  plan.days.forEach((d, di) => {
    const c = DAYCOLORS[di % DAYCOLORS.length];
    const seq = [d.start_base, ...d.visits.map(v => v.place), d.end_base];
    // per-leg polylines: car legs drawn dashed+thick (spip-plan/2 mode fields)
    const legModes = [...d.visits.map(v => v.mode || null), d.return_mode || null];
    for (let i = 0; i + 1 < seq.length; i++) {
      const m = legModes[i];
      LAYER.addLayer(L.polyline([[places[seq[i]].lat, places[seq[i]].lon],
                                 [places[seq[i + 1]].lat, places[seq[i + 1]].lon]],
        { color: c, weight: 3, opacity: 0.7,
          ...(m && m !== 'walk' ? { dashArray: '2 6', weight: 5 } : {}),
        }).bindTooltip(m ? `mode: ${m}` : ''));
    }
    d.visits.forEach((v, vi) => {
      const p = places[v.place];
      LAYER.addLayer(L.marker([p.lat, p.lon], { icon: L.divIcon({
        className: 'numdot', html: `<span style="background:${c}">${vi + 1}</span>`,
        iconSize: [20, 20], iconAnchor: [10, 10]
      })}).bindTooltip(`${p.name} — arrive ${clock(v.arrive)}, visit ${clock(v.start)}–${clock(v.depart)}`));
      if (v.start - v.arrive > 0.5)
        LAYER.addLayer(L.circle([p.lat, p.lon], { radius: 25, color: '#b3261e', dashArray: '3 4', fill: false, weight: 1.5 }));
    });
  });
  // 1000-POI pilot: one synchronous Leaflet pass blocked the tab for ~seconds.
  // Chunk the marker work across animation frames instead.
  if (window._mapChunkTimer) cancelAnimationFrame(window._mapChunkTimer);
  const bgJobs = [];
  inst.places.forEach(p => {
    if (p.kind === 'base')
      bgJobs.push(() => LAYER.addLayer(L.marker([p.lat, p.lon], { icon: L.divIcon({
        className: 'basedot', html: '⌂', iconSize: [20, 20], iconAnchor: [10, 14]
      })}).bindTooltip(p.name.replace(' (base)', '') + ' (base)')));
    else if (!visited.has(p.id))
      bgJobs.push(() => LAYER.addLayer(L.circleMarker([p.lat, p.lon], { radius: 5, color: '#8896a5', weight: 1.5, fillColor: '#fff', fillOpacity: 0.9,
        interactive: true })
        .on('mouseover', function () {  // lazy tooltip: don't allocate ~1000 tooltips upfront
          if (!this._tt) { this._tt = true; this.bindTooltip(p.name + ' (not visited)').openTooltip(); }
        })));
  });
  const step = () => {
    for (let n = 0; n < 150 && bgJobs.length; n++) bgJobs.shift()();
    if (bgJobs.length) window._mapChunkTimer = requestAnimationFrame(step);
    else { MAP.fitBounds(L.latLngBounds(inst.places.map(p => [p.lat, p.lon])).pad(0.15));
           MAP.invalidateSize(); }
  };
  if (bgJobs.length) window._mapChunkTimer = requestAnimationFrame(step);
  else { MAP.fitBounds(L.latLngBounds(inst.places.map(p => [p.lat, p.lon])).pad(0.15));
         MAP.invalidateSize(); }
}

// ---- the app -----------------------------------------------------------------
const { createApp, reactive, computed, watch, nextTick } = Vue;

const PRESETS = [
  { label: 'tiny, exact optimum', instance: 'experiments/small_instances/small_n8_d2_p2_s1.json', method: 'exact' },
  { label: 'pilot n20 d2, ALNS', instance: 'data/instances/pilot_hoankiem_n20_d2_p2.json', method: 'alns' },
  { label: 'party of 4, greedy', instance: 'data/instances/pilot_hoankiem_n40_d1_p4.json', method: 'greedy' },
];

createApp({
  data() {
    return {
      DAYCOLORS, clock, fmt,
      presets: PRESETS,
      instances: [],
      inst: null,          // loaded instance (file conditions)
      res: null,           // solve response (embedded overridden instance)
      s: {
        instancePath: '', method: 'alns', seed: 1, iters: '', lambdaMember: '', lambdaDay: '', muDayMode: '',
        moneyBudget: '', dayBudget: '', fatigue: {}, acc: 'enforce', modeSel: '', speed: '',
        days: 1, party: 2, baseOsmId: '', baseFileId: '', valMode: '', valAll: '', valCustom: {},
        k: '', dmin: '',
        dayStarts: [], poiPickerQ: '', tableQ: '',
      },
      POIB: reactive({ pageSize: 25, page: 0 }),
      poiChecked: [],
      mustSet: reactive(new Set()),
      nightPins: {},  // day (1-based) -> base id
      hotels: [],
      inFileBases: [],
      P25: null,
      statusText: 'loading…', statusErr: false, solving: false, pct: 0,
      activePlan: 0,
      es: null,
    };
  },

  computed: {
    // group pilot instances by city, each sorted n↑ days↑ party↑; synthetic last
    instanceGroups() {
      const key = id => {
        const m = id.match(/_n(\d+)_d(\d+)_p(\d+)(?:_s(\d+))?$/);
        return m ? [+m[1], +m[2], +m[3], +(m[4] || 0)] : [1e9, 0, 0, 0];
      };
      const cmp = (a, b2) => {
        const ka = key(a.id), kb = key(b2.id);
        for (let k = 0; k < 4; k++) if (ka[k] !== kb[k]) return ka[k] - kb[k];
        return a.id.localeCompare(b2.id);
      };
      const byCity = {};
      for (const i of this.instances.filter(x => x.group === 'pilot')) {
        const city = (i.id.match(/^pilot_([a-z]+)_/) || [, 'other'])[1];
        (byCity[city] ||= []).push(i);
      }
      const groups = Object.keys(byCity).sort().map(c => ({
        label: `Pilot · ${c} (real OSM)`,
        items: byCity[c].sort(cmp),
      }));
      const small = this.instances.filter(x => x.group === 'small').sort(cmp);
      if (small.length) groups.push({ label: 'Small synthetic', items: small });
      const mb = this.instances.filter(x => x.group === 'multibase').sort(cmp);
      if (mb.length) groups.push({ label: 'Multi-base synthetic (free end-base)', items: mb });
      return groups;
    },
    members() { return this.inst ? this.inst.party.members.map(m => m.id) : []; },
    fileFatigue() {
      const f = this.inst?.party.fatigue_limit || {};
      return Object.fromEntries(this.members.map(m => [m, f[m]]));
    },
    fileSpeed() { return this.inst ? this.inst.travel.modes[this.inst.config.travel_mode].speed_kmh : 0; },
    maxDays() { return this.inst?.provenance?.master_seed != null ? (this.inst?.config.days ?? 4) : (this.inst?.config.days ?? 1); },
    pois() { return this.inst ? this.inst.places.filter(p => p.kind !== 'base') : []; },
    pickerRows() {
      const rows = this.pois.map(p => ({ ...p, shortName: p.name.replace(' (synthetic)', '') }));
      const ranked = this.s.poiPickerQ.trim() ? searchPois(this.P25, this.s.poiPickerQ) : null;
      if (!ranked) return rows.slice(0, 300);  // cap DOM nodes on huge pilots; filter narrows further
      const order = new Map(ranked.map(([sc, p], i) => [p.id, i]));
      return rows.filter(p => order.has(p.id)).sort((a, b) => order.get(a.id) - order.get(b.id)).slice(0, 300);
    },
    prov() { return this.inst?.provenance || {}; },
    realFields() {
      return Object.entries(this.prov.fields || {})
        .filter(([, v]) => String(v).startsWith('real')).map(([k]) => k.split('/').pop());
    },
    synthFields() {
      return Object.entries(this.prov.fields || {})
        .filter(([, v]) => String(v).startsWith('synthetic')).map(([k]) => k.split('/').pop());
    },
    catCounts() {
      const c = {};
      (this.inst?.places || []).forEach(p => { c[p.category] = (c[p.category] || 0) + 1; });
      return c;
    },
    // ---- ranges (guidance lines) ----
    ranges() {
      if (!this.inst) return {};
      const cfg = this.inst.config, m = this.inst.travel.modes[cfg.travel_mode];
      const pois = this.pois;
      const fees = pois.map(p => p.fee).filter(f => f > 0);
      const lodging = Object.values(this.inst.lodging_cost || { base: 0 })[0];
      const dayH = cfg.day_budget.map((b, i) => `${clock(cfg.day_start_abs[i])}→${clock(cfg.day_start_abs[i] + b)}`).join(' · ');
      const fat = [];
      pois.forEach(p => {
        const f = p.fatigue;
        if (f && typeof f === 'object') fat.push(...Object.values(f));
        else if (f != null) fat.push(f);
      });
      const n = pois.length, D = cfg.days;
      return {
        party: `file: ${this.inst.party.members.length} · extra members cycle archetypes with equal weights 1/N`,
        money: `lodging ≈ ${lodging}/day + fees ${Math.min(...fees)}–${Math.max(...fees)}/stop · file: ${cfg.money_budget}`,
        day: `file: ${cfg.day_budget.join('/')} min (= ${dayH}) · relaxed ≈ 480`,
        start: `file: ${clock(cfg.day_start_abs[0])} · afternoon trip: 13:00 (morning venues forfeit)`,
        fatigue: `stop cost ~${Math.min(...fat)}–${Math.max(...fat)} kcal + ${m.fatigue_per_min} kcal per walked min · archetype budgets 710.4–1571.6 kcal/day (FAO/WHO 2004 PAL×BMR — see data/PROVENANCE.md)`,
        speed: 'walk: elderly 3 · child 4 · adult 4.5–5 · GrabCar (HN city): ~20 — booking fare 25k/2km + 8.5k/km + 0.4k/min (official, 2026-09-26)',
        iters: n > 200
          ? `n=${n}: greedy ≈ seconds; ALNS set iters explicitly (100 ≈ 1 min) — without it, auto-capped at 90 s wall`
          : `default here: ${Math.min(2000, Math.max(1500, 40 * n * D))} (= min(2000, max(1500, 40·${n}·${D})))`,
        lm: `file: ${cfg.lambda_member} · 0 = off · 1 = moderate · 2+ strong`,
        ld: `file: ${cfg.lambda_day} · 0 = off · counts days with visits only (min over used days) — an unused day is invisible to μ so packing can dominate; switch μ day mode to rest_penalized to penalize a day left empty with open-window leftovers`,
        vals: this.s.valMode === 'flat'
          ? 'flat: every v_hi equal → utility ranks by stop count/cost; fairness ν trivially equal'
          : this.s.valMode === 'custom' ? "each member's default rating on every POI (replaces archetype values)" : '',
      };
    },
    // ---- POI table (paged + BM25) ----
    tableFiltered() {
      if (!this.inst) return [];
      const base = this.inst.places.filter(p => p.kind === 'base');
      const all = this.pois;
      const q = this.s.tableQ.trim();
      const ranked = q ? searchPois(this.P25, q) : null;
      const list = ranked ? ranked.map(([, p]) => p) : all;
      return base.concat(list);
    },
    pageCount() {
      return Math.max(1, Math.ceil((this.tableFiltered.length - 1) / this.POIB.pageSize));
    },
    tableRows() {
      if (!this.tableFiltered.length) return [];
      const [base, ...rest] = this.tableFiltered;
      const page = Math.min(this.POIB.page, this.pageCount - 1);
      const slice = rest.slice(page * this.POIB.pageSize, (page + 1) * this.POIB.pageSize);
      const off = page * this.POIB.pageSize;
      const mk = (p, no) => ({ ...p, no, shortName: p.name.replace(' (synthetic)', '').replace(' (base)', '') });
      return [base && mk(base, '—'), ...slice.map((p, i) => mk(p, off + i + 1))].filter(Boolean);
    },
    pageRange() {
      const n = this.tableFiltered.length - 1;
      const off = Math.min(this.POIB.page, this.pageCount - 1) * this.POIB.pageSize;
      return `${off + 1}–${Math.min(off + this.POIB.pageSize, n)} of ${n}` +
        (this.s.tableQ.trim() ? ` — BM25 ranked from ${this.pois.length}` : '');
    },
    // ---- result ----
    plan() { return this.res.plans[Math.min(this.activePlan, this.res.plans.length - 1)]; },
    allEmpty() {
      const ps = this.res && this.res.plans;
      return !!(ps && ps.length && ps.every(p => p.days.every(d => !d.visits.length)));
    },
    pairwise() {
      const ps = this.res.plans.map(p =>
        new Set(p.days.flatMap(d => d.visits.map(v => `${v.place}|${d.day}`))));
      const jac = (a, b) => {
        const inter = [...a].filter(x => b.has(x)).length;
        return 1 - inter / (a.size + b.size - inter || 1);
      };
      const cells = [];
      for (let i = 0; i < ps.length; i++)
        for (let j = i + 1; j < ps.length; j++)
          cells.push(`${i + 1}↔${j + 1}=${jac(ps[i], ps[j]).toFixed(2)}`);
      return cells.join(' · ');
    },
    obj() { return this.plan.objective; },
    planMembers() { return Object.keys(this.obj.V); },
    maxV() { return Math.max(...Object.values(this.obj.V), 1e-9); },
    noLeaflet() { return !window.L; },
  },

  watch: {
    res: {
      async handler(v) {
        this.activePlan = 0;
        if (v && v.plans.length) {
          await nextTick();
          updateMap(v, this.activePlan);
        }
      },
    },
    activePlan: {
      async handler() {
        if (this.res?.plans.length) {
          await nextTick();
          updateMap(this.res, this.activePlan);
        }
      },
    },
    's.tableQ'() { this.POIB.page = 0; },
  },

  methods: {
    memberWeight(m, inst = this.inst) {
      return (inst.party.members.find(x => x.id === m) || {}).weight;
    },
    dayStartPlaceholder(k) {
      if (!this.inst) return '--:--';
      const b = this.inst.config.day_start_abs;
      return clock(b[k] ?? b[0]);
    },
    syncDayRows() {
      this.s.dayStarts = Array.from({ length: this.s.days }, (_, i) => this.s.dayStarts[i] || '');
    },
    syncValRows() {
      if (this.s.valMode === 'custom')
        this.members.forEach(m => { if (!(m in this.s.valCustom)) this.s.valCustom[m] = ''; });
    },
    toggleMust(id) {
      this.mustSet.has(id) ? this.mustSet.delete(id) : this.mustSet.add(id);
      this.statusErr = false;
      this.statusText = this.mustSet.size
        ? `${this.mustSet.size} must-go POI(s) set (★) — applied on next Solve` : 'no must-go set';
    },
    fatigueText(p) {
      if (p.fatigue == null) return '—';
      return typeof p.fatigue === 'object'
        ? this.members.map(h => p.fatigue[h] ?? 0).join('/') : p.fatigue;
    },
    windowsText(p) {
      const w = Object.entries(p.windows || {})
        .map(([d, wl]) => `d${d}: ` + wl.map(([a, b]) => `${clock(a)}–${clock(b)}`).join(', ')).join(' · ');
      return w || 'always';
    },
    /** v_i^G = Σ_h ω_h · v_hi / R_h — this stop's contribution to the day's U_d */
    /** F6: accessible by default (= to everyone) unless the instance flags exclusions */
    accDenied(p) {
      const a = p.accessible;
      if (!a) return [];
      return Object.keys(a).filter(m => a[m] === false || a[m] === 0);
    },
    accText(p) {
      if (p.kind === 'base') return '—';
      const d = this.accDenied(p);
      return d.length ? '✗ ' + d.join(', ') : '✓ all';
    },
    accTip(p) {
      const d = this.accDenied(p);
      return d.length
        ? `F6: not accessible for ${d.join(', ')} (e.g. wheelchair=no in OSM); Accessibility=enforce applies, ignore lifts all`
        : 'F6: no restriction — every member may visit (default)';
    },
    /** true when the ACTIVE mode has real road times (speed input must be frozen) */
    speedLocked() {
      const inst = (this.res && this.res.instance) || this.inst;
      if (!inst) return false;
      const mode = this.s.modeSel || inst.config.travel_mode;
      const sum = inst._matrix_summary, m = inst.travel && inst.travel.matrix;
      if (sum) return sum['(active mode)'] != null || sum[mode] != null;
      if (!m) return false;
      const nested = Object.values(m)[0] && typeof Object.values(m)[0] === 'object';
      return nested ? !!m[mode] : true;
    },
    /** truth-in-labeling: real-road-time matrix visibility, pre- and post-solve.
        Sources: last solve result if present, else the loaded instance panel. */
    matrixInfo() {
      const inst = (this.res && this.res.instance) || this.inst;
      if (!inst) return '';
      // counts come from either the picker summary (payload-stripped) or a
      // full embedded matrix (solve results)
      const summary = inst._matrix_summary;
      const m = inst.travel && inst.travel.matrix;
      if (!summary && !m) return '';
      const at = (inst.provenance && inst.provenance.matrix_retrieved_at || '').slice(0, 10);
      const mode = this.s.modeSel || inst.config.travel_mode;
      if (summary) {
        const ks = Object.keys(summary);
        if (ks[0] === '(active mode)')
          return `OSRM road times: ${summary[ks[0]].toLocaleString()} pairs` +
                 (at ? ` (fetched ${at})` : '');
        if (summary[mode])
          return `OSRM ${mode} road times: ${summary[mode].toLocaleString()} pairs` +
                 (at ? ` (fetched ${at})` : '');
        return `synthetic haversine for ${mode} — real OSRM matrix available: ${ks.join(', ')}`;
      }
      const nested = Object.values(m)[0] && typeof Object.values(m)[0] === 'object';
      if (!nested)
        return `OSRM road times: ${Object.keys(m).length.toLocaleString()} pairs` +
               (at ? ` (fetched ${at})` : '');
      const have = Object.keys(m);
      if (m[mode])
        return `OSRM ${mode} road times: ${Object.keys(m[mode]).length.toLocaleString()} pairs` +
               (at ? ` (fetched ${at})` : '');
      return `synthetic haversine for ${mode} — real OSRM matrix available: ${have.join(', ')}`;
    },
    groupValue(pid) {
      const inst = this.res.instance;
      const p = inst.places.find(x => x.id === pid);
      if (!p) return 0;
      const norms = inst.party.normalizers || {};
      return inst.party.members.reduce((s, m) =>
        s + m.weight * ((p.values || {})[m.id] ?? 0) / (norms[m.id] || 1), 0);
    },
    placeName(pid) {
      const p = this.res.instance.places.find(x => x.id === pid);
      return p ? p.name.replace(' (synthetic)', '').replace(' (base)', '') : pid;
    },
    visitTitle(v, day) {
      const p = this.res.instance.places.find(x => x.id === v.place);
      return p ? `fee ${p.fee} (${p.fee_kind}) · window ${JSON.stringify((p.windows || {})[String(day)] || 'anytime')}` : '';
    },
    dayStats(di) { return (this.plan.day_stats || [])[di]; },
    isBinding(di, h, v) {
      const lim = this.dayStats(di).fatigue_limit[h];
      return lim != null && v >= lim - 0.15;
    },
    earlyNote(di) {
      const st = this.dayStats(di);
      if (!this.plan.days[di].visits.length) return ''; // rest day, not a constraint story
      const end = this.res.instance.config.day_start_abs[di] + this.res.instance.config.day_budget[di];
      return st.return_base < end - 60 ? 'early — a constraint (see fatigue chips) stopped the day' : '';
    },

    async loadInstance() {
      this.inst = Vue.markRaw(await jget('/api/instance?path=' + encodeURIComponent(this.s.instancePath)));
      this.P25 = buildPoiSearch(this.inst);
      this.mustSet.clear();
      this.poiChecked = this.pois.map(p => p.id);
      this.hotels = (this.inst._hotels || [])
        .slice().sort((a, b) => fold(a.name) < fold(b.name) ? -1 : fold(a.name) > fold(b.name) ? 1 : 0);
      this.inFileBases = this.inst.places.filter(p => p.kind === 'base');
      this.s.baseOsmId = (this.inst.start_base.match(/base_(\d+)$/) || [])[1] || '';
      this.s.baseFileId = this.inst.start_base;
      this.s.days = this.inst.config.days;
      this.s.party = this.inst.party.members.length;
      this.s.dayStarts = Array.from({ length: this.s.days }, () => '');
      this.s.fatigue = {};
      this.POIB.page = 0;
      this.res = null;
      this.statusErr = false;
      this.statusText = 'ready — pick a condition, then Solve';
    },

    applyPreset(p) {
      this.s.instancePath = p.instance;
      if (p.method) this.s.method = p.method;
      this.loadInstance().then(() => this.solve());
    },

    buildQuery() {
      const q = new URLSearchParams({
        instance: this.s.instancePath, method: this.s.method,
        seed: this.s.seed, days: this.s.days, party: this.s.party,
      });
      const num = { iters: this.s.iters, lambda_member: this.s.lambdaMember,
        lambda_day: this.s.lambdaDay, mu_day_mode: this.s.muDayMode, money_budget: this.s.moneyBudget,
        day_budget: this.s.dayBudget, speed: this.s.speed, k: this.s.k, dmin: this.s.dmin };
      for (const [k, v] of Object.entries(num)) if (v !== '' && v != null) q.set(k, v);
      for (const [h, v] of Object.entries(this.s.fatigue)) if (v !== '' && v != null) q.set('fatigue_' + h, v);
      const ds = this.s.dayStarts;
      if (ds.some(v => v)) q.set('day_start', ds.join(','));
      q.set('acc', this.s.acc);
      if (this.s.modeSel) q.set('mode', this.s.modeSel);
      if (this.s.baseOsmId && this.s.baseOsmId !== ((this.inst.start_base.match(/base_(\d+)$/) || [])[1] || ''))
        q.set('base', this.s.baseOsmId);
      else if (!this.hotels.length && this.s.baseFileId && this.s.baseFileId !== this.inst.start_base)
        q.set('base', this.s.baseFileId);
      if (this.s.valMode === 'flat') q.set('values', 'flat:' + (this.s.valAll || '5'));
      if (this.s.valMode === 'custom')
        q.set('values', 'custom:' + this.members.map(h => this.s.valCustom[h] || '5').join(','));
      const kept = this.poiChecked;
      if (kept.length < this.pois.length) q.set('pois', kept.join(','));
      const must = [...this.mustSet].filter(id => kept.includes(id));
      if (must.length) q.set('must', must.join(','));
      const pins = Object.entries(this.nightPins)
        .filter(([, b]) => b).map(([d, b]) => `${d}:${b}`);
      if (pins.length) q.set('nightpins', pins.join(','));
      return q;
    },

    solve() {
      if (this.es) this.es.close();
      this.solving = true; this.statusErr = false;
      this.pct = 0; this.statusText = 'solving…';
      const t0 = performance.now();
      const es = new EventSource('/api/solve_stream?' + this.buildQuery());
      this.es = es;
      es.addEventListener('progress', e => {
        const d = JSON.parse(e.data);
        if (d.total) {
          this.pct = d.pct;
          const vtag = d.variant ? `variant ${d.variant}/${d.k} · ` : '';
          this.statusText = `solving… ${vtag}${d.i}/${d.total} iters (${d.pct}%) · ${d.elapsed ?? 0}s`;
        } else {
          this.statusText = `solving… ${d.elapsed ?? 0}s`;
        }
      });
      es.addEventListener('stage', e => {
        const d = JSON.parse(e.data);
        this.statusText = d.msg;
        // variant sweeps have no iteration stream: move the bar on variant steps
        const m = /^variant (\d+)\/(\d+)/.exec(d.msg || '');
        if (m) this.pct = Math.round(100 * (+m[1] - 1) / +m[2]);
        if (d.pct != null && !this.pct) this.pct = d.pct;
      });
      es.addEventListener('error', e => {
        let msg = 'connection lost';
        try { msg = JSON.parse(e.data).error || msg; } catch (_) {}
        this.statusErr = true; this.statusText = 'error: ' + msg;
        es.close(); this.solving = false;
      });
      es.addEventListener('result', async e => {
        es.close(); this.solving = false;
        this.res = Vue.markRaw(JSON.parse(e.data));
        this.activePlan = 0;
        const wall = ((performance.now() - t0) / 1000).toFixed(2);
        if (!this.res.plans.length) {
          this.statusText = `infeasible — 0 plans · ${wall}s wall`;
        } else if (this.allEmpty) {
          const mb = this.res.plans[0].money_breakdown;
          const money = mb ? ` (money: lodging ${fmt(mb.lodging, 1)} + fees ${fmt(mb.fees, 1)} + travel ${fmt(mb.travel, 1)})` : '';
          this.statusText = `⚠ plan contains no visits — budget/window constraints left nothing placeable${money} · ${wall}s wall`;
        } else {
          this.statusText = `ok · ${this.res.plans.length} plan(s) · ${wall}s wall`;
        }
        this.pct = this.res.plans.length ? 100 : 0;
      });
    },
  },

  async mounted() {
    try {
      const { instances } = await jget('/api/instances');
      this.instances = instances;
      // URL deep-links: #run=N (example preset) or #instance=path&method=alns&go=1
      const hp = new URLSearchParams(location.hash.slice(1));
      // persisted form state: restore when no deep link drives the config
      const saved = !location.hash && (() => {
        try { return JSON.parse(localStorage.getItem('spipviz-state') || 'null'); }
        catch (_) { return null; }
      })();
      // payload shape: [s, mustArray, poiCheckedArray] — see the $watch below
      const savedOK = Array.isArray(saved) && saved[0] && typeof saved[0] === 'object';
      const sv = savedOK ? saved[0] : {};
      if (savedOK && instances.some(i => i.path === sv.instancePath)) {
        Object.assign(this.s, sv);
        (saved[1] || []).forEach(id => this.mustSet.add(id));
        if (Array.isArray(saved[2])) this._restoreChecked = saved[2];
      }
      const run = hp.get('run');
      if (run && PRESETS[+run - 1]) {
        this.applyPreset(PRESETS[+run - 1]);
      } else {
        this.s.instancePath = hp.get('instance')
          || (savedOK && sv.instancePath)
          || instances.find(i => i.group === 'pilot')?.path || instances[0].path;
        if (hp.get('method')) this.s.method = hp.get('method');
        if (hp.get('seed')) this.s.seed = +hp.get('seed');
        if (hp.get('k')) this.s.k = +hp.get('k');
        if (hp.get('dmin')) this.s.dmin = +hp.get('dmin');
        if (hp.get('mode')) this.s.modeSel = hp.get('mode');
        if (hp.get('money')) this.s.moneyBudget = hp.get('money');
        await this.loadInstance();
        if (hp.get('days')) this.s.days = hp.get('days');  // after loadInstance: it resets s.days
        if (hp.get('must')) hp.get('must').split(',').filter(Boolean)
          .forEach(id => this.mustSet.add(id));
        if (hp.get('go')) this.solve();
      }
      if (savedOK) {  // loadInstance() resets these from the file — re-apply
        if (this._restoreChecked?.length) this.poiChecked = this._restoreChecked;
        if (!hp.get('days') && sv.days) this.s.days = sv.days;
        this.s.dayStarts = Array.from({ length: this.s.days },
                                      (_, i) => this.s.dayStarts[i] || '');
      }
      // persist on any change (light signature: contents-change-detected via
      // joined id array — plain strings, no per-keystroke 1000-entry stringify)
      let saveT = null;
      const sig = () => JSON.stringify(this.s) + '|' + this.poiChecked.join(',') +
        '|' + [...this.mustSet].join(',');
      this.$watch(sig, () => {
        clearTimeout(saveT);
        saveT = setTimeout(() => {
          try {
            localStorage.setItem('spipviz-state',
              JSON.stringify([this.s, [...this.mustSet], this.poiChecked]));
          } catch (_) {}
        }, 400);
      });
    } catch (e) {
      this.statusErr = true;
      this.statusText = 'failed to load: ' + e.message;
    }
  },
}).mount('#app');
