# 12: UC-10 Quản trị

Status: ready-for-agent

**Blocked by:** 02

Parent spec: `.scratch/harmotrek-uc-revamp/spec.md`. Inventory: `docs/UML/usecases_inventory.md`. Rules: `docs/UML/usecases_contract.md`. Terms: `CONTEXT.md`.

**What to build:** UC-10-0001 to UC-10-0004: review place data, update place data (source, time, editor and reason recorded; the change log is part of this flow), approve or reject proposed places, remove a reference trip that violates the rules. Also mark tính tiền (FR-32, US-21) as out of scope for this phase in the requirement tables.

**Serial work:** tickets 02-12 edit the same draw.io document and the same report files. Run them one at a time, never in parallel, and pull the latest branch before starting.

## Acceptance criteria

- [ ] The UC-10 page in the draw.io document is rebuilt to the contract: exactly one boundary titled HarmoTrek, page title "UC-10 — Quản trị (…)" with the correct ID range, the unified styles, arrows and labels, and exactly the use cases, actors and relationships from the inventory
- [ ] Superseded boundaries, author notes ("Như", "Thịnh"), stray shapes and duplicate IDs for this family are removed from every draw.io page they were on
- [ ] The page is exported as PNG and included in the appendix before the family's tables, replacing the old `UC-Group-*` picture, which is deleted
- [ ] Every "mới" or "sửa" use case in this family has a new or reworded US-xx and FR-xx in the requirement tables (new IDs continue from US-58 and FR-51; reworded entries keep their IDs; "chuyến đi" becomes "hội thoại" wherever the workspace is meant)
- [ ] The family's line in the report's use-case summary matches the inventory
- [ ] Each use case has one 12-row Vietnamese specification table in the appendix, following the thesis-report-contract skill: Name equals the subsubsection title, Basic Flow alternates actor and system, exceptions start "Tại bước X:", Special Requirement cites only existing FR/NFR codes
- [ ] Vietnamese prose passes the thesis-report-contract skill's term check; domain terms follow `CONTEXT.md`
- [ ] The consistency check passes for UC-10
- [ ] The main session's `latexmk` build succeeds with no new warnings (never run latexmk from a subagent; `main.tex` and `preamp.tex` stay untouched)
