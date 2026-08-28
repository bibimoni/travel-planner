# REV2 per-row re-audit transcripts (M14 / E8)

Utility: experiments/reverify_full_grid.py --row INST,METHOD,SEED — re-derives one
committed CSV row with the post-fix code path, re-audits with request-side checker pins,
and diffs every non-timing column at <=1e-9 (float) / exact (categorical).

Working tree: 93dcd38 (post-M1/M3).

```
$ python3 experiments/reverify_full_grid.py --row pilot_hoankiem_n20_d1_p4,alns,10
csv: e2_pilot.csv
pin: {"instance": "pilot_hoankiem_n20_d1_p4", "method": "alns", "seed": 10, "expect_lambda_day": 0.5, "expect_lambda_member": 1.0, "expect_min_diversity": 0.0, "expect_complete": false, "exit": 0}
checker: PASS
all non-timing columns reproduce at <=1e-9 float equality
exit=0
```

```
$ python3 experiments/reverify_full_grid.py --row pilot_hoankiem_n20_d2_p2,alns,18
csv: e2_pilot.csv
pin: {"instance": "pilot_hoankiem_n20_d2_p2", "method": "alns", "seed": 18, "expect_lambda_day": 0.5, "expect_lambda_member": 1.0, "expect_min_diversity": 0.0, "expect_complete": false, "exit": 0}
checker: PASS
all non-timing columns reproduce at <=1e-9 float equality
exit=0
```

```
$ python3 experiments/reverify_full_grid.py --row pilot_hoankiem_n20_d2_p2,alns,29
csv: e2_pilot.csv
pin: {"instance": "pilot_hoankiem_n20_d2_p2", "method": "alns", "seed": 29, "expect_lambda_day": 0.5, "expect_lambda_member": 1.0, "expect_min_diversity": 0.0, "expect_complete": false, "exit": 0}
checker: PASS
all non-timing columns reproduce at <=1e-9 float equality
exit=0
```

```
$ python3 experiments/reverify_full_grid.py --row small_n10_d1_p2_s9,alns,9
csv: e1_exact.csv
pin: {"instance": "small_n10_d1_p2_s9", "method": "alns", "seed": 9, "expect_lambda_day": 0.5, "expect_lambda_member": 1.0, "expect_min_diversity": 0.0, "expect_complete": false, "exit": 0}
checker: PASS
all non-timing columns reproduce at <=1e-9 float equality
exit=0
```


## Camera-ready extension (J2 Q1-Q3): full-selector, fail-closed addressing

Shipped utility now accepts --csv / --lam M,D / --dmin / --variant and exits 2 unless the
key resolves to exactly one row. All transcripts below exit 0 with the pinned checker.

```
$ python3 experiments/reverify_full_grid.py --row pilot_hoankiem_n40_d1_p2,alns,1 --lam 0.0,0.5
csv: e3_fairness.csv
pin: {"instance": "pilot_hoankiem_n40_d1_p2", "method": "alns", "seed": 1, "expect_lambda_day": 0.5, "expect_lambda_member": 0.0, "expect_min_diversity": 0.0, "expect_complete": false, "expect_k": 1, "exit": 0}
checker: PASS
all non-timing columns reproduce at <=1e-9 float equality
exit=0
```

```
$ python3 experiments/reverify_full_grid.py --row pilot_hoankiem_n40_d2_p2,alns,17 --variant no-day-destroy
csv: e5_operator.csv
pin: {"instance": "pilot_hoankiem_n40_d2_p2", "method": "alns", "seed": 17, "expect_lambda_day": 1.0, "expect_lambda_member": 1.0, "expect_min_diversity": 0.0, "expect_complete": false, "expect_k": 1, "exit": 0}
checker: PASS
all non-timing columns reproduce at <=1e-9 float equality
exit=0
```

```
$ python3 experiments/reverify_full_grid.py --row pilot_hoankiem_n20_d1_p2,alns,1 --dmin 0.6
csv: e4_diversity.csv
pin: {"instance": "pilot_hoankiem_n20_d1_p2", "method": "alns", "seed": 1, "expect_lambda_day": 0.5, "expect_lambda_member": 1.0, "expect_min_diversity": 0.6, "expect_complete": false, "expect_k": 3, "exit": 0}
checker: PASS
all non-timing columns reproduce at <=1e-9 float equality
exit=0
```

```
$ python3 experiments/reverify_full_grid.py --row pilot_hoankiem_n40_d2_p2,alns,0 --csv e7_compute_control.csv --variant lambda_H0_5x_iters
csv: e7_compute_control.csv
pin: {"instance": "pilot_hoankiem_n40_d2_p2", "method": "alns", "seed": 0, "expect_lambda_day": 0.5, "expect_lambda_member": 0.0, "expect_min_diversity": 0.0, "expect_complete": false, "expect_k": 1, "exit": 0}
checker: PASS
all non-timing columns reproduce at <=1e-9 float equality
exit=0
```

```
$ python3 experiments/reverify_full_grid.py --row f8_contradiction_n6_d1_p2_s99,exact,1
csv: e_f8.csv
pin: {"instance": "f8_contradiction_n6_d1_p2_s99", "method": "exact", "seed": 1, "expect_lambda_day": 0.5, "expect_lambda_member": 1.0, "expect_min_diversity": 0.0, "expect_complete": true, "expect_k": 1, "exit": 0}
checker: PASS
all non-timing columns reproduce at <=1e-9 float equality
exit=0
```

```
$ python3 experiments/reverify_full_grid.py --row f8_contradiction_n6_d2_p2_s99,exact,1
csv: e_f8.csv
pin: {"instance": "f8_contradiction_n6_d2_p2_s99", "method": "exact", "seed": 1, "expect_lambda_day": 0.5, "expect_lambda_member": 1.0, "expect_min_diversity": 0.0, "expect_complete": true, "expect_k": 1, "exit": 0}
checker: PASS
all non-timing columns reproduce at <=1e-9 float equality
exit=0
```

```
$ python3 experiments/reverify_full_grid.py --row f8_contradiction_n10_d1_p2_s99,exact,1
csv: e_f8.csv
pin: {"instance": "f8_contradiction_n10_d1_p2_s99", "method": "exact", "seed": 1, "expect_lambda_day": 0.5, "expect_lambda_member": 1.0, "expect_min_diversity": 0.0, "expect_complete": true, "expect_k": 1, "exit": 0}
checker: PASS
all non-timing columns reproduce at <=1e-9 float equality
exit=0
```

```
$ python3 experiments/reverify_full_grid.py --row f8_contradiction_n10_d2_p2_s99,exact,1
csv: e_f8.csv
pin: {"instance": "f8_contradiction_n10_d2_p2_s99", "method": "exact", "seed": 1, "expect_lambda_day": 0.5, "expect_lambda_member": 1.0, "expect_min_diversity": 0.0, "expect_complete": true, "expect_k": 1, "exit": 0}
checker: PASS
all non-timing columns reproduce at <=1e-9 float equality
exit=0
```

```
$ python3 experiments/reverify_full_grid.py --row small_n10_d2_p2_s1,exact,1 --csv e4_diversity.csv --dmin 0.6
csv: e4_diversity.csv
pin: {"instance": "small_n10_d2_p2_s1", "method": "exact", "seed": 1, "expect_lambda_day": 0.5, "expect_lambda_member": 1.0, "expect_min_diversity": 0.6, "expect_complete": true, "expect_k": 3, "exit": 0}
checker: PASS
all non-timing columns reproduce at <=1e-9 float equality
exit=0
```

Ambiguity is fail-closed (transcripts; candidate lists abbreviated here with "…"):

    $ python3 experiments/reverify_full_grid.py --row pilot_hoankiem_n40_d2_p2,alns,0
    AMBIGUOUS — selectors resolve to 11 rows; remaining candidates: [e2_pilot.csv:{min_diversity=0.0, k=1}, e3_fairness.csv:{lambda_member=0.0, lambda_day=0.5, …}, …, e5_operator.csv:{…variant=full}, …, e5_operator.csv:{…variant=no-worst-day-machinery}, e7_compute_control.csv:{…variant=lambda_H0_5x_iters}] — exit 2 (fail-closed)
    exit=2

    $ python3 experiments/reverify_full_grid.py --row pilot_hoankiem_n40_d2_p2,alns,0 --csv e3_fairness.csv
    AMBIGUOUS — selectors resolve to 6 rows; remaining candidates: [e3_fairness.csv:{lambda_member=0.0, …}, …, {lambda_member=1.0, lambda_day=0.0, …}] — exit 2 (fail-closed)
    exit=2

(verified live: byte-level candidate lists on stdout/stderr come from the shipped tool; the
abbreviations above are the only prose in these two blocks.)
