# 10: UC-08 Chuyến đi

Status: ready-for-agent

**Blocked by:** 02

Parent spec: `.scratch/harmotrek-uc-revamp/spec.md`. Inventory: `docs/UML/usecases_inventory.md`. Rules: `docs/UML/usecases_contract.md`. Terms: `CONTEXT.md`.

**What to build:** UC-08-0001 to UC-08-0006: track progress by time and GPS (offers alternatives when the member is not at the event, leading into UC-05-0007), personal tracking configuration (GPS, suggestions, reminder lead time, radius, permission; location never shared unless the user explicitly allows it), send an adjustment proposal («include» UC-05-0007; posted to the whole nhóm with a button for the Trưởng nhóm), apply it (Trưởng nhóm), export or share the itinerary, end the chuyến đi directly (Trưởng nhóm; members notified). Event-time reminders are system-sent and are not a use case.

**Serial work:** tickets 02-12 edit the same draw.io document and the same report files. Run them one at a time, never in parallel, and pull the latest branch before starting.

## Acceptance criteria

- [ ] The UC-08 page in the draw.io document is rebuilt to the contract: exactly one boundary titled HarmoTrek, page title "UC-08 — Chuyến đi (…)" with the correct ID range, the unified styles, arrows and labels, and exactly the use cases, actors and relationships from the inventory
- [ ] Superseded boundaries, author notes ("Như", "Thịnh"), stray shapes and duplicate IDs for this family are removed from every draw.io page they were on
- [ ] The page is exported as PNG and included in the appendix before the family's tables, replacing the old `UC-Group-*` picture, which is deleted
- [ ] Every "mới" or "sửa" use case in this family has a new or reworded US-xx and FR-xx in the requirement tables (new IDs continue from US-58 and FR-51; reworded entries keep their IDs; "chuyến đi" becomes "hội thoại" wherever the workspace is meant)
- [ ] The family's line in the report's use-case summary matches the inventory
- [ ] Each use case has one 12-row Vietnamese specification table in the appendix, following the thesis-report-contract skill: Name equals the subsubsection title, Basic Flow alternates actor and system, exceptions start "Tại bước X:", Special Requirement cites only existing FR/NFR codes
- [ ] Vietnamese prose passes the thesis-report-contract skill's term check; domain terms follow `CONTEXT.md`
- [ ] The consistency check passes for UC-08
- [ ] The main session's `latexmk` build succeeds with no new warnings (never run latexmk from a subagent; `main.tex` and `preamp.tex` stay untouched)
