# Human-editorial hold — report/Sections/phan3.tex + phan4.tex + phan5.tex + phan6.tex

**State:** HOLD FOR OWNER DECISION (supervisor), recorded by the autoresearch loop after
iteration #33's coverage map found content drift outside the loop's mandate.

**Fact (machine-verified):** these four sections describe "EquipCare" — a market/roadmap/risk
document about an equipment-maintenance platform (phí đăng ký thợ sửa chữa, escrow VNPay,
TCO ngưỡng cảnh báo linh kiện, OEM Samsung/Daikin/LG) that has no connection to the
group-travel planning platform this thesis's front matter (phan1–2) and abstract announce.

**What the loop did:** fixed every scheduler-facing inconsistency that affects the paper
(chapter thiet-ke-bo-sung synced to the post-R3 model: energy ledger, bookings, per-minute
fees, 42/240 certificate count; bibliography placeholders filled from verified sources).
The loop did **not** rewrite business-strategy content — that decision needs the thesis
owner. Suggested resolution paths, in increasing effort:
 A. rename-in-place: if "EquipCare" IS this platform's working name (dual-product framing),
    one sentence in phan1 scope stating the naming and a sentence in phan3 explaining the
    business layer covers group-travel services; audit then marks the namep consistent.
 B. replace: rewrite phan3–6 with travel-market plans (a rough pass via the same
    revenue-bucket info the report already posits for the app is estimable: subscriptions,
    commission on partner bookings, affiliate POI/guide listings).
 C. omit: leave as-is (current state).

**Audit link:** `.auto/audit.py` check `report_stray_hold_recorded` fails if this file is
ever deleted without the sections being replaced — the anomaly cannot silently ship.
