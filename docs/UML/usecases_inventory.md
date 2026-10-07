# Detailed use-case inventory — draft for review

This is a proposed decomposition, not the approved final inventory or proof of implementation. It follows [the contract](usecases_contract.md) and [requirements → UML mapping](requirements_to_uml.md).

**67 detailed tasks** are listed below: **64 main-app tasks and 3 inherited administration tasks**. The current UI discussion focuses on the main app; the administration cases are retained for report coverage, not a request to design admin screens now. The count is not a quota. Sequential IDs are provisional until the order and inventory are reviewed. Family headings organize tasks, not additional use cases.

Deputy-management candidates are appended as UC-66/67 to keep this draft increasing without silently renumbering existing review references. Their placement can be revised when the inventory order is approved.

## Reading the tables

- **G:** user not signed in / guest.
- **K:** Khách du lịch (traveler).
- **I:** Người được mời (invitee).
- **M:** Thành viên (participant); this includes the leader/deputy acting as a participant.
- **L:** Trưởng nhóm (leader).
- **D:** Phó nhóm (deputy); exact delegated powers remain proposed.
- **A:** Quản trị viên (admin).
- **\*:** actor authority is proposed or not fully specified; do not translate this into unconditional diagram permissions yet.
- **TBD:** an unresolved policy, not a new actor.

`R-*` refers to the mapping document, which identifies the original US/FR/NFR sources and contract additions. For a solo trip, the creator occupies both participant and leader roles. Each task needs a detailed specification later; the completion column gives its boundary, not a complete scenario.

## A. Account access — missing from the original eight families

| ID | Detailed UC | Actor | Observable completion | Mapping |
| --- | --- | --- | --- | --- |
| UC-01 | Đăng ký tài khoản bằng email | G | Account is established; invitation context is preserved when applicable. | R-01 |
| UC-02 | Đăng nhập bằng email và mật khẩu | G | User is authenticated and returns to the intended entry point. | R-01 |
| UC-03 | Đăng nhập bằng Google | G | Google account access completes and returns to the intended entry point. | R-01 |
| UC-04 | Đăng xuất | K | Current application session ends; private trip access is no longer available through it. | R-01 |
| UC-05 | Khôi phục mật khẩu | G | Password-account owner can establish a new credential through a verified recovery flow. | R-01 |
| UC-06 | Khám phá ứng dụng trước khi đăng nhập | G | User explores permitted public content without receiving private trip access. Exact guest content TBD. | R-01 |

Google provider errors, invalid credentials and registration from an invitation are flow branches, not separate UCs. Linking accounts is not added here because its policy is unresolved.

## B. Reusable profile — old UC-01

| ID | Detailed UC | Actor | Observable completion | Mapping |
| --- | --- | --- | --- | --- |
| UC-07 | Thiết lập hồ sơ sở thích ban đầu | K | Reusable likes, dislikes and personal limits are saved, including allowed skipped questions. | R-02 |
| UC-08 | Cập nhật hồ sơ sở thích dùng chung | K | Owner's reusable profile is updated without silently changing already-confirmed trip inputs. | R-02, R-07 |

Reading existing profile values is part of updating them; this draft does not create a separate profile-view UC solely to increase the count.

## C. Trip workspace — old UC-02 plus newly confirmed operations

| ID | Detailed UC | Actor | Observable completion | Mapping |
| --- | --- | --- | --- | --- |
| UC-09 | Tạo chuyến đi | K | New workspace exists before any chat message or itinerary; creator becomes its leader. | R-03 |
| UC-10 | Xem và mở lại chuyến đi | K/M | User finds a trip they may access and resumes its workspace. | R-03 |
| UC-11 | Đổi tên chuyến đi | L, D | Name change by the leader or deputy is persisted. Rename authority settled 2026-10-07: leader and deputy. | R-04 |
| UC-12 | Lưu trữ chuyến đi | L | Trip leaves the active view but remains accessible read-only to its authorized participants. Archive authority settled 2026-10-07: leader only; un-archive still TBD. | R-04 |
| UC-13 | Xóa chuyến đi | L | Leader-controlled deletion removes the trip from everyone's trip list; physical retention/direct-link behavior remain TBD, not assumed permanent erasure. | R-04 |

No automatic first-message creation in this model. Leaving a trip is separate from deleting it for every participant. Unarchiving is not silently assumed to be approved by archive support.

## D. Invitations — old UC-02, expanded with QR

| ID | Detailed UC | Actor | Observable completion | Mapping |
| --- | --- | --- | --- | --- |
| UC-14 | Mời người dùng đã có tài khoản | L/D* | Invitation is issued to the selected account, not immediate membership. | R-05 |
| UC-15 | Tạo và chia sẻ liên kết mời | L/D* | A valid invitation link is available for sharing. | R-05 |
| UC-16 | Hiển thị và chia sẻ mã QR mời tham gia | L/D* | A scannable QR conveying an invitation is available; validity matches the invitation. | R-05 |
| UC-17 | Chấp nhận lời mời tham gia chuyến đi | I | After authentication and invitation checks, the person becomes a participant. | R-05, R-01 |
| UC-18 | Từ chối lời mời tham gia chuyến đi | I | Decline is recorded; the person is not included as a participant. | R-05 |
| UC-19 | Thu hồi lời mời | L/D* | A revoked invitation can no longer grant membership. | R-05 |

Link opening and QR scanning lead to the invitation-response flow. Registration/sign-in is conditional, not required again for every authenticated invitee. Expired/revoked invitations are exceptions. Invitation operator permissions and expiry details remain open.

## E. Participation and private-by-default trip inputs — old UC-02, expanded

| ID | Detailed UC | Actor | Observable completion | Mapping |
| --- | --- | --- | --- | --- |
| UC-20 | Xem thành viên và trạng thái khai báo | M/L/D* | User sees permitted membership/declaration status and owner-shared fields, not fields kept private. Deputy readiness-coordination powers remain proposed. | R-06, R-07 |
| UC-21 | Rời chuyến đi | M | Participation ends under the agreed policy; leader departure handling TBD. | R-06 |
| UC-22 | Loại thành viên khỏi chuyến đi | L* | Authorized removal completes; affected planning inputs are reviewed. | R-06 |
| UC-23 | Chuyển quyền Trưởng nhóm | L* | Leadership changes without transferring or exposing personal inputs. Acceptance policy TBD. | R-06, R-07 |
| UC-24 | Khai báo và xác nhận yêu cầu cá nhân cho chuyến đi | M | Through private `/setup` or its equivalent, owner reviews trip inputs and field-sharing choices; application code validates/saves after explicit confirmation. Exact review UI is proposed. | R-07 |
| UC-25 | Cập nhật yêu cầu cá nhân cho chuyến đi | M | Owner revises/confirms trip inputs and sharing choices without altering the reusable profile or silently replacing an itinerary; preload existing values to avoid repeated onboarding. Exact sharing-revision UI is proposed. | R-07 |

Personal-input confirmation stays with its owner. Sharing means visible to trip participants, not publicly accessible on the internet or editable by another participant. A group vote cannot increase someone else's budget or disregard their availability. `/setup` is an entry point, not another duplicate UC; deputy appointment/revocation candidates appear in M below. Membership-related input updates follow the qualified interpretation in the contract.

## F. Shared discussion and private system requests — previously under-specified

| ID | Detailed UC | Actor | Observable completion | Mapping |
| --- | --- | --- | --- | --- |
| UC-26 | Gửi tin nhắn cho nhóm chuyến đi | M | Message appears in the shared timeline without automatically changing requirements or running the solver. | R-08 |
| UC-27 | Đọc lịch sử hội thoại chuyến đi | M | Authorized user reads shared discussion/results and their own private request context, not other members' private prompts. | R-08, R-09 |
| UC-28 | Gửi yêu cầu riêng tới hệ thống | M | Own request is submitted; any completed public result is system-authored and names the requester without leaking private inputs. | R-09 |
| UC-29 | Trả lời câu hỏi làm rõ yêu cầu | M/input owner | Ambiguous or missing input is resolved by the person authorized to supply/confirm it. Private details remain private. | R-09, R-13 |
| UC-30 | Hủy yêu cầu đang xử lý | Requesting M | Cancellation outcome is reported privately; current itinerary is not silently changed. Publication-race policy TBD. | R-10 |
| UC-31 | Thử lại yêu cầu | Requesting M | Own failed/canceled request is resubmitted with visible private status; duplicate/stale-publication policy TBD. | R-10 |

Progress display is part of the request lifecycle, not another UC. Slash commands/buttons are entry points; they do not require separate duplicate UCs for each input mechanism. Editing/deleting messages, attachments and threaded replies remain unapproved extras.

## G. Place discovery and selection — old UC-03

| ID | Detailed UC | Actor | Observable completion | Mapping |
| --- | --- | --- | --- | --- |
| UC-32 | Duyệt và lọc địa điểm gợi ý | M | User sees ranked suggestions, reasons and sources; filtering/requesting another list are repeatable flow variations. Guest scope TBD. | R-11 |
| UC-33 | Xem chi tiết địa điểm | M | User inspects known location, hours, costs, suitability and data uncertainty. | R-11 |
| UC-34 | Thêm địa điểm vào yêu cầu chuyến đi | M* | Place is selected as preferred/mandatory under the shared-input policy; selection does not certify scheduling feasibility. | R-12 |
| UC-35 | Bỏ địa điểm khỏi danh sách đã chọn | M* | Selection is removed under the shared-input policy without silently editing the effective itinerary. | R-12 |
| UC-36 | Đổi mức ưu tiên hoặc bắt buộc của địa điểm | M* | Selection status changes under the shared-input policy and is reflected in subsequent planning inputs. | R-12 |

Selecting from suggestions or finding a place manually are entry variations. Adding a place before any trip exists must use the explicit trip-creation flow before committing it; do not retain the old UC-03's implicit-creation behavior without approval.

## H. Planning inputs, generation and diagnosis — old UC-04

| ID | Detailed UC | Actor | Observable completion | Mapping |
| --- | --- | --- | --- | --- |
| UC-37 | Xem và xác nhận yêu cầu chung đã diễn giải | Authorized confirmer TBD | Interpreted shared dates/destinations/requirements receive authorized confirmation, not assumed consent. | R-13 |
| UC-38 | Đề xuất và cập nhật yêu cầu chung của chuyến đi | M proposes; commit authority TBD | Proposed shared-input revision is recorded and committed only under the agreed authority policy. | R-13 |
| UC-39 | Yêu cầu tạo các phương án lịch trình | M | Confirmed inputs yield independently validated alternatives or an explicit failure/infeasibility result; no automatic finalization. | R-14, R-09 |
| UC-40 | Yêu cầu phương án nháp khi chưa đủ khai báo | L; wider authority TBD | Draft based on confirmed participants is clearly labeled with omitted participants and cannot bypass finalization prerequisites. | R-14 |
| UC-41 | Xem nguyên nhân không lập được lịch và cách điều chỉnh | M | User understands supported conflicts and proposed relaxations without exposing private inputs; owners must confirm private-limit changes. | R-14, R-13 |

Generating multiple regions/days or overnight legs is input variation within generation. LLM extraction, solver work and independent checking remain mandatory/internal steps where applicable, not external-actor UCs. Generic request/clarification UCs specify shared interaction behavior, not an extra message that must precede every generation request.

## I. Viewing, choosing and approving itineraries — old UC-05/06, expanded

| ID | Detailed UC | Actor | Observable completion | Mapping |
| --- | --- | --- | --- | --- |
| UC-42 | Xem phương án lịch trình trong hội thoại | M | User reads the inline plan summary/card in the shared conversation. | R-15 |
| UC-43 | Khám phá chi tiết lịch trình và bản đồ | M | User opens the dedicated page and inspects days, stops, timings and routes; includes pan/zoom/marker interactions. | R-15 |
| UC-44 | Lưu phương án để xem xét | M | An alternative is saved for later comparison without becoming the effective itinerary. | R-15 |
| UC-45 | So sánh các phương án lịch trình | M | Selected alternatives are compared on route/timing/cost and safe member-suitability information. | R-15 |
| UC-46 | Yêu cầu kết hợp các phương án | M | Selected portions become a new planning request, producing a newly checked alternative rather than an unchecked pasted plan. | R-15, R-14 |
| UC-47 | Thiết lập quy tắc xác nhận của chuyến đi | L | Leader configures the required approval count. Changing rules during voting and eligibility details remain TBD. | R-16 |
| UC-48 | Bình chọn xác nhận một phiên bản lịch trình | M | Eligible participant clicks OK on a proposed version; each participant counts at most once per version. Vote-change/decline details TBD. | R-16 |
| UC-49 | Xem trạng thái xác nhận lịch trình | M | Version's approval bar shows current/required count and approvals remaining, e.g. 2/3 and 1 more required; reaching the count does not finalize it. | R-16 |
| UC-50 | Chốt phiên bản lịch trình | L | With required inputs confirmed, votes sufficient and validation current, the selected version becomes the effective itinerary. | R-16, R-17 |

Inline viewing and dedicated exploration are separate user tasks. Gestures are detailed interaction steps inside UC-43. Finalization is explicit even after the vote threshold is met. Voting on a version must not be confused with confirming someone's private inputs.

## J. Following and executing the trip — old UC-06

| ID | Detailed UC | Actor | Observable completion | Mapping |
| --- | --- | --- | --- | --- |
| UC-51 | Theo dõi tiến độ và điểm tiếp theo | M | User sees current progress/early-late state and next stop; time/location updates and uncertain-signal confirmation are flow behavior. | R-18 |
| UC-52 | Mở hướng dẫn hoặc dịch vụ di chuyển cho chặng tiếp theo | M | Correct endpoints/mode are passed to available navigation or transport-service links. | R-18 |
| UC-53 | Xem thông tin liên hệ hoặc đặt dịch vụ của địa điểm | M | Available phone/official/booking links are accessible; missing data is stated. Booking execution is not added to scope. | R-18 |
| UC-54 | Xuất và chia sẻ lịch trình | M | Authorized user exports/shares the intended itinerary, including iCalendar where supported. External-link visibility policy TBD. | R-17 |
| UC-55 | Xem lịch trình ngoại tuyến | M | Previously available offline itinerary is readable with its saved version/status. | R-17 |
| UC-56 | Ghi khoản chi đã thanh toán | M | Expense is recorded against the trip for allocation under its agreed rules; no app-executed payment. | R-19 |
| UC-57 | Xem phần chi phí và đối chiếu dự toán | M | User sees permitted expense totals and their own allocation versus estimates. Private-input boundaries still apply. | R-19 |

Opening the detailed itinerary supports both preparation and execution; do not create a duplicate detail-view UC solely because the trip has started.

## K. Adjustments and history — old UC-07

| ID | Detailed UC | Actor | Observable completion | Mapping |
| --- | --- | --- | --- | --- |
| UC-58 | Đề xuất điều chỉnh lịch trình đang có hiệu lực | M | A requested adjustment is evaluated for the remaining trip; unchanged-stop versus changed-stop paths invoke checking/solving as appropriate. | R-20 |
| UC-59 | Xem khác biệt của phương án điều chỉnh | M/L | User can inspect exactly what changed relative to the effective version. | R-20 |
| UC-60 | Áp dụng phiên bản lịch trình điều chỉnh | L | Approved and validated replacement becomes effective; prior versions remain traceable. | R-20, R-16 |
| UC-61 | Xem lịch sử phiên bản và quyết định | M/L | User reads permitted prior versions, decisions and change attribution. | R-20 |
| UC-62 | Khôi phục một phiên bản lịch trình cũ | L | A selected old version is validated against current progress/inputs and follows approval policy before becoming effective again. | R-20, R-16 |

No automatic schedule replacement. Restoring a version is not a bypass around validation or current approval rules. Reusing historical votes after progress/input changes is not assumed.

## L. Place-data administration — old UC-08

| ID | Detailed UC | Actor | Observable completion | Mapping |
| --- | --- | --- | --- | --- |
| UC-63 | Rà soát dữ liệu địa điểm | A | Admin locates records by confidence/update status and inspects conflicting or missing fields. | R-21 |
| UC-64 | Cập nhật và xác minh dữ liệu địa điểm | A | Authorized sourced changes are recorded with reason, provenance and appropriate uncertainty; missing/invalid sources cannot masquerade as verified data. | R-21 |
| UC-65 | Xem nhật ký cập nhật dữ liệu địa điểm | A | Admin can inspect the source, editor, time and reason associated with place-data changes. | R-21 |

Source refresh and manual corrections are flow variations unless a distinct import workflow is later approved. Admin account management is mentioned broadly elsewhere in the report but is not specified by old UC-08 or the current detailed contract; it needs separate scope review rather than invented operations here.

## M. Deputy-role management — newly requested role

The deputy role is confirmed, but the following appointment/revocation tasks and detailed authority are draft proposals. Recommended powers are invitation management and member-readiness coordination, not leader finalization, voting-rule changes or access to unshared inputs.

| ID | Detailed UC | Actor | Observable completion | Mapping |
| --- | --- | --- | --- | --- |
| UC-66 | Bổ nhiệm Phó nhóm | L* | Selected participant receives the agreed deputy powers without ownership/access changes to anyone's private requirements. Assignment/acceptance details TBD. | R-22 |
| UC-67 | Thu hồi quyền Phó nhóm | L* | Deputy powers are removed while ordinary membership and personal-input ownership remain unchanged. Authority details TBD. | R-22 |

The deputy specializes the participant role, not the leader role. A deputy's supported invitation operations are marked D* above because the proposed permission set still needs approval.

## Coverage and review boundary

- Original old UC-01 → B; old UC-02 → C/D/E; old UC-03 → G; old UC-04 → H and reusable request interactions in F; old UC-05 → I; old UC-06 → J and itinerary viewing in I; old UC-07 → K; old UC-08 → L.
- Newly explicit account access → A; ordinary shared discussion and private request lifecycle → F; management, QR and configured voting expand existing families.
- Every local mapping requirement R-01 … R-22 has at least one task above. This is source/task coverage, not verification that all detailed scenarios are complete.
- NFR-03–NFR-08 (privacy/authorization), NFR-10 (preserve effective versions), NFR-11–NFR-13 (feedback/cancel), NFR-14 (mobile), NFR-15–NFR-16 (provenance/uncertainty) and NFR-17 (keyboard/non-color-only accessibility) apply across relevant specifications. They are acceptance requirements, not six extra UCs.
- Final diagram association/include/extend choices require reviewed flows; the inventory does not assign relationships merely from task ordering.
- Review task boundaries and starred permissions before changing the live diagram. Review the diagram presentation separately before exporting it into the report.

Next: user review of this inventory; then draw.io through MCP; then report specifications and diagram integration. The report and diagram have not been changed by this draft.
