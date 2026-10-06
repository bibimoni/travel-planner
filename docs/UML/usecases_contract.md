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
- Leave a trip, remove a participant, and transfer leadership.
- Rename, archive and delete a trip.

Detailed permissions, expiration policy, archive/delete effects and transfer acceptance behavior will be specified in the requirements-to-UML stage. Do not conflate leaving a shared trip with deleting it for everyone.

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
| **Gửi yêu cầu hệ thống / slash command** | Sends a private prompt to the system. The completed result is published to the trip's shared conversation. |
| **Hủy yêu cầu** | A member can cancel their own pending request. Cancellation must not finalize an itinerary or replace the current one. |
| **Thử lại yêu cầu** | A member can retry their own failed/canceled request. Retrying does not grant authority to change someone else's private requirements. |

- Any trip member can submit a system request, including asking for itinerary generation, and cancel/retry their own requests. Leadership is not required to generate alternatives.
- A system request can ask a question, explore places, clarify requirements or request an itinerary. It does not necessarily invoke the solver.
- Ordinary discussion is not silently committed as a planning requirement. Relevant shared conversation can inform an explicit request, but important interpreted inputs must be confirmed.
- Shared publication must not copy the private prompt or disclose private inputs. If clarification would reveal private information, keep it requester-only or in the input owner's private surface.
- Show progress, errors and clarification to the requester; publish a completed result rather than a public stream of private request activity. Detailed streaming and failure behavior remain to be specified.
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
- Group-facing results explain planning consequences without exposing another person's private budget, health limits or other private values.
- The system must not leak private inputs into shared responses or explanations.
- Transferring leadership changes authority, not ownership or visibility of personal requirements.
- Group approval cannot override a participant's private limits. A proposed change to those limits requires the owner's confirmation.

### Clarifying inputs versus approving a plan

These are different decisions:

1. **Personal-input confirmation:** “The system interpreted my budget or availability correctly.” Only the owner can confirm or change this input.
2. **Shared-input confirmation:** “These are the dates, destinations or mandatory places we are planning around.” The authority to confirm shared-input changes still needs to be specified.
3. **Itinerary approval:** “I agree to this concrete travel plan.” This is where the approved voting system applies.

Trip rules control how many participants must confirm. The approval mechanism is agreed; its detailed threshold and eligibility rules still need specification.

**Approved:** votes attach to a specific itinerary version. Satisfying the configured threshold allows the leader to finalize that version, provided required personal inputs are confirmed and the itinerary passes validation against current inputs. Finalization remains an explicit leader action; reaching the threshold does not finalize automatically.

An approval threshold does not make an invalid itinerary valid and must not override an individual's hard constraints. Material changes to an itinerary or its relevant inputs require review/reconfirmation rather than carrying old votes forward silently.

Still to define: threshold form (count, proportion or unanimity), eligible voters, the effect of abstention or membership changes, and shared-input approval authority. These details do not change the agreed separation between owner-confirmed personal inputs, shared planning inputs and version-specific itinerary votes.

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
- Account access, QR/link invitations, leadership transfer, archive/delete and request cancel/retry need coverage alongside the existing report's tasks.
- The live diagram distinguishes “Tạo nhóm” from “Tạo chuyến đi” and “Xác nhận tham gia nhóm” from “Xác nhận tham gia chuyến đi.” Align these with the single trip-workspace model unless independent groups are subsequently approved.

## 8. Numbering and agreed artifact sequence

Use a single increasing sequence: **UC-01, UC-02, UC-03, ...** across the final inventory. Do not use family-prefixed child IDs such as UC-02.01. Feature-family headings can organize the inventory without changing its IDs. Assign final IDs after agreeing on the inventory order, and keep them consistent across requirements, diagrams and the report.

The agreed work sequence is:

1. **Update this contract** with confirmed decisions and clearly labeled recommendations/open questions.
2. **Map requirements to UML:** identify actor roles, user tasks, permissions, outcomes and their relationships from the contract and report. Record traceability to user stories and functional requirements; do not invent an existing source requirement for a newly added capability.
3. **List the detailed decomposition** across all eight existing families plus missing capabilities. Review the list before treating the inventory as final.
4. **Update draw.io through MCP** using the agreed inventory and numbering. Diagram overview/detail organization remains a presentation decision; the full inventory must remain traceable.
5. **Update the report**, reconcile UC text and references, incorporate the draw.io diagrams and verify the LaTeX output.

No diagram or report changes are implied by a contract-only update. This contract records scope, not an already-approved final UC list.

## 9. Remaining decisions

Most previously open scope questions now have direction. Remaining details are:

- **Voting details and shared-input authority:** threshold calculation, eligible voters, abstention/membership changes and who confirms shared planning inputs. Version-specific voting followed by explicit leader finalization is already approved.
- **Input-update interpretation:** the latest “update the input” reply is interpreted as updating planning inputs when membership changes; clarify if the intended reference was instead to slash-command naming or another input operation. Personal-input ownership is unchanged.
- **Request lifecycle:** exact slash commands, response streaming, cancellation/publication races and how retries avoid duplicate or stale shared results.
- **Account details:** guest-access scope, account linking and credential-management behavior within the approved Google/email/password access scope.
- **Management permissions and effects:** who can perform each trip/membership operation, transfer acceptance, expiry policy, and archive/delete effects on shared records.
- **Group-message extras:** message edit/delete, replies and attachments are not approved merely by approving member system-request/cancel/retry behavior.
- **Inventory and traceability:** final detailed tasks, their sequential IDs, source mappings and any necessary updates to stories/requirements.
- **Diagram presentation:** how to organize the global overview and detailed diagrams so the complete inventory remains readable.

