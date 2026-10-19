# Spec: HarmoTrek use-case revamp

Status: ready-for-agent

## Problem Statement

The use-case section of the HarmoTrek thesis report failed review. Its model no longer matches how the team understands the product:

- **"Chuyến đi" means two things.** It is used both for the planning workspace and for the trip being travelled.
- **The actor hierarchy contradicts itself** from one diagram page to the next.
- **Use cases mix two units of work**, e.g. "Rà soát và cập nhật", "Lưu và so sánh", "Xem lịch sử và khôi phục".
- **Whole capabilities have no use case:** nhóm, notifications, tracking settings, polls, community content, billing setup.
- **Notation is inconsistent.** Arrowheads, colours and labels for include and extend vary between pages.
- **Diagram pages are full of debris:** several superseded boundaries per page, author notes, empty template pages, duplicate IDs, and shapes outside their boundary.
- **The report and draw.io have drifted.** The team edited draw.io but not the report, so they no longer agree.

The team and a reviewer reading the report need one coherent, consistently drawn, traceable set of use cases.

## Solution

Rebuild the use cases from one agreed model, then propagate it in order:

1. **Glossary.** `CONTEXT.md` holds the terms: nhóm, hội thoại, chuyến đi, phương án lịch trình, the roles, yêu cầu hệ thống, bình chọn, tham chiếu, thông báo, chuyến đi tham khảo.
2. **Rules.** The use-case contract is rules only: granularity, actors, relationships, UML notation, numbering and the report template.
3. **Inventory.** It is the single source of truth: 66 use cases in 10 families, each with actor, relationships, source requirement and original owner.
4. **Draw.io.** One UC tổng overview page plus one clean page per family, every boundary titled **HarmoTrek**, all in one UML-correct style.
5. **Report.** Updated FR/US tables, rewritten family summaries, and one Vietnamese 12-row specification table per use case, each preceded by its family diagram.

Steps 1–3 are done on branch `worktree-uc-revamp-harmotrek` (commits `d52f413`, `35c08f3`). The user approved the inventory on 2026-10-20; steps 4–5 remain.

## User Stories

### Reviewer and team

1. As a thesis reviewer, I want each use case to be one unit of user work, so that I can judge each specification on its own.
2. As a thesis reviewer, I want every diagram to follow UML 2.x notation, so that include, extend and generalization read unambiguously.
3. As a thesis reviewer, I want the use-case IDs, names and actors to be identical in the diagram, the inventory and the report, so that I can cross-reference without confusion.
4. As a thesis reviewer, I want every use case to cite an existing user story and functional requirement, so that traceability is complete.
5. As a thesis reviewer, I want out-of-scope capabilities such as tính tiền stated explicitly, so that their absence is not read as an omission.
6. As a team member, I want one glossary that defines hội thoại, chuyến đi, nhóm and phương án, so that we stop using "chuyến đi" for two different things.
7. As a team member who owned a family, I want the inventory to mark which families I originally owned, so that I know what to review.
8. As a team member, I want each draw.io page to contain only the current diagram, so that nobody edits a superseded version.
9. As a team member, I want a check that fails when the diagram, inventory and report disagree, so that drift is caught before review.

### Product behaviour the use cases must describe

Account and profile (UC-01, UC-02):

10. As a Khách, I want to register an account, so that I can plan trips.
11. As a Khách, I want to sign in with e-mail and password or with Google, so that I can return to my hội thoại.
12. As a Khách who forgot my password, I want to recover it from the sign-in screen, so that I regain access.
13. As a Khách du lịch, I want to sign out, so that my account is not left open on a shared device.
14. As a Khách du lịch, I want to set up my reusable preference profile once, so that I am not asked the same questions for every hội thoại.
15. As a Khách du lịch, I want to edit my basic profile information, such as name and phone number, so that other members recognise me.
16. As a Khách du lịch, I want to update my reusable preference profile without changing requirements I already confirmed in a hội thoại, so that past plans stay valid.
17. As a Khách du lịch, I want to connect a payment method through an external provider such as Link, so that paid features can be charged without the app storing my card.

Nhóm and its members (UC-03):

18. As a Khách du lịch, I want to create a nhóm of people I often travel with, so that I can invite them quickly later.
19. As a Trưởng nhóm, I want to edit the name, description and other metadata of my nhóm or hội thoại, so that it stays recognisable.
20. As a member, I want to see who is in a nhóm or hội thoại and their roles, so that I know who I am planning with.
21. As a member, I want to leave a nhóm or hội thoại, so that I stop receiving its activity. Leaving a hội thoại must not remove me from the nhóm it was started from.
22. As a Trưởng nhóm, I want to transfer leadership before leaving, so that the nhóm is never left without one.
23. As a Phó nhóm, I want to remove a member who is not a Phó nhóm or the Trưởng nhóm, so that I can manage membership without full authority.
24. As a Trưởng nhóm, I want to change members' roles, so that I can delegate to a Phó nhóm.
25. As a Trưởng nhóm, I want to archive a nhóm or hội thoại as read-only, so that finished work stays available without clutter.
26. As a Trưởng nhóm, I want to delete a nhóm or hội thoại, so that it disappears from every member's list.

Invitations (UC-04):

27. As a Phó nhóm, I want to invite people by picking them from a nhóm and unticking anyone I don't want, or by searching, so that I can bring the right people into a hội thoại.
28. As a Phó nhóm, I want to share an invitation as a link or QR code, so that people I can't search for can join.
29. As an inviter, I want an error when an invitation to the same person and target is already pending, so that I don't send duplicates.
30. As an invitee, I want to accept or decline an invitation, so that I control which nhóm or hội thoại I join.
31. As an invitee who isn't signed in, I want to register or sign in and then return to the invitation, so that I don't lose it.
32. As an invitee, I want a clear message when the invitation expired, was revoked, or I am already a member, so that I understand why I can't join.
33. As a Phó nhóm, I want to revoke a pending invitation, so that someone I no longer want cannot join.
34. As an operator, I want invitation lifetime to come from system configuration, so that it can change without changing the use cases.

Hội thoại (UC-05):

35. As a Khách du lịch, I want typing into the search bar to start a hội thoại immediately, so that I can begin planning without filling in a form.
36. As a Khách du lịch, I want to create a hội thoại through a form with metadata and optional invitations, so that the group is set up from the start.
37. As a member, I want to find and reopen my hội thoại, so that I can continue planning.
38. As a member, I want to send messages to the hội thoại, so that we can discuss the trip.
39. As a member, I want to reference a person (`@`), phương án (`!`) or place (`#`) in a message, so that the discussion points at exact items.
40. As a member, I want to read the hội thoại history, so that I can catch up.
41. As a member, I want to send a request to the system with a slash command that only I can see, so that my interaction doesn't clutter the group.
42. As a member, I want the system to post a message to everyone when my request produces something the group should know, without copying my private request, so that the group stays informed.
43. As a member, I want to cancel or retry my own pending request, so that I stay in control of slow or failed requests.
44. As a member, I want to declare my personal requirements for a hội thoại through a private system request, so that my constraints are known to the system without being exposed.
45. As a member, I want to choose which of my personal fields are shared with other members, so that I keep sensitive data private.
46. As a member, I want to update my personal requirements later, so that the plan reflects changes.
47. As a member, I want to see members' declaration status in the UI or by asking the system, so that I know who still needs to declare.
48. As a member, I want to create a poll on any topic, optionally referencing a phương án, so that the group can express opinions.
49. As a member, I want to vote once in a poll and change my vote until it closes, so that my opinion is counted fairly.
50. As a poll creator or Phó nhóm, I want to close a poll and have its result posted to everyone, so that the discussion can conclude.
51. As a Trưởng nhóm, I want polls to be advisory, so that I keep the final decision.
52. As a member, I want to read my in-app notifications, so that I see invitations, results and reminders.

Places (UC-06):

53. As a member, I want to ask the system for place suggestions ranked by fit, with reasons and sources, so that I discover suitable places.
54. As a member, I want to see a place's details: hours, cost, contacts, source and data uncertainty, so that I can judge it.
55. As a member, I want to choose a place for the hội thoại as ưu tiên or bắt buộc and change that level, so that the planner respects it.
56. As a member, I want to remove a place I chose, so that it no longer constrains planning.

Phương án lịch trình (UC-07):

57. As a member, I want to review the current parameters and ask the system to suggest a phương án, so that I get a plan for the group.
58. As a member, I want to keep a suggested phương án in the hội thoại, so that others can see and compare it, with the system posting that it was saved.
59. As a member, I want to remove a phương án I kept, so that the list stays relevant.
60. As a Phó nhóm or Trưởng nhóm, I want to remove any kept phương án, so that the list stays manageable.
61. As a member, I want to view a phương án day by day on a map, so that I understand it.
62. As a member, I want to compare two phương án side by side, day by day, with a clear visualization, so that the group can decide.
63. As a Trưởng nhóm, I want to start a chuyến đi from a kept phương án, so that the plan becomes the effective itinerary.

Chuyến đi (UC-08):

64. As a member during a chuyến đi, I want to see the next stop and whether we are early or late, using time and my device's GPS, so that I stay on schedule.
65. As a member, I want to be offered alternative suggestions when GPS shows I'm not at the planned event, so that I can adapt.
66. As a member, I want to configure tracking for myself: GPS on or off, whether suggestions show, reminder lead time, acceptable radius, location permission, so that tracking fits me.
67. As a member, I want my location never shared with others unless I explicitly allow it, so that my privacy is protected.
68. As a member, I want to propose an adjustment that is posted to the whole group with a button for the Trưởng nhóm, so that problems on the road are raised quickly.
69. As a Trưởng nhóm, I want to open an adjustment proposal from the chat and apply it, so that the effective itinerary changes only with my decision.
70. As a member, I want to export or share the itinerary (iCalendar), so that I can use it in other apps.
71. As a Trưởng nhóm, I want to end the chuyến đi directly with members notified, so that tracking stops.

Community and administration (UC-09, UC-10):

72. As a Khách du lịch, I want to propose a new place, so that the system's place data grows.
73. As a Trưởng nhóm, I want to publish an ended chuyến đi as a reference trip, sharing only places, order and timings, so that others benefit without our private data being exposed.
74. As a Trưởng nhóm, I want to withdraw my published reference trip, so that I control what I shared.
75. As a Khách du lịch, I want to browse reference trips, so that I find inspiration.
76. As a Khách du lịch, I want to start a hội thoại from a reference trip, so that I can plan from a proven itinerary.
77. As a Quản trị viên, I want to review place data by confidence and update status, so that I find what needs fixing.
78. As a Quản trị viên, I want to update place data with source, time, editor and reason recorded, so that changes are auditable.
79. As a Quản trị viên, I want to approve or reject proposed places, so that only verified data enters the system.
80. As a Quản trị viên, I want to remove a reference trip that violates the rules, so that community content stays appropriate.

### Added 2026-10-20 (scope extension)

81. As a Khách du lịch with a password account, I want to link my Google account, so that I can sign in either way.
82. As a Khách du lịch, I want to unlink Google, but only if I still have another way to sign in, so that I can't lock myself out.
83. As a member, I want to edit a message I sent, with the message marked as edited, so that I can fix mistakes.
84. As a member, I want to delete my own message, so that I can retract what I wrote.
85. As a Phó nhóm or Trưởng nhóm, I want to delete any member's message, so that I can moderate the hội thoại.
86. As a member, I want to reply to a specific message, so that the discussion stays in context.
87. As a member, I want to attach images and files to a message, so that I can share tickets, photos and documents.
88. As an operator, I want attachment size and type limits to come from system configuration, so that they can change without changing the use cases.

## Implementation Decisions

**Model (settled with the user, recorded in `CONTEXT.md`):**

- **Hội thoại** is the planning workspace: a nhóm plus a conversation. **Chuyến đi** is the trip being carried out, started by the Trưởng nhóm from a kept phương án; a hội thoại has at most one active chuyến đi.
- **Nhóm** is shared: people join by accepting an invitation. Creating a hội thoại from a nhóm invites the people picked. The hội thoại has its own nhóm, so leaving it never changes the original. This is a data rule and appears in no use case flow; an accepted invitee is simply "added as a member".
- **Actors:** Trưởng nhóm → Phó nhóm → Khách du lịch (child → parent); also Khách, Quản trị viên, and the secondary actors Google and Link. Thành viên and Người được mời are prose roles, not actors. Roles apply per nhóm.
- **Gửi yêu cầu đến hệ thống** is a real use case, private to the sender.
  - Request-based use cases «include» it: personal requirements, place suggestions, phương án suggestion, polls, adjustment proposals.
  - Viewing members and declaration status «extend» it, because those can also be viewed directly in the UI.
- **No use case for system actions:** notification sending, reminders, solver, LLM and checker steps. Users only read notifications.
- **Polls replace version voting.** They are advisory, and the Trưởng nhóm has final authority. The old approval count, OK vote, draft phương án, combining phương án and version history/restore are dropped.
- **Merges:** membership and lifecycle use cases act on a nhóm, standalone or a hội thoại's. Invitations cover both targets. Link and QR are one use case.
- **Splits:** an action is split when its paths are unlike, e.g. "Rà soát" vs "Cập nhật dữ liệu địa điểm", and "Bắt đầu hội thoại nhanh" vs "Tạo hội thoại".

**Inventory:** 66 use cases in 10 families: UC-01 Tài khoản và xác thực, 02 Hồ sơ và thanh toán, 03 Nhóm, 04 Lời mời, 05 Hội thoại, 06 Địa điểm, 07 Phương án lịch trình, 08 Chuyến đi, 09 Khám phá cộng đồng, 10 Quản trị. IDs are `UC-xx-yyyy`. The inventory and its numbering were approved on 2026-10-20 and are now frozen; any change needs the user's agreement. UC-09 stays a separate family.

**Notation (UML 2.x, checked against uml-diagrams.org; draw.io styles in the contract):**

| Element | Notation |
| --- | --- |
| Association | Solid line, no arrowhead |
| Generalization | Solid line, hollow triangle (`block`, no fill); child → parent |
| «include» | Dashed line, open arrowhead; base → included |
| «extend» | Dashed line, open arrowhead; extension → base |
| Abstract use case | Italic name |

- One colour scheme on every page: oval fill `#D9EAF7`, stroke `#1F4E79`, Arial; actor stroke `#344054`; boundary white with stroke `#333333`.
- Every boundary is titled **HarmoTrek**.
- The existing generator's style constants are aligned with this table. Today its generalization uses `endSize=16`, and its include/extend line is dashed with `dashPattern=5 5`. Either keep those values or document them in the contract; they must not drift.

**Draw.io document:** Google Drive file `usecasedacn.drawio`. Changes go through the draw.io MCP.

- One page per family plus UC tổng, each with exactly one boundary.
- Each family page is titled "UC-xx — <tên> (UC-xx-0001–UC-xx-nnnn)".
- Delete from every page: superseded boundaries, the old UC-Global content, author notes ("Như", "Thịnh"), stray shapes, and the empty Thông báo, Tính tiền and Theo dõi lịch trình templates.
- Page edits are made one at a time. Drive version history is the backup.
- UC tổng shows all actors and their generalizations, plus one oval per family named as the family, with associations.

**Report:**

- **Requirement tables:** update them in the requirements section first. Add new US and FR entries, numbered from US-58 and FR-51, for every use case marked "mới". Reword the contradicted entries in place, keeping their IDs; these are the ones marked "sửa", plus FR-05, FR-28, FR-29, FR-46, FR-47 and FR-49. Rename "chuyến đi" to "hội thoại" wherever the workspace is meant. Mark FR-32 and US-21 as out of scope for this phase.
- **Use-case summary:** rewrite the summary and the actor subsection to match. 
- **Appendix A:** one subsection per family, its diagram figure (PNG exported from draw.io), then one 12-row table per use case following the thesis-report-contract skill. The tables are in Vietnamese, the Name row equals the subsubsection title, and they cite only existing US/FR/NFR codes.
- **Pictures:** replace the old `UC-Group-A…M` pictures.
- **Prose:** all Vietnamese writing follows the thesis-report-contract skill and its base Vietnamese style skills.
- **Off-limits files:** `main.tex` and `preamp.tex` stay untouched.

**Stale documents to update or retire after approval:** `usecases_inventory.vi.md`, `requirements_to_uml.md` and `requirements_to_uml.vi.md`.

## Testing Decisions

- **Seam (approved by the user): one consistency check** at the highest level, which is the artifacts themselves. A script takes the inventory, the draw.io XML export and the use-case appendix. It reports every mismatch and exits non-zero if there is any. This is the only seam; no tests are added at lower levels.
- **Good tests check what a reader sees, not how the files are built.** The checks are:
  - Every inventory ID appears exactly once in the diagram and once in the report, with the same name.
  - No ID appears in the diagram or report that is not in the inventory.
  - Each use case's actors and relationships (association, include, extend, generalization and their direction) match the inventory.
  - Every edge uses exactly one of the contract's styles: association, generalization, include or extend, the latter two labelled with guillemets.
  - Every boundary is titled HarmoTrek, and every family page has exactly one boundary.
  - No use-case shape sits outside a boundary.
  - Every report table has the 12 rows in order, and its Related User Stories cite only US-xx defined in the US table.
- **Prior art:** `scripts/drawio-mcp/gen_usecase_diagrams.py`, the style constants and spec-JSON → draw.io XML generator that the check should reuse; and the thesis-report-contract skill's grep-based term check for the Vietnamese prose.
- **Manual verification:**
  - Build the report with latexmk (main session only) and inspect the use-case pages.
  - Render each draw.io page and look at it.

## Out of Scope

- **Tính tiền:** recording and splitting expenses. It keeps its requirement entries, marked out of scope, and gets no use case or diagram.
- **Group location sharing beyond an explicit per-user opt-in.**
- **Notification channel preferences**, and any user-sent notification.
- **Pre-moderation of reference trips.**
- **Any application code.** This work changes only documentation, diagrams and the report.

## Further Notes

- **Order matters:** inventory approval → draw.io → requirement tables → appendix. The inventory and IDs are frozen once approved.
- **Teammate review:** UC-05 (requests, polls, notifications), UC-07, UC-08 and UC-10 come from families teammates originally owned. Request their review before the report is written.
- **Approved by the user (2026-10-20):**
  - the 66-use-case inventory and its IDs;
  - the account-linking rules (UC-01-0006/0007) and the message edit/delete/reply/attachment rules (UC-05-0015…0018), as written in the inventory;
  - UC-09 Khám phá cộng đồng as a separate family;
  - the single consistency-check seam;
  - updating the report's requirement tables in this PR (Q32).
- **Relationships for message use cases:** edit and delete have no relationship to Gửi tin nhắn (they act on an existing message); reply and attach «extend» it. «include» would wrongly mean every edit sends a message.
- **Pending housekeeping, not yet done:** the inventory tables still use actor abbreviations (Kh, KDL, PN, TN, QTV); replace them with full role names before the inventory is used for the diagrams.
- **Source of decisions:** the grilling session of 2026-10-20 and commit `d52f413` (`CONTEXT.md`, contract, inventory).
