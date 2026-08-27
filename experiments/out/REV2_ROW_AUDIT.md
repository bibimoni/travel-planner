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

