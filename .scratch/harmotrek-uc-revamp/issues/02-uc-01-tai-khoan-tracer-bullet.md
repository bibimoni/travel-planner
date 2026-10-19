# 02: UC-01 Tài khoản và xác thực, plus shared report groundwork (tracer bullet)

Status: ready-for-agent

**Blocked by:** 01

Parent spec: `.scratch/harmotrek-uc-revamp/spec.md`. Inventory: `docs/UML/usecases_inventory.md`. Rules: `docs/UML/usecases_contract.md`. Terms: `CONTEXT.md`.

**What to build:** UC-01-0001 to UC-01-0007 end to end: register; sign in; sign in with Google (generalization of sign in, Google as secondary actor); forgot password («extend» sign in); sign out; link Google; unlink Google (refused if it would leave no way to sign in; linking a Google account whose e-mail belongs to another account is refused; same-e-mail accounts link automatically). Exploring before sign-in is dropped.

This ticket sets the pattern every later family copies, and does the shared report parts once: the actor subsection, the appendix introduction and the opening of the use-case summary.

**Serial work:** tickets 02-12 edit the same draw.io document and the same report files. Run them one at a time, never in parallel, and pull the latest branch before starting.

## Acceptance criteria

- [ ] The UC-01 page in the draw.io document is rebuilt to the contract: exactly one boundary titled HarmoTrek, page title "UC-01 — Tài khoản và xác thực (…)" with the correct ID range, the unified styles, arrows and labels, and exactly the use cases, actors and relationships from the inventory
- [ ] Superseded boundaries, author notes ("Như", "Thịnh"), stray shapes and duplicate IDs for this family are removed from every draw.io page they were on
- [ ] The page is exported as PNG and included in the appendix before the family's tables, replacing the old `UC-Group-*` picture, which is deleted
- [ ] Every "mới" or "sửa" use case in this family has a new or reworded US-xx and FR-xx in the requirement tables (new IDs continue from US-58 and FR-51; reworded entries keep their IDs; "chuyến đi" becomes "hội thoại" wherever the workspace is meant)
- [ ] The family's line in the report's use-case summary matches the inventory
- [ ] Each use case has one 12-row Vietnamese specification table in the appendix, following the thesis-report-contract skill: Name equals the subsubsection title, Basic Flow alternates actor and system, exceptions start "Tại bước X:", Special Requirement cites only existing FR/NFR codes
- [ ] Vietnamese prose passes the thesis-report-contract skill's term check; domain terms follow `CONTEXT.md`
- [ ] The consistency check passes for UC-01
- [ ] The main session's `latexmk` build succeeds with no new warnings (never run latexmk from a subagent; `main.tex` and `preamp.tex` stay untouched)
- [ ] The actor subsection describes the new roles and generalization (Trưởng nhóm → Phó nhóm → Khách du lịch), the secondary actors Google and Link, and says that Thành viên and Người được mời are roles in prose, not actors
- [ ] The appendix introduction describes the family structure without hard-coding final counts (ticket 13 sets them)
- [ ] A short note under this ticket's Comments records the exact steps, so tickets 03-12 can follow the same pattern
