# 13: UC tổng, closing cleanup and final counts

Status: ready-for-agent

**Blocked by:** 03, 04, 05, 06, 07, 08, 09, 10, 11, 12 (every family ticket)

Parent spec: `.scratch/harmotrek-uc-revamp/spec.md`. Inventory: `docs/UML/usecases_inventory.md`. Rules: `docs/UML/usecases_contract.md`. Terms: `CONTEXT.md`.

**What to build:** The overview diagram (UC tổng) shows every actor and the generalization chain, with one oval per family named as the family and associations showing who can use which family. The old UC-Global content and the empty Thông báo, Tính tiền and Theo dõi lịch trình template pages are removed, so the draw.io document holds only the overview and ten clean family pages. The report states the final counts (66 use cases, 10 families) and that tính tiền is out of scope. A full build and full check close the work.

## Acceptance criteria

- [ ] The overview page follows the contract: one HarmoTrek boundary, all actors, the Trưởng nhóm → Phó nhóm → Khách du lịch generalization, one oval per family named as the family, associations only
- [ ] The overview is exported as PNG and included in the report before the family sections
- [ ] The draw.io document has no leftover old pages, superseded boundaries, author notes, duplicate IDs or shapes outside boundaries
- [ ] The use-case summary and appendix introduction state 66 use cases in 10 families and that tính tiền is out of scope
- [ ] No `UC-Group-*` picture remains in the report folder and nothing references one
- [ ] The full consistency check passes for the whole document
- [ ] A full `latexmk` build by the main session succeeds, and the use-case pages are visually inspected
- [ ] The teammates who originally owned UC-05 (requests, polls, notifications), UC-07, UC-08 and UC-10 have been asked to review
- [ ] The branch is pushed; a draft PR is opened only if the user asks
