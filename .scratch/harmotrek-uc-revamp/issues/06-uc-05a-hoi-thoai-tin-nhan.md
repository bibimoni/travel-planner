# 06: UC-05a Hội thoại, the conversation part

Status: ready-for-agent

**Blocked by:** 02

Parent spec: `.scratch/harmotrek-uc-revamp/spec.md`. Inventory: `docs/UML/usecases_inventory.md`. Rules: `docs/UML/usecases_contract.md`. Terms: `CONTEXT.md`.

**What to build:** The whole UC-05 page is drawn once, with all 18 use cases and their relationships. This ticket writes the report parts for UC-05-0001 to 0006 and 0015 to 0018: start a hội thoại quickly from the search bar; create one through a form (optional invitation step «extend» UC-04-0001); open and reopen; send a message; reference an object in a message (@ person, ! phương án, # place; «extend» send); read history; edit a message (author only, marked as edited); delete a message (author; Phó nhóm and Trưởng nhóm any; a placeholder stays); reply («extend» send; quotes the original and notifies its author); attach a file («extend» send; size and type limits from configuration).

Edit and delete have no relationship to send. System messages and private requests cannot be edited or deleted by members.

**Serial work:** tickets 02-12 edit the same draw.io document and the same report files. Run them one at a time, never in parallel, and pull the latest branch before starting.

## Acceptance criteria

- [ ] The UC-05 page contains all 18 use cases with the exact relationships from the inventory, including the edges from other families that point at UC-05-0007, in the contract's styles, with one HarmoTrek boundary
- [ ] Superseded UC-05 and UC-06 shapes scattered on other draw.io pages are removed
- [ ] The page is exported as PNG and included in the appendix before this family's tables; the old `UC-Group-*` picture is deleted
- [ ] Every "mới" or "sửa" use case among 0001-0006 and 0015-0018 has a new or reworded US-xx and FR-xx; FR-17/US-41 and FR-18/US-42 cover edit, delete, reply and attachments
- [ ] The UC-05 line in the use-case summary matches the inventory
- [ ] Vietnamese specification tables exist for UC-05-0001 to 0006 and 0015 to 0018, per the thesis-report-contract skill; exceptions include an attachment that is too large or of a disallowed type, and replying to a deleted message
- [ ] The consistency check passes for these use cases and reports only UC-05-0007 to 0014 as missing from the report
- [ ] The main session's `latexmk` build succeeds
