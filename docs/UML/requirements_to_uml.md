# Requirements → UML mapping (draft)

Status: for review before changing draw.io or the report. Product decisions come from [the use-case contract](usecases_contract.md). Policy questions remain visible rather than being filled with invented permissions.

Source report: `report/Sections/thu-thap-yeu-cau-nghiep-vu.tex`. References to **old UC-01 … old UC-08** mean the report's original broad cases, not IDs in the new inventory. `US-*`, `FR-*` and `NFR-*` refer to existing report requirements. `R-*` below are local mapping identifiers, not newly approved report FR identifiers.

## Actor roles

| Role | User-facing responsibilities | Boundary |
| --- | --- | --- |
| Người dùng chưa đăng nhập | Guest exploration, registration, sign-in and password recovery; open invitation entry points | No implicit access to private trips. Authentication state is not membership. |
| Khách du lịch | Reusable profile, create a trip, open their trips | Creating a trip establishes participation and leadership for its creator. |
| Người được mời | Respond to a valid invitation after account access | Receiving a link or QR does not itself grant membership. |
| Thành viên | Own requirements, group discussion, system requests, exploring alternatives and voting | May request/cancel/retry their own requests; may not change another person's private constraints. |
| Trưởng nhóm | Coordinate participation and finalize/apply approved, validated plans | Leadership transfer changes authority, not ownership of personal inputs. Exact management permissions need specification. |
| Quản trị viên | Review and maintain sourced place data | Administration does not imply permission to expose private participant information. |

The leader also participates as a member, and a member is a traveler. If actor generalization is used, the arrows point from specialized role to general role. Do not use actor inheritance as a substitute for per-trip authorization or model a pre-membership invitee as an already-authorized member.

The LLM, solver and independent checker are inside the application boundary. A UI label “Hệ thống” does not create an external actor. Authentication-provider integration is not a reason to place an internal planning component outside the boundary.

## Requirement mapping

A source reference supports the stated capability, not necessarily all new detail. “Expanded” means the contract changes or extends the old report's coverage. “New” means report stories/FRs must be added or amended later.

| Mapping | Required capability / observable outcome | Human roles | Source / coverage |
| --- | --- | --- | --- |
| R-01 | Google and email/password account access, password recovery, guest exploration, return from authentication to invitation context | Not signed in, traveler, invitee | Contract §3; new account-flow specifications; old UC-02 mentions registration from an invitation only |
| R-02 | Establish/update reusable likes, dislikes and personal limits | Traveler | Old UC-01; US-01; FR-01; contract §1/3/5, expanded dislikes coverage |
| R-03 | Explicitly create a workspace; open/resume existing trips | Traveler | Old UC-02; US-03; FR-02; contract §3 overrides first-message automatic creation |
| R-04 | Rename, archive or delete a trip | Authorized trip user, authority TBD | Contract §3; old UC-02 covers naming, archive/delete are new |
| R-05 | Existing-user invitations, links, QR, acceptance/decline, expiry and revocation | Leader/invitation operator, invitee | Old UC-02; US-04; FR-01; contract §3 expands QR and revocation |
| R-06 | View member declaration status, leave/remove participants, transfer leadership | Member, leader; exact permissions TBD | Old UC-02 status flow; US-05; FR-01; contract §3/5 expands membership operations |
| R-07 | Declare/update/confirm private trip inputs separately from reusable profile | Input owner | Old UC-01/02; US-02/05; FR-01; NFR-01; contract §5 |
| R-08 | Post group messages and read the trip conversation | Member | Contract §4; new ordinary-message specifications; old UC-07 contains change requests in group conversation, not a complete messaging specification |
| R-09 | Send private system requests and answer private clarification; publish safe, named system results to the shared timeline | Requesting member, relevant input owner | Old UC-04; US-03/07/09; FR-02; contract §4 changes request visibility |
| R-10 | Track/cancel/retry own system requests without replacing the effective plan on failure | Requesting member | NFR-02/03; old UC-04; contract §4 expands retry and privacy details |
| R-11 | Browse/filter ranked suggestions and inspect place details, reasons and sources | Member; guest scope TBD | Old UC-03; US-23; FR-11; FR-09; NFR-05 |
| R-12 | Add/remove selected places and change preferred/mandatory status in planning inputs | Member proposes; committing shared changes authority TBD | Old UC-03; US-23; FR-11; contract §6; removal/status tasks elaborate selection management |
| R-13 | Review interpreted inputs, confirm authorized inputs and propose/edit shared requirements | Relevant input owner or authorized shared-input confirmer | Old UC-04; US-07/09; FR-02; contract §5 separates input confirmation from voting |
| R-14 | Request solver-generated and independently checked alternatives, including explicitly labeled drafts and infeasibility explanations | Member; old report explicitly gives leader draft viewing | Old UC-04; US-06/08/10/11; FR-03/04/04.3/06.3; contract §4 |
| R-15 | View inline or dedicated itinerary detail, save/compare alternatives and request a combined alternative | Member | Old UC-05/06; US-12/13; FR-05/06/08; contract §6 expands dedicated exploration |
| R-16 | Configure approval rules, vote on versions, inspect approvals, then explicitly finalize a valid version | Member votes, leader finalizes; rule-editor authority TBD | Old UC-05; US-14; FR-05.1; contract §5 adds configured voting. Voting also appears in report `Sections/thiet-ke-bo-sung.tex` |
| R-17 | View/export/share the finalized itinerary and access its offline representation | Member | Old UC-05/06; US-14; FR-08; offline/iCalendar are explicit old UC-06 alternatives |
| R-18 | Follow progress, next stop and routes; access provider contact information | Member | Old UC-06; US-15/16/19/20; FR-07/08/09; NFR-04/05 |
| R-19 | Record paid expenses and inspect own allocation against estimated costs | Member | Old UC-06; US-21; FR-10; no in-app payment execution |
| R-20 | Propose adjustments, inspect differences/history, apply or restore validated approved versions | Member proposes, leader applies/restores | Old UC-07; US-17/18; FR-07.1; NFR-02; contract §4/5 approval-policy compatibility |
| R-21 | Review place-data quality, update records with provenance and inspect change audit | Admin | Old UC-08; US-22; FR-09.1; NFR-05 |

## UML relationship rules

- Actor associations express participation, not permission to perform every variation of a task.
- Grouping tasks under a feature family is not an `include` relationship.
- `include` means required reusable behavior; `extend` means conditional additional behavior at a defined extension point. Neither means “happens next.”
- Invitations are optional for trip creation: do not make them an unconditional inclusion.
- Registration/sign-in from an invitation is conditional on account state. Returning to the invitation is part of that flow; do not imply every acceptance creates an account.
- Opening an itinerary's dedicated page can start from a chat card or the trip's itinerary view. It is not mandatory when reading the inline result.
- Pinch/zoom/pan belong inside exploration flows. They are not external actors or separate top-level tasks in this draft.
- System-request submission is a reusable interaction entry point for several goals, not a prerequisite that forces users to send two separate requests.
- Generation and independent validation are mandatory system behavior for presenting a valid generated plan. A generated plan is not automatically finalized.
- Votes refer to the selected version. Leader finalization requires the threshold, necessary owner confirmations and current validation, not merely a successful vote count.
- A vote cannot override a private hard constraint. Shared-input authority must be specified before drawing unconditional actor associations that grant it to every member.
- QR and links deliver invitations; their encoding/decoding is internal behavior. Invalid or expired invitations belong to exception flows.

## Policies requiring specification before final diagrams

The inventory can contain these tasks without pretending their detailed policies are already settled:

- Guest-exploration content and account-linking behavior.
- Authority to rename/archive/delete, invite/revoke/remove, transfer leadership and configure trip rules; effects on other participants.
- Transfer acceptance, invitation expiry and archive/delete retention behavior.
- Authority for committing shared-input changes. Members can propose a request, but submission alone is not authorization to commit it.
- Vote electorate, threshold calculation and effects of abstention/membership changes.
- Public-result publication under concurrent changes, cancellation or retries; no stale request should silently replace current plans.
- User wording “update the input” is provisionally interpreted as membership-related planning-input updates; this qualification remains in the contract.

The detailed inventory is the next artifact. This mapping does not authorize changes to the live diagram or report.
