# Use-case contract

This document records the agreed product experience and modeling boundaries for decomposing the report's eight broad use cases. It is a design contract, not a claim that the application is already implemented.

## 1. Domain vocabulary

| Term | Meaning |
| --- | --- |
| **Trip / Chuyến đi** | A persistent workspace containing the conversation, participants, trip requirements and itinerary alternatives. A trip can exist without an itinerary. |
| **Itinerary / Lịch trình** | A concrete travel plan containing places, routes and timings. A trip can have multiple alternatives, but only one currently finalized itinerary. |
| **Reusable preference profile / Hồ sơ sở thích** | A user's likes, dislikes and personal limits that can be reused across trips. |
| **Personal trip requirements / Yêu cầu cá nhân cho chuyến đi** | The user's preferences and constraints confirmed for a particular trip. Changing these does not change the reusable profile. |

The current model does not require a separate persistent group object: participants belong to a trip. Do not introduce separate “join group” and “join trip” use cases unless the product later defines groups independently of trips.

## 2. Actors and system boundary

- **Khách du lịch:** the person using the application, including solo planning.
- **Trưởng nhóm:** the participant responsible for coordinating a trip and explicitly finalizing an itinerary after the configured voting threshold and validation requirements are satisfied.
- **Phó nhóm (Deputy):** a participant with delegated management permissions below the leader's. The role is confirmed; its exact permission set is still under review.
- **Thành viên:** a participant in a trip.
- **Người được mời:** the role of a person responding to an invitation before becoming a participant.
- **Quản trị viên:** the role responsible for platform/data administration, outside the normal trip-planning journey.

These are roles, not necessarily separate people. The invitation role does not by itself require a separate actor symbol in every diagram.

The **LLM, solver and independent checker are internal parts of the system**, not additional UML actors:

- The LLM interprets conversation, asks clarifying questions and explains results.
- The solver generates itinerary alternatives.
- The independent checker validates itineraries before they are presented as valid.

Avoid naming a use case “chat with an agent” in a way that suggests another external actor. Prefer user-task wording such as **Trao đổi yêu cầu lập kế hoạch**.

## 3. Core application journey

1. During onboarding, the user tells the application what they like and dislike. This establishes their reusable profile; skipping questions is allowed.
2. The user explicitly creates a trip, analogous to starting a new conversation in an LLM chat application.
3. The new trip provides an initially empty conversation workspace. Sending the first message is not required to create the trip.
4. The user may plan alone or invite friends. Invitations are optional, not a prerequisite for planning.
5. Participants discuss the trip, contribute their requirements and explicitly request help from the system.
6. The system clarifies and confirms planning inputs, generates alternatives through the solver and validates them independently.
7. Participants inspect and compare alternatives and vote on a specific itinerary version. After the trip's confirmation threshold is met and validation requirements pass, the leader explicitly finalizes that version; reaching the threshold does not finalize it automatically.
8. The trip remains available for continued conversation, viewing the itinerary and requesting changes.

Opening an existing trip and creating a new trip are distinct user tasks. Viewing a trip workspace and viewing a generated itinerary are also distinct.

### Confirmed account-access scope

Support Google sign-in and email/password registration and sign-in, password recovery for password accounts, exploration before sign-in, and registration/sign-in from an invitation before joining. Account access must return the user to the invitation or trip context they started from. Guest exploration does not grant access to private trips or another user's data.

The exact features available during guest exploration, credential-management details and account-linking behavior remain to be specified. “Support all” refers to the account flows discussed above, not every possible identity provider.

### Confirmed trip and membership scope

Support the following operations:

- Invite an existing user.
- Generate/share an invitation link and display it as a scannable QR code.
- Open a link or scan a QR code to access the same invitation flow; QR is another way to convey the invitation, not a different membership model.
- Accept or decline an invitation; handle expiration and revocation.
- Leave a trip, remove a participant, transfer leadership and support a deputy role.
- Rename, archive and delete a trip.

**Archive is confirmed as read-only access:** the trip leaves the active-trip view but participants with existing access can still open its conversation and itineraries. It is not an inaccessible trip. Reopening an archive does not by itself reactivate editing; unarchiving is not yet approved.

**Delete is confirmed as removal from everyone's trip list:** this is a leader-controlled shared-trip action, not a personal hide action. This visibility decision does not authorize permanent physical erasure of stored history; retention and direct-link access after deletion still need specification.

Recommended deputy permissions, awaiting approval: manage invitations and coordinate member readiness, with ordinary member capabilities. Keep finalization, approval-count configuration and role assignment with the leader. Deputy appointment/revocation need explicit authority; having a deputy does not expose private participant inputs.

Other management permissions, invitation expiration and transfer acceptance behavior remain to be specified. Do not conflate leaving a shared trip with deleting it for everyone.

**Leadership transfer does not transfer personal requirements.** Those remain owned by their original participants. Changing only the leader does not change their preferences or constraints and does not itself invalidate an itinerary's feasibility. Adding/removing participants or changing their planning inputs requires review of affected itinerary validity; prior versions must not be silently overwritten.

Working interpretation of the user's “update the input”: membership changes update the participant set used for new planning inputs. New participants confirm their own trip requirements; departing participants are excluded from new planning inputs. Updating inputs does not automatically regenerate or apply an itinerary, overwrite old input versions, or alter ownership of personal requirements.

## 4. Shared conversation UI

### One trip, one shared conversation, private system prompts

Ordinary member discussion and published system results share the trip timeline. **A member's system prompt is visible only to that member**, not to everyone in the trip. Drafting/submitting a system request is not a group message.

Requests can be invoked using slash commands in the chat composer, in the style of Discord. The user's `/create_trip` example establishes this interaction style; exact command names and meanings are not finalized. Distinguish creating a trip workspace from generating an itinerary inside it. An illustrative itinerary command is `/lap_lich`.

Illustrative layout; not a final visual specification. The system-authored result header naming the requester is approved:

```text
Hà Nội cuối tuần                     [Thành viên] [Lịch trình]

SHARED TIMELINE — visible to trip participants
An:   Mọi người muốn đi bảo tàng không?
Bình: Có, nhưng chiều mình phải về.

Hệ thống · Theo yêu cầu của An:
Đây là các phương án…
[Phương án A] [Phương án B] [Xem chi tiết]

────────────────────────────────────────────────────────────
PRIVATE REQUEST — visible only to An
/lap_lich Đề xuất lịch đi bảo tàng vào buổi sáng.
[Đang xử lý…]                         [Hủy yêu cầu]
```

### Submission and result behavior

| Action | Contract |
| --- | --- |
| **Gửi nhóm** | Posts a message for trip participants. It does not automatically change planning requirements or invoke the solver. |
| **Gửi yêu cầu hệ thống / slash command** | Sends a private prompt to the system. Completed planning results are published to the shared conversation. Private-input commands such as `/setup` retain a requester-only review/save flow. |
| **Hủy yêu cầu** | A member can cancel their own pending request. Cancellation must not finalize an itinerary or replace the current one. |
| **Thử lại yêu cầu** | A member can retry their own failed/canceled request. Retrying does not grant authority to change someone else's private requirements. |

- Any trip member can submit a system request, including asking for itinerary generation, and cancel/retry their own requests. Leadership is not required to generate alternatives.
- A system request can ask a question, explore places, clarify requirements or request an itinerary. It does not necessarily invoke the solver.
- Ordinary discussion is not silently committed as a planning requirement. Relevant shared conversation can inform an explicit request, but important interpreted inputs must be confirmed.
- Shared publication must not copy the private prompt or disclose private inputs. If clarification would reveal private information, keep it requester-only or in the input owner's private surface.
- Show progress, errors and clarification to the requester; publish completed planning results rather than a public stream of private request activity. A private `/setup` review/save confirmation is not automatically broadcast. Detailed streaming and failure behavior remain to be specified.
- Attribute results with a system-authored header such as **Hệ thống · Theo yêu cầu của An**, rather than presenting the answer as a message authored by An. This attribution is approved. Display names must not disclose private constraints.
- Generating an alternative does not finalize it or replace the itinerary currently in effect.
- Changes to a finalized itinerary must originate from user requests and follow the agreed approval policy; the system must not silently apply them.
- In a solo trip, the composer defaults to requesting the system. The shared result is visible to the sole participant.
- In a group trip, ordinary messages default to group submission. Slash-command/request mode must be visibly distinguishable from group-message mode, including its private visibility.

Buttons and slash commands are entry points to tasks, not automatically separate UCs. Exact labels and command names can be refined without changing these boundaries.

## 5. Personal requirements and privacy

Personal requirements use a separate private surface, provisionally named **Yêu cầu của tôi**. They are not entered by default as public messages in the shared timeline.

- The application can preload the reusable profile, then let its owner confirm or adjust it for the trip.
- Each participant controls their own private preferences and constraints.
- Other participants can see whether the person has joined and confirmed the necessary information.
- Group-facing results explain planning consequences without exposing fields that their owner has kept private.
- The user proposes per-field sharing before submission: selected fields can be visible to trip members, while unselected fields remain private. This updates the design direction from blanket-private to private-by-default with explicit owner-controlled sharing; the exact setup screen is a proposal for review below.
- “Public” in this flow means **shared with trip participants**, not available to the internet, unauthenticated guests or invitation recipients who have not joined.
- The system must not leak unshared inputs into shared responses or explanations. Choosing to share a field does not publish the private prompt or grant others authority to edit that field.
- Transferring leadership changes authority, not ownership or visibility of personal requirements.
- Group approval cannot override a participant's private limits. A proposed change to those limits requires the owner's confirmation.

### Proposed `/setup` interaction

The user proposes entering `/setup` in chat, answering LLM questions, then choosing which interpreted fields to share before saving. This is a private input task, not a public group discussion. It does not settle authority over shared trip-wide requirements.

Recommended short flow, awaiting review of the exact UI:

1. Preload the reusable profile and any existing trip-specific inputs.
2. Let the LLM ask only about missing or changed information; do not require full onboarding again for every trip.
3. Show one editable review card/form with interpreted values and a per-field **Chia sẻ với thành viên chuyến đi** control, defaulting to private. Budget/health fields receive the same explicit consent requirement.
4. The owner explicitly saves once. Application code validates and persists the reviewed values and visibility flags; the LLM does not directly write authoritative requirements or decide visibility.
5. Record which values are confirmed for this trip without silently altering the reusable profile or effective itinerary. The review/save flow stays requester-only; field-sharing choices govern later access by trip participants, not automatic publication of the entire setup exchange. Where shared fields are displayed (participant details or an explicit shared summary) remains a UI detail for review.

`/setup` is an entry point to declaring/updating personal trip inputs, not a duplicate UC for the same task. Using similar conversation-assisted input during reusable-profile onboarding does not merge the reusable and trip-specific records.

### Clarifying inputs versus approving a plan

These are different decisions:

1. **Personal-input confirmation:** “The system interpreted my budget or availability correctly.” Only the owner can confirm or change this input.
2. **Shared-input confirmation:** “These are the dates, destinations or mandatory places we are planning around.” The authority to confirm shared-input changes still needs to be specified.
3. **Itinerary approval:** “I agree to this concrete travel plan.” This is where the approved voting system applies.

The leader configures an **absolute required approval count** in trip rules. When someone proposes a particular itinerary version, participants click **OK** on that version's card. Its approval bar displays the current count, required count and remaining approvals, for example **2/3 approvals · 1 more required**. The denominator is the configured requirement, not necessarily the total number of participants. Count each eligible participant at most once per version.

Percentage-based thresholds are not required by the current design. Eligibility, changing/removing an existing approval, changing the threshold during voting and membership-change effects still need specification.

**Approved:** votes attach to a specific itinerary version. Satisfying the configured threshold allows the leader to finalize that version, provided required personal inputs are confirmed and the itinerary passes validation against current inputs. Finalization remains an explicit leader action; reaching the threshold does not finalize automatically.

An approval threshold does not make an invalid itinerary valid and must not override an individual's hard constraints. Material changes to an itinerary or its relevant inputs require review/reconfirmation rather than carrying old votes forward silently.

Still to define: eligible voters, the effect of abstention or membership changes, changes to votes/thresholds during voting, and shared-input approval authority. These details do not change the agreed separation between owner-confirmed personal inputs, shared planning inputs and version-specific itinerary votes.

## 6. Use-case decomposition boundary

The eight existing report UCs are starting feature families, not the required final number of detailed use cases.

The expected **40–60 UCs is a signal of desired detail, not a numerical quota**. Decompose into concrete user tasks that can each be described with a trigger, relevant permissions, main flow, alternatives, exceptions and an observable completion outcome.

A detailed task can receive its own specification even when it contributes to a larger user goal. Shared screens or shared implementation do not require tasks to be merged.

Examples of detailed candidates to consider separately:

- Creating a trip versus opening an existing trip.
- Sending a group message versus directing a planning request to the system.
- Inviting an existing user versus sharing an invitation link.
- Accepting versus declining an invitation.
- Removing a selected place versus changing its preferred/mandatory status.

Do not turn every gesture or internal operation into a top-level UC:

- Pinching, zooming, panning and selecting map markers must be documented in map interaction flows and acceptance criteria.
- Filtering can remain a flow within browsing suggestions unless the inventory identifies a distinct task that warrants its own specification.
- LLM extraction, solver execution and checker validation are system steps within user-facing flows.

Not assigning a detail its own UC does not mean omitting the detail from the specification.

### Communication boundaries

| User-facing capability | Purpose |
| --- | --- |
| **Trao đổi với thành viên trong chuyến đi** | Communicate with other participants. |
| **Trao đổi yêu cầu lập kế hoạch** | Ask the system questions or communicate planning intent. |
| **Khai báo yêu cầu cá nhân** | Privately contribute or update personal trip inputs. |

Communication with the system is not identical to generating an itinerary. The detailed inventory must preserve this distinction while avoiding duplicate specifications of the same interaction.

### Viewing boundaries

- **Xem chuyến đi:** inspect or resume the trip workspace.
- **Duyệt địa điểm:** explore suggestions before scheduling.
- **Xem lịch trình:** inspect a concrete generated plan, including its days, stops and timings.
- **Xem lịch trình trong hội thoại:** inspect the inline result/card without leaving the trip conversation.
- **Xem chi tiết / khám phá lịch trình:** open a dedicated exploration page through a **Xem chi tiết** action on the chat result. Inspect days, stops, timings and the route map; document pan, pinch/zoom and marker selection within this flow.

Both inline viewing and dedicated exploration are confirmed product capabilities. The inventory should distinguish their user tasks rather than omitting the detailed page or creating a UC for each gesture.

## 7. Reconciliation with the existing report and diagram

The following are known differences to resolve when editing those artifacts:

- The report currently says the first message automatically creates a trip. The agreed experience explicitly creates the workspace before chatting.
- UC-02 currently bundles creation, invitations, invitation responses and personal requirement declaration. These need detailed task-level decomposition.
- Conversation with members and system requests need separate behavioral specifications: group messages are shared, prompts are requester-only, and completed system results are shared. This supersedes the earlier contract's public-prompt assumption.
- Viewing/resuming a trip, inline itinerary viewing and dedicated itinerary exploration need explicit coverage.
- Preserve leader finalization in the report, adding the requirement that the configured group-voting threshold is satisfied for the selected itinerary version before finalization.
- Account access, QR/link invitations, leadership transfer, deputy-role management, read-only archive, shared-list deletion and request cancel/retry need coverage alongside the existing report's tasks.
- Add private conversation-assisted `/setup` with application-controlled persistence and explicit per-field sharing, rather than assuming every personal field is always visible only to its owner.
- The live diagram distinguishes “Tạo nhóm” from “Tạo chuyến đi” and “Xác nhận tham gia nhóm” from “Xác nhận tham gia chuyến đi.” Align these with the single trip-workspace model unless independent groups are subsequently approved.

## 8. Numbering and agreed artifact sequence

Use a single increasing sequence: **UC-01, UC-02, UC-03, ...** across the final inventory. Do not use family-prefixed child IDs such as UC-02.01. Feature-family headings can organize the inventory without changing its IDs. Assign final IDs after agreeing on the inventory order, and keep them consistent across requirements, diagrams and the report.

The agreed work sequence is:

1. **Update this contract** with confirmed decisions and clearly labeled recommendations/open questions.
2. **Map requirements to UML:** identify actor roles, user tasks, permissions, outcomes and their relationships from the contract and report. Record traceability to user stories and functional requirements; do not invent an existing source requirement for a newly added capability.
3. **List the detailed decomposition** across all eight existing families plus missing capabilities. Review the list before treating the inventory as final.
4. **Update draw.io through MCP** using the agreed inventory and numbering. Diagram overview/detail organization remains a presentation decision; the full inventory must remain traceable.
5. **Update the report**, reconcile UC text and references, incorporate the draw.io diagrams and verify the LaTeX output.

No diagram or report changes are implied by a contract-only update. The latest user approval supersedes the earlier per-use-case page plan and authorizes **seven family diagrams A–G** in the live Draw.io document, preserving `UC-Global ` unchanged and replacing the individual-use-case pages. The families are A: UC-01–06 (6), B: UC-07–08 (2), C: UC-09–13 (5), D: UC-14–19 (6), E: UC-20–25 (6), F: UC-26–31 (6), and G: UC-32–36 (5). Each group diagram precedes that group's detailed use-case tables in the report; all 36 use cases receive tables, including the invitation cases UC-14–19. The report embeds only the seven family diagrams, not superseded per-use-case figures. Use one Kimi-K3 agent per family page; because the agents edit one shared live Draw.io document, serialize their page edits. Keep the approved Arial/pale-blue/charcoal/pale-amber style, source-supported actors and UML relationships, and unresolved permissions as TBD notes. Do not modify `main.tex` or `preamp.tex`, and do not stage, commit or push. Inventory families H–L retain their existing overview coverage; the draft deputy-role candidates UC-66/67 remain outside this delivery slice.

## 9. Remaining decisions

Most previously open scope questions now have direction. Remaining details are:

- **Voting details and shared-input authority:** eligible voters, abstention/membership effects, vote/threshold changes during voting and who confirms shared planning inputs. A leader-configured approval count, OK button/progress bar and explicit leader finalization are already decided.
- **Setup and selective sharing:** review the proposed short `/setup` screen, visibility controls and how users later revise sharing choices. Personal inputs remain owner-controlled; sharing is limited to trip participants.
- **Input-update interpretation:** the latest “update the input” reply is interpreted as updating planning inputs when membership changes; clarify if the intended reference was instead to slash-command naming or another input operation. Personal-input ownership is unchanged.
- **Request lifecycle:** exact slash commands, response streaming, cancellation/publication races and how retries avoid duplicate or stale shared results.
- **Account details:** guest-access scope, account linking and credential-management behavior within the approved Google/email/password access scope.
- **Management permissions and effects:** exact deputy powers, role appointment/revocation, remaining operation permissions, leadership-transfer acceptance, invitation expiry, and deletion retention/direct-link behavior. Read-only archive, leader-controlled removal from everyone's list, leader-and-deputy rename (UC-11) and leader-only archive (UC-12) are settled.
- **Group-message extras:** message edit/delete, replies and attachments are not approved merely by approving member system-request/cancel/retry behavior.
- **Inventory and traceability:** final detailed tasks, their sequential IDs, source mappings and any necessary updates to stories/requirements.
- **Diagram presentation:** how to organize the global overview and detailed diagrams so the complete inventory remains readable.

Current design discussion focuses on the **main app UI**. This does not by itself settle guest-access scope or remove inherited administration requirements from the report; administration screens are not being designed in this step.


## Resolved decisions for families A–G (2026-10-07)

The product owner resolved every open item in UC-01–UC-36. These supersede the matching "TBD" entries above; families H–L and UC-66/67 are out of scope.

| # | Topic | Decision | UCs |
|---|---|---|---|
| 1 | Deputy invites | Trưởng nhóm and Phó nhóm can invite, share a link and show a QR code | UC-14–16 |
| 2 | Deputy revokes | Phó nhóm can revoke invitations | UC-19 |
| 3 | Deputy removes members | Phó nhóm can remove members except other Phó nhóm and the Trưởng nhóm | UC-22 |
| 4 | Invitation expiry | One lifetime set by application-wide configuration | UC-14–16 |
| 5 | Invite links | Single-use: one person per link/QR invitation for now | UC-15–16 |
| 6 | Duplicate invite | Error: an invitation is still pending | UC-14 |
| 7 | Re-invite after decline | Allowed | UC-18 |
| 8 | Identity matching | Accounts are unique by email and username | UC-14, UC-17 |
| 9 | Revoking expired / records | Error "invitation expired" (dialog opened before expiry); revoked invitations are kept | UC-19 |
| 10 | Un-archive | Allowed; only the Trưởng nhóm who archived the trip | UC-12 |
| 11 | Deleted trip | Direct links stop working; physical retention is outside the use case | UC-13 |
| 12 | Leader leaving | Trưởng nhóm cannot leave; transfer leadership first | UC-21 |
| 13 | Leadership transfer | No acceptance by the recipient | UC-23 |
| 14 | Shared requirements | Trưởng nhóm and Phó nhóm commit by default (application configuration); other members' changes are proposals | UC-34–36 |
| 15 | Cancel vs completion | Event order wins: cancel first → cancelled; finished first → result still delivered | UC-30 |
| 16 | Cancel vs retry | A finished run still delivers its result | UC-31 |
| 17 | Email ↔ Google | Accounts with the same email are linked automatically | UC-01, UC-03 |
| 18 | Guests | UC-06: home page + one fixed sample itinerary only; UC-32: members only; UC-05 reset-link lifetime from configuration, no request limit currently | UC-05, UC-06, UC-32 |

Earlier the same day: rename = Trưởng nhóm and Phó nhóm (UC-11); archive = Trưởng nhóm only (UC-12).


## Use-case numbering (2026-10-07)

The report now uses 12 top-level use cases UC-01–UC-12 (former families A–L) and sub use cases `UC-xx-yyyy` (xx = top-level use case, yyyy = sequence). The detailed specification lives in Appendix A (`report/Sections/phu-luc-use-case.tex`); draft file names `docs/UML/draft/UC-NN.tex` keep their old numbers. Old IDs elsewhere in this folder map as follows:

| New | Name | Old IDs |
|---|---|---|
| UC-01 | Tài khoản và xác thực | UC-01 → UC-01-0001, UC-02 → UC-01-0002, UC-03 → UC-01-0003, UC-04 → UC-01-0004, UC-05 → UC-01-0005, UC-06 → UC-01-0006 |
| UC-02 | Hồ sơ sở thích dùng chung | UC-07 → UC-02-0001, UC-08 → UC-02-0002 |
| UC-03 | Quản lý chuyến đi | UC-09 → UC-03-0001, UC-10 → UC-03-0002, UC-11 → UC-03-0003, UC-12 → UC-03-0004, UC-13 → UC-03-0005 |
| UC-04 | Lời mời tham gia | UC-14 → UC-04-0001, UC-15 → UC-04-0002, UC-16 → UC-04-0003, UC-17 → UC-04-0004, UC-18 → UC-04-0005, UC-19 → UC-04-0006 |
| UC-05 | Thành viên và yêu cầu cá nhân | UC-20 → UC-05-0001, UC-21 → UC-05-0002, UC-22 → UC-05-0003, UC-23 → UC-05-0004, UC-24 → UC-05-0005, UC-25 → UC-05-0006 |
| UC-06 | Hội thoại và yêu cầu hệ thống riêng | UC-26 → UC-06-0001, UC-27 → UC-06-0002, UC-28 → UC-06-0003, UC-29 → UC-06-0004, UC-30 → UC-06-0005, UC-31 → UC-06-0006 |
| UC-07 | Khám phá và lựa chọn địa điểm | UC-32 → UC-07-0001, UC-33 → UC-07-0002, UC-34 → UC-07-0003, UC-35 → UC-07-0004, UC-36 → UC-07-0005 |
| UC-08 | Tạo phương án từ hội thoại | old family H (UC-37–41); described at overview level |
| UC-09 | So sánh và chốt lịch trình của nhóm | old families I, J (I/J overview section); described at overview level |
| UC-10 | Theo dõi và thực hiện chuyến đi | old family K (follow-up section); described at overview level |
| UC-11 | Điều chỉnh lịch trong chuyến đi | old family K (adjustment section); described at overview level |
| UC-12 | Quản trị dữ liệu địa điểm | old family L; described at overview level |
