# 09: UC-07 Phương án lịch trình

Status: ready-for-agent

**Blocked by:** 02

Parent spec: `.scratch/harmotrek-uc-revamp/spec.md`. Inventory: `docs/UML/usecases_inventory.md`. Rules: `docs/UML/usecases_contract.md`. Terms: `CONTEXT.md`.

**What to build:** UC-07-0001 to UC-07-0006: request a phương án («include» UC-05-0007; current parameters shown first), keep it (the system posts that it was saved), remove a kept phương án (own one; any for Phó nhóm and Trưởng nhóm), view details day by day on a map, compare two side by side with a clear visualization, start a chuyến đi (Trưởng nhóm only). Draft, combine, version voting and history/restore are dropped; their requirement entries (FR-28, FR-29, FR-46, FR-47, FR-49) are reworded or retired.

**Serial work:** tickets 02-12 edit the same draw.io document and the same report files. Run them one at a time, never in parallel, and pull the latest branch before starting.

## Acceptance criteria

- [ ] The UC-07 page in the draw.io document is rebuilt to the contract: exactly one boundary titled HarmoTrek, page title "UC-07 — Phương án lịch trình (…)" with the correct ID range, the unified styles, arrows and labels, and exactly the use cases, actors and relationships from the inventory
- [ ] Superseded boundaries, author notes ("Như", "Thịnh"), stray shapes and duplicate IDs for this family are removed from every draw.io page they were on
- [ ] The page is exported as PNG and included in the appendix before the family's tables, replacing the old `UC-Group-*` picture, which is deleted
- [ ] Every "mới" or "sửa" use case in this family has a new or reworded US-xx and FR-xx in the requirement tables (new IDs continue from US-58 and FR-51; reworded entries keep their IDs; "chuyến đi" becomes "hội thoại" wherever the workspace is meant)
- [ ] The family's line in the report's use-case summary matches the inventory
- [ ] Each use case has one 12-row Vietnamese specification table in the appendix, following the thesis-report-contract skill: Name equals the subsubsection title, Basic Flow alternates actor and system, exceptions start "Tại bước X:", Special Requirement cites only existing FR/NFR codes
- [ ] Vietnamese prose passes the thesis-report-contract skill's term check; domain terms follow `CONTEXT.md`
- [ ] The consistency check passes for UC-07
- [ ] The main session's `latexmk` build succeeds with no new warnings (never run latexmk from a subagent; `main.tex` and `preamp.tex` stay untouched)
