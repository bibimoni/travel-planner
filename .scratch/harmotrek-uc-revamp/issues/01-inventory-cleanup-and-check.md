# 01: Inventory cleanup and the consistency check

Status: ready-for-agent

**Blocked by:** None (can start immediately)

Parent spec: `.scratch/harmotrek-uc-revamp/spec.md`. Inventory: `docs/UML/usecases_inventory.md`. Rules: `docs/UML/usecases_contract.md`. Terms: `CONTEXT.md`.

**What to build:** The planning documents are ready for the family tickets, and a check tells anyone, for one family or for everything, where the diagram, the inventory and the report disagree. Run today, the check fails almost everywhere; that list is the starting point for tickets 02-13.

## Acceptance criteria

- [ ] The inventory tables use full role names (Khách, Khách du lịch, Phó nhóm, Trưởng nhóm, Quản trị viên) instead of Kh, KDL, PN, TN, QTV, and the legend matches
- [ ] The old Vietnamese inventory and both `requirements_to_uml` documents are updated to the approved model or clearly marked superseded, so nothing presents the old 67-task plan as current
- [ ] The existing diagram generator's styles match the contract's notation table (generalization, include/extend arrowheads, colours, HarmoTrek boundary title); any intentional difference is documented in the contract
- [ ] A single check command reads the inventory, the draw.io export and the use-case appendix, and reports every mismatch: IDs and names, actors, relationship type and direction, edge styles, boundary title, one boundary per page, shapes outside boundaries, 12 table rows in order, and Related User Stories citing a US-xx not defined in the report
- [ ] The check runs for one family (e.g. UC-03) or for all; it exits non-zero on any mismatch and prints readable messages
- [ ] Running it on the current draw.io and report produces a failure list, saved as a baseline under this ticket's Comments
- [ ] No draw.io page and no report file is changed by this ticket
