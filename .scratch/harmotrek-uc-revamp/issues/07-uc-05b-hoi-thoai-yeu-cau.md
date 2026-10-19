# 07: UC-05b Hội thoại, requests and coordination

Status: ready-for-agent

**Blocked by:** 06

Parent spec: `.scratch/harmotrek-uc-revamp/spec.md`. Inventory: `docs/UML/usecases_inventory.md`. Rules: `docs/UML/usecases_contract.md`. Terms: `CONTEXT.md`.

**What to build:** The report parts for UC-05-0007 to 0014: send a request to the system (private, "chỉ mình bạn thấy"; cancel and retry are flows inside it; the system may reply only to the sender or post a message to everyone without copying the private request); declare and update personal requirements («include» the request use case; per-field sharing, private by default); view declaration status («extend» the request use case); create a poll («include» the request use case; any topic, optional references); vote (once, changeable until closed); close a poll (creator or Phó nhóm; result posted to everyone); view in-app notifications. Polls are advisory; the Trưởng nhóm decides. Declaration status values belong to the application layer and are not defined here.

**Serial work:** tickets 02-12 edit the same draw.io document and the same report files. Run them one at a time, never in parallel, and pull the latest branch before starting.

## Acceptance criteria

- [ ] Every "mới" or "sửa" use case among 0007-0014 has a new or reworded US-xx and FR-xx; the FR-29 and FR-47 version-voting requirements are replaced by advisory-poll requirements, and FR-15, FR-16 and FR-19 are updated
- [ ] Vietnamese specification tables exist for UC-05-0007 to 0014, per the thesis-report-contract skill
- [ ] The request use case's exceptions cover a cancelled request, a failed request that can be retried, and a result that must not reveal private inputs
- [ ] Notifications are described as read-only for users; sending them is a system step inside other flows, not a use case
- [ ] The consistency check passes for all of UC-05
- [ ] The main session's `latexmk` build succeeds
