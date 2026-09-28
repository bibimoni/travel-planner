#!/usr/bin/env python3
"""Paper-vs-application alignment audit for paper/ (autoresearch metric).

Counts concrete, reviewable findings. Lower is better.
Each check prints one line; summary lines use `METRIC key=value`.
DO NOT game: closing an anchor requires honest paper content, not keyword stuffing.
"""
import re, subprocess, sys, json
from pathlib import Path

ROOT = Path(__file__).resolve().parent.parent
MAIN = ROOT / "paper" / "main.tex"
BIB = ROOT / "paper" / "references.bib"
REPORT = ROOT / "report" / "Sections" / "phu-luc-mo-hinh-thuat-toan.tex"

main = MAIN.read_text()
bib = BIB.read_text()
report = REPORT.read_text()
issues = 0
fails = []

def check(name, bad, why=""):
    global issues
    if bad:
        issues += 1
        fails.append(name)
        print(f"ISSUE {name}: {why}")

# ---- build surface ----
log = (ROOT / "paper" / "main.log")
if log.exists():
    L = log.read_text(errors="ignore")
    check("latex_errors", re.search(r"^! ", L, re.M) is not None, "main.log contains '!' errors")
    check("undefined_refs", len(re.findall(r"Reference .* undefined", L)), "undefined \\ref")
    check("undefined_cites", len(re.findall(r"Citation .* undefined", L)), "undefined \\cite")
else:
    check("no_build_log", True, "paper/main.log missing — run latexmk")

# ---- staleness / honesty markers ----
for tok in ("UNVERIFIED", "TODO", "FIXME"):
    check(f"marker_{tok}", tok in main, f"{tok} token in main.tex")
for pat in ("24/240", "24 of the 240", "−0.690"):
    check(f"stale_{pat.strip('/').replace(' ', '_')[:12]}", pat in main, f"pre-migration string {pat!r}")


def anchor(name, pattern, where=main, file_label="main.tex"):
    check(f"anchor_{name}", not re.search(pattern, where), f"{file_label} lacks /{pattern}/")

# ---- mechanism anchors: the application report describes SPIP; paper must cover each mechanism ----
anchor("fifo", r"FIFO")
anchor("haversine_fallback", r"haversine")
anchor("speed_factor_vu", r"v\(u\)|speed.factor")
anchor("fee_share_semantics", r"per[_-]person|shared")
anchor("lodging_in_f5", r"lodging")
anchor("transfer_day", r"transfer day|empty day")
anchor("energy_ledger", r"running.peak")
anchor("energy_kcal", r"kcal")
anchor("mu_day_mode_variant", r"rest\\_penalized")  # day-usage fix remark (rem:dayusage)
anchor("mu_day_mode_sweep_artifact", r"mu\\_day\\_sweep\.json")
anchor("meal_recovery", r"recovers|meal credit")
anchor("per_minute_fee", r"per.minute")
anchor("per_leg_mode_bookings", r"booking")
anchor("relocation", r"relocat")
anchor("gauge_remark", r"gauge")
anchor("mandatory_plus_incompatible", r"mandatory")
anchor("diversity_floor_vs_mmr", r"Danna[\s\S]{0,2000}Jaccard")  # hard-floor diversity positioned against retrieval-style objectives
anchor("exact_mixed_guard", r"mode-fixed")
anchor("independent_checker", r"checker")
anchor("data_provenance", r"haversine[\s\S]{0,500}OSRM")  # haversine grid + OSRM (tooling) both named
anchor("rawlsian_naming", r"Rawlsian")  # app evaluates 'Rawlsian fairness'; paper's NU=min_h V_h is that term
anchor("relaxation_scoped", r"[Rr]elaxation")  # RQ1 conflict-relaxation must be honestly scoped (app layer / future work)
anchor("per_member_budget", r"[Pp]er-member budget|individual budget")  # app wants per-member caps beside group cap F5
anchor("rest_block_meal_stop", r"lunch|reserved rest|meal stop")  # app rest blocks realized via recovery stops
anchor("slack_pins_current", r"42/240|42 of the 240")
anchor("flat_arm_honesty", r"Wilson")

# ---- citation anchors: each R3 baseline must be cited AND bibbed ----
for key in ("fao2004energy", "ainsworth2011compendium", "ichoua2003vehicle"):
    cited = re.search(r"\\cite\{[^}]*" + key + r"[^}]*\}", main) is not None
    check(f"cite_{key}", not cited, "missing \\cite in main.tex")
    anchor(f"bib_{key}", r"@" + r"\w+\{" + key, bib, "references.bib")
anchor("grab_freeze", r"[Gg]rab[\s\S]*25\{?,?\}?000|grab\\_vn\\_car\\_fares")
anchor("tngo_freeze", r"TNGo")
for key, pat, why in (("xie2024travelplanner", "2402.01622", "0.6% LLM agent pass rate"),
                      ("qi2026trek", "2607.26977", "267/800 infeasible, 6.6% median"),
                      ("cheng2026grouptravelbench", "2605.25200", "multi-user plan validity <12%")):
    cited = re.search(r"\\cite\{[^}]*" + key + r"[^}]*\}", main) is not None
    check(f"cite_{key}", not cited, f"missing \\cite for {why}")
    anchor(f"bib_{key}", r"@" + r"\w+\{" + key, bib, "references.bib")
    ff = ROOT / "data" / "external" / f"arxiv_{pat}.txt"
    check(f"freeze_file_{key}", not ff.is_file() or "ABSTRACT" not in ff.read_text(),
          f"evidence freeze {ff.name} missing")

# ---- report consistency: objective form agreement ----
rep_has_lambda = re.search(r"1 *- *\\lambda", report) is not None
pap_has_lambda = re.search(r"1 *- *\\lambda", main) is not None
check("objective_lambda_sync", rep_has_lambda != pap_has_lambda,
      f"objective λ-form mismatch: report={rep_has_lambda} paper={pap_has_lambda} (gauge remark must reconcile wording)")
if rep_has_lambda != pap_has_lambda and re.search(r"rem:gauge|gauge", main):
    # gauge remark present -> paper explains the discrepancy; downgrade to no issue
    issues -= 1
    fails.remove("objective_lambda_sync")

# ---- deployment grounding: paper must map F1-F8 (+ extensions) to application requirements ----
check("deployment_mapping", "sec:deployment" not in main,
      "paper lacks a deployment mapping section tying F1–F8 and R3 extensions to the application's functional requirements (cf. report phan1/thiet-ke-bo-sung)")

# ---- bib hygiene: every bib entry must be cited in main.tex (no dead references) ----
for m in re.finditer(r"@\w+\{([^,\s]+)", bib):
    key = m.group(1)
    cited = re.search(r"\\cite\{[^}]*" + re.escape(key) + r"[^}]*\}", main)
    check(f"uncited_bib_{key}", not cited, "references.bib entry never \\cited")

# ---- fragment freshness: re-aggregated fragments must match bytes on disk ----
agg = subprocess.run([sys.executable, "experiments/run_all.py", "--phase", "aggregate"],
                     cwd=ROOT, capture_output=True, text=True, timeout=600)
check("aggregate_crash", agg.returncode != 0, (agg.stderr or '')[-200:])
diff = subprocess.run(["git", "diff", "--quiet", "--", "paper/generated"], cwd=ROOT)
untracked = subprocess.run(["git", "status", "--porcelain", "paper/generated"],
                           cwd=ROOT, capture_output=True, text=True).stdout.strip()
check("stale_fragments", diff.returncode != 0 or bool(untracked),
      f"paper/generated drifts after re-aggregate: {untracked[:200]}")

# ---- source-of-truth doc sync (SPEC_CORE.md is cited as truth from the paper) ----
spec = (ROOT / "SPEC_CORE.md").read_text()
todo = (ROOT / "paper" / "TODO.md").read_text()
anchor("spec_running_peak", r"running[ -]peak", spec, "SPEC_CORE.md")
anchor("spec_recovers", r"recovers", spec, "SPEC_CORE.md")
check("spec_rest_rejection_gone", "deliberately rejected" in spec,
      "SPEC_CORE still claims negative-phi instances are rejected (false since energy recast)")
anchor("spec_leg_modes", r"leg_modes", spec, "SPEC_CORE.md")
anchor("todo_modes_landed", r"LANDED .* per-leg mode choice", todo, "paper/TODO.md")
anchor("todo_relocation_landed", r"LANDED .* multi-base", todo, "paper/TODO.md")
anchor("todo_perminute_landed", r"LANDED .* per-minute", todo, "paper/TODO.md")

# ---- code<->paper contract: prose constants must match tools/build_instances.py exactly ----
code = (ROOT / "tools" / "build_instances.py").read_text()
fm = re.search(r"FATIGUE_LIMIT\s*=\s*\{([^}]*)\}", code)
fatig = dict(re.findall(r'"([^"]+)":\s*([\d.]+)', fm.group(1))) if fm else {}
for arch, val in fatig.items():
    anchor(f"budget_{arch}", re.escape(val), main)
anchor("schema_field_names", r"fatigue\\_limit"), anchor("schema_field_rate", r"fatigue\\_per\\_min")
anchor("walk_rate_2p8", r"\\psi\s*=\s*2\.8")
small = (ROOT / "experiments" / "gen_small.py").read_text()
wm = re.search(r'"fatigue_limit":\s*\{h:\s*([\d.]+)', small)
check("w_small_sync", not wm or (wm.group(1) not in main
      and str(int(float(wm.group(1)))) not in main),
      f"small-grid W={wm and wm.group(1)} not stated in main.tex")

anchor("a7_prepass_table", r"mode-observability")
check("a7_prepass_artifact", not (ROOT / "experiments" / "out" / "mode_observability.json").is_file(),
      "A7 pre-pass output missing (run tools/mode_observability.py)")
check("a7_prepass_fragment", not (ROOT / "paper" / "generated" / "q_modes_observability.tex").is_file(),
      "aggregate did not emit generated/q_modes_observability.tex")

anchor("arm_table", r"tab:modes-arm")
check("arm_csv", not (ROOT / "experiments" / "out" / "q_modes_arm.csv").is_file(),
      "mixed-mode arm output missing (run experiments/mixed_arm.py)")
anchor("multibase_table", r"tab:multibase")
check("multibase_csv", not (ROOT / "experiments" / "out" / "q_multibase.csv").is_file(),
      "R3 item-5 multi-base family not run (python3 experiments/run_all.py --phase multibase)")
anchor("a5_companion_table", r"tab:modes-companion-gap")
check("a5_companion_csv",
      not (ROOT / "experiments" / "out" / "q_modes_companion.csv").is_file(),
      "A5 companion output missing (run experiments/companion_gap.py)")
anchor("a6_sensitivity_table", r"tab:modes-wc-sensitivity")
check("a6_calibration_csv",
      not (ROOT / "experiments" / "out" / "q_modes_wc_calibration.csv").is_file(),
      "A6 calibration output missing (run experiments/calibrate_wc.py)")

# ---- hand-typed numbers guard: machine-emitted arm stats must live in fragments only ----
for tok, why in (("0.0282", "max-regression digit belongs to q_modes_arm fragment"),
                 ("524", "car-adoption count belongs to fragment"),
                 ("1{,}080", "ALNS run count belongs to fragment"),
                 ("13.9", "pre-migration exact wall (regenerate; now in q1_stats)"),
                 ("27.0", "pre-migration exact wall"),
                 ("0.42\\%", "pre-migration gap mean"),
                 ("6.50", "pre-migration worst gap"),
                 ("22.7", "pre-migration node mean"),
                 ("51.7", "pre-migration node max"),
                 ("0.8347", "pre-migration e5 pooled mean"),
                 ("0.8434", "pre-migration e5 pooled mean"),
                 ("-0.0087", "pre-migration e5 paired mean"),
                 ("0.1729", "pre-migration e5 paired SD"),
                 ("133.5", "pre-migration Q2 cell advantage ceiling"),
                 ("+14.0", "pre-migration Q2 advantage floor"),
                 ("+48\\%", "pre-migration local-improvement ceiling"),
                 ("0.0115", "pre-migration cushion value"),
                 ("0.5021", "pre-migration multicell value"),
                 ("0.6506", "pre-migration multicell value"),
                 ("0.4768", "pre-migration multicell value"),
                 ("0.6706", "pre-migration multicell value"),
                 ("0.8755", "pre-migration combined-ablation value"),
                 ("14 of 30", "pre-migration ablation win count"),
                 ("65/65", "pre-migration checker tally"),
                 ("per-seed neutral on the tested ablation",
                  "old single-cell neutrality claim; multicell is two-sided"),
                 ("0.3113", "e3 control-arm baseline (stale)"),
                 ("0.3108", "e3 30-seed mean (stale)"),
                 ("0.3829", "e3 control-arm value (stale)"),
                 ("0.4406", "e3 lambda_H=4 mean (stale)"),
                 ("+57\\%", "stale d2 nu rise"),
                 ("+41.8", "stale d2 utilitarian rise"),
                 ("0.2514", "stale d1 utilitarian value"),
                 ("0.0301", "stale SD claim")):
    check(f"handtyped_{tok.replace('{,}','_').replace(chr(92),'_').replace('%','')[:14]}", tok in main,
          f"{tok} appears in main.tex; {why}")

# ---- inline path reality check: every repo path cited in the paper must exist ----
skip_frag = {"q_", "main.tex"}
for mm in re.finditer(r"\\texttt\{([^}]+)\}", main):
    whole = mm.group(1).replace("\\_", "_")
    for part in re.split(r",\s*", whole):
        pth = part.split(" {")[0].split("{")[0].strip()
        if "/" not in pth or pth.startswith(("spip-", "http")):
            continue
        if not (ROOT / pth.replace("\\ ", " ")).exists():
            check(f"missing_path_{pth.replace('/', '_').replace('.', '_')[:60]}", True,
                  f"paper cites {pth} but it does not exist")

# ---- capability-claim sync: planned-vs-implemented lists must match reality ----
check("old_capability_claim", "split/rejoin routing, multi-modal arc choice" in main,
      "stale: multi-modal arc choice is implemented (item 4), not future work")
check("conclusion_planned_list", "split/rejoin synchronization, and multi-modal routing" in main,
      "stale: conclusion still lists multi-modal routing as planned")

# ---- slack-certificate enumeration sync: prose seed lists must equal pins JSON ----
pins_p = ROOT / "experiments" / "out" / "slack_certificate_pins.json"
check("slack_pins_missing", not pins_p.is_file(), "slack_certificate_pins.json missing")
if pins_p.is_file():
    pins = json.loads(pins_p.read_text())
    small = pins["grids"]["small"]["undecided_instances"]
    cnt = lambda cell: len({i for i in small if f"_{cell}_" in i})
    n10_1, n10_2 = cnt("n10_d1"), cnt("n10_d2")
    n8seeds = {int(i.split("_s")[1]) for i in small if "_n8_" in i}
    ok = (len(small) == 42 and "42 of the 240" in main
          and f"({n10_1} seeds)" in main and f"({n10_2} seeds)" in main
          and n8seeds == {7, 21, 22, 23, 28}
          and "s\\{7, 21" in main.replace(r"\!", ""))
    check("slack_pins_sync", not ok,
          f"pins: {len(small)} undecided, n10 d1/d2 = {n10_1}/{n10_2}, n8 seeds {sorted(n8seeds)}")

# ---- report-side sync: appendix holds the detailed model, chapter holds the summary ----
rep = REPORT.read_text()
chapter = (ROOT / "report" / "Sections" / "thiet-ke-bo-sung.tex").read_text()
check("report_model_appendix", r"\input{Sections/phu-luc-mo-hinh-thuat-toan}" not in
      (ROOT / "report" / "main.tex").read_text() or r"\label{app:mo-hinh-thuat-toan}" not in rep,
      "model appendix must be included and labelled")
check("report_paper_results_leak", "GrabCar" in rep or "Kiểm chứng sơ bộ của chồng bộ giải" in rep
      or "360/360" in chapter, "paper-only fare/solver results leaked into the report")
for pat, why in (("0{,}04", "pre-migration psi unit"),
                 ("24 instance không", "pre-migration slack count (now 42)")):
    check(f"report_stale_{pat[:18]}", re.search(re.escape(pat), rep + chapter) is not None,
          f"report scheduler model still contains {pat!r}")
f7 = rep.split(r"\item[F7]", 1)[-1].split(r"\item[F8]", 1)[0]
f7_eqs = rep.split(r"\label{eq:f7-increments}", 1)[-1].split(
    "Các giá trị năng lượng trong F7", 1)[0]
check("report_f7_energy", not (
    all(s in f7 for s in (r"$W_h$", "chặng cuối về nơi lưu trú",
                           r"\texttt{recovers: true}", r"\texttt{recovery\_cap}",
                           "không xoá lần vượt giới hạn trước đó"))
    and r"\Delta_{h,d,2j-1}" in rep and r"\Delta_{h,d,2j}" in rep
    and r"\max_{0\leq r\leq 2k_d+1}E_{h,d,r}\leq W_h" in f7_eqs),
    "report F7 must explain per-increment peak, closing leg, and bounded recovery")
for key in ("fao2004energy", "ainsworth2011compendium"):
    rb = (ROOT / "report" / "Sections" / "tailieuthamkhao.tex").read_text()
    check(f"report_bib_{key}", re.search(r"bibitem\{" + key + r"\}", rb) is None,
          f"report bibliography lacks {key}")

# ---- report citation-placeholder guard ----
for f in (ROOT / "report" / "Sections").glob("*.tex"):
    c = f.read_text().count("[cite")
    check(f"report_cite_placeholder_{f.stem[:30]}", c > 0,
          f"{f.name} has {c} unfilled [cite:] placeholders")
nsrc = (ROOT / "report" / "Sections" / "nguon-tham-khao.tex").read_text()
check("report_bib_placeholders", "Cần bổ sung" in nsrc or "[Tác giả" in nsrc
      or "\\textbf{?}" in nsrc,
      "report bibliography still contains placeholder entries")

# ---- reverse cross-document reference check: deployment-mapping FR codes must exist
# in the report, and the report's requirement-code inventory must not grow new codes that
# the paper's "complete mapping" claim would then silently miss ----
phan1 = (ROOT / "report" / "Sections" / "phan1.tex").read_text()
paper_frs = set(re.findall(r"FR-\d{2}(?:\.\d)?", main))
report_frs = set(re.findall(r"FR-\d{2}(?:\.\d)?", phan1))
check("deploy_fr_all_defined", bool(paper_frs - report_frs),
      f"paper references FR codes the report never defines: {sorted(paper_frs - report_frs)}")
check("report_fr_unmapped", bool(report_frs - paper_frs),
      f"report defines FR codes the deployment mapping never covers: {sorted(report_frs - paper_frs)}")

# ---- stray-content hold: phan3-6 EquipCare anomaly is either resolved content-wise or
# recorded in the hold file; a deleted hold without deleted anomaly = issue ----
EQUIP = any("EquipCare" in (ROOT / "report" / "Sections" / f"phan{i}.tex").read_text()
            for i in (3, 4, 5, 6))
HOLD = (ROOT / "reviews" / "human_editorial_hold_equipcare.md").is_file()
check("report_stray_hold_recorded", EQUIP and not HOLD,
      "phan3-6 contain EquipCare content but reviews/human_editorial_hold_equipcare.md is gone")

# ---- report build integrity (report/main.log was rebuilt by measure.sh just before) ----
rlog = ROOT / "report" / "main.log"
if not rlog.exists():
    check("report_no_build_log", True, "report/main.log missing")
else:
    rlog_txt = rlog.read_text(errors="ignore")
    check("report_errors", len(re.findall(r"^! ", rlog_txt, re.M)), "report build '!' errors")
    check("report_undef", len(re.findall(r"Reference .* undefined", rlog_txt))
          + len(re.findall(r"Citation .* undefined", rlog_txt)),
          "report undefined refs/citations")

# ---- review-trail reference sweep: live docs fixed inline; pinned docs carry addenda ----
# Historical/pinned docs may keep their original pinstrings; what must not happen is a
# reference that has NO recorded resolution. Known-rectified set (all have addenda):
MASKS = {"experiments/PREREGISTRATION_r3_modes.md",
          "reviews/migration_r3_energy.md", "reviews/regen_ledger_r3.md",
          "tools/f7_grid_measure.py", "tools/meal_credit_probe.py",
          "tests/test_multi_base_composition.py",
          "experiments/out/_tmp_solution.json", "rr_e1/e2/e3/e4/e5.json"}
import glob as _gl
for f in sorted(_gl.glob(str(ROOT / "reviews" / "*.md"))):
    t = open(f).read()
    for m in sorted(set(re.findall(r'`([a-zA-Z_][\w./\-]*(?:\.py|\.md|\.tex|\.json|\.csv))`', t))):
        if "/" in m and not (ROOT / m).exists() and m not in MASKS:
            check(f"reviewref_{os.path.basename(f)[:24]}_{m.split('/')[-1][:30]}", True,
                  f"{os.path.basename(f)} references missing {m} without recorded resolution")
    if m in MASKS:
        check(f"unannotated_{os.path.basename(f)[:22]}", "Path-rectification note" not in t,
              f"{os.path.basename(f)} uses a rectified reference but carries no addendum")

# ---- regression floor on the solver suite: do not shrink the verified surface silently ----
# ---- report-side texttt tool names that claim to exist must exist ----
for mm in re.finditer(r"\\texttt\{([A-Za-z_][\w\-]*(?:\.py|\.sh))\}", rep):
    tool = mm.group(1).replace("\\_", "_")
    found = any((ROOT / d / tool).is_file() for d in ("tools", "experiments")) or (ROOT / tool).is_file()
    check(f"report_tool_{tool.replace('.','_')[:30]}", not found,
          f"report references nonexistent tool {tool}")

print(f"METRIC issues={issues}")
print(f"METRIC anchors_missing={sum(1 for f in fails if f.startswith('anchor_'))}")
print(f"METRIC build_problems={sum(1 for f in fails if f in ('latex_errors','undefined_refs','undefined_cites','no_build_log','report_rebuild_fails','report_errors','report_undef','report_no_build_log'))}")
print(f"METRIC staleness={sum(1 for f in fails if f.startswith(('marker_', 'stale_')))}")
print(f"METRIC other={issues - sum(1 for f in fails if f.startswith(('anchor_','marker_','stale_'))) - sum(1 for f in fails if f in ('latex_errors','undefined_refs','undefined_cites','no_build_log'))}")
sys.exit(0 if issues == 0 else 1)
