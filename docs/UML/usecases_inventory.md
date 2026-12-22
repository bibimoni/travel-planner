# Use-case inventory — HarmoTrek revamp, draft for review

This replaces the earlier 67-task inventory. It follows [the contract](usecases_contract.md) and uses the terms in [`CONTEXT.md`](../../CONTEXT.md). It is a proposal until you approve it; IDs are provisional until then.

**80 use cases in 11 families.** The count is a result, not a quota. Tính tiền (expense tracking and splitting) was deferred in the first revamp and is now family UC-11.

## Reading the tables

- **Actors:** Khách (not signed in), Khách du lịch (signed in), Phó nhóm and Trưởng nhóm (each also covered by its child by generalization), and two admin roles: Business Admin and System Admin. Secondary actors (Google, Sentry) are named after the semicolon in the Actor column.
- **Actor generalization:** Trưởng nhóm → Phó nhóm → Khách du lịch (child → parent). A group role applies within the nhóm concerned, which for a chuyến đi is its own nhóm. Business Admin and System Admin are disjoint children of an abstract ADMIN role that belongs to the account, not to a nhóm. The old Siêu quản trị viên and its generalization to Quản trị viên are dropped (decision 13 in `.scratch/harmotrek-trip-model/spec.md`).
- **Model (2026-11-15):** a chuyến đi is the planning space from the moment it is created (đang lên kế hoạch → chưa bắt đầu when the Trưởng nhóm chốt a phương án → đang diễn ra → đã kết thúc). A nhóm is never created on its own: it is created together with its chuyến đi, so each chuyến đi has exactly one nhóm and every nhóm has exactly one hội thoại (chat). The standalone nhóm was dropped on 2026-11-18. Yêu cầu cá nhân, phương án, đề xuất điều chỉnh and the sổ chi tiêu belong to the chuyến đi; tin nhắn, bình chọn and yêu cầu hệ thống belong to the hội thoại. Planning works from the chuyến đi screen without chatting; slash commands in the chat are shortcuts to the same records.
- **Relationships:** `inc` = «include», `ext` = «extend», `gen` = generalization. **GYC** = *Gửi yêu cầu đến hệ thống* (UC-05-0007). No planning use case includes GYC any more; GYC is the AI channel in the chat.
- **Source:** the FR codes and US keys each use case traces to. The specification tables do not carry them.
- **Owner:** the family's original owner. **U** = you; **T** = a teammate, who should review it.

## UC-01 Tài khoản và xác thực (U)

| ID | Use case | Actor | Relations | Source |
| --- | --- | --- | --- | --- |
| UC-01-0001 | Đăng ký tài khoản | Khách |  | FR-01, US-24 |
| UC-01-0002 | Đăng nhập | Khách |  | FR-02, US-25 |
| UC-01-0003 | Đăng nhập bằng Google | Khách; Google | gen → UC-01-0002 | FR-02, FR-03, US-26 |
| UC-01-0004 | Quên mật khẩu | Khách | ext → UC-01-0002 | FR-04, US-28 |
| UC-01-0005 | Đăng xuất | Khách du lịch |  | FR-06, US-27 |
| UC-01-0006 | Liên kết tài khoản Google | Khách du lịch; Google |  | FR-89, US-58 |
| UC-01-0007 | Hủy liên kết tài khoản Google | Khách du lịch |  | FR-90, US-59 |
| UC-01-0008 | Đổi hoặc đặt mật khẩu | Khách du lịch |  | FR-91, US-107 |

**Terms:** the Điều khoản sử dụng and Chính sách quyền riêng tư are static pages. Agreeing is a step inside UC-01-0001 and the first Google sign-in (UC-01-0003), not a use case; UC-01-0002 adds a branch that asks again when the accepted version is older than the current one, and UC-01-0003 inherits it through `gen` (FR-01, FR-02, FR-03).

Dropped: exploring the app before signing in (FR-05, US-29). Registering or signing in from an invitation is a flow inside UC-04-0003, not a use case. Password-recovery e-mail is a system step.

**Account linking policy (assumed, to confirm):** registering or signing in with Google using an e-mail that already has an account links to it automatically (kept from the earlier decision). UC-01-0006 links Google to a signed-in password account; UC-01-0007 unlinks it. Unlinking is refused if it would leave no way to sign in (no password set); UC-01-0008 sets or changes the password. Registering with an e-mail that already has a Google-only account adds a password only after the e-mail is verified (FR-01). Linking a Google account whose e-mail belongs to a different account is refused.

## UC-02 Hồ sơ và bạn bè (U)

| ID | Use case | Actor | Relations | Source |
| --- | --- | --- | --- | --- |
| UC-02-0001 | Thiết lập hồ sơ sở thích ban đầu | Khách du lịch |  | FR-07, US-01 |
| UC-02-0002 | Chỉnh sửa thông tin cá nhân | Khách du lịch |  | FR-53, US-60 |
| UC-02-0003 | Cập nhật hồ sơ sở thích dùng chung | Khách du lịch |  | FR-08, US-30 |
| UC-02-0004 | Gửi lời mời kết bạn | Khách du lịch |  | FR-100 |
| UC-02-0005 | Phản hồi lời mời kết bạn | Khách du lịch |  | FR-101 |
| UC-02-0006 | Hủy kết bạn | Khách du lịch |  | FR-102 |
| UC-02-0007 | Xem danh sách bạn bè | Khách du lịch |  | FR-103 |
| UC-02-0008 | Thu hồi lời mời kết bạn | Khách du lịch |  | FR-102 |

UC-02-0002 changes basic information (display name, username, avatar, phone number). The old UC-02-0004 (payment setup through Link) was removed together with FR-54; the number now belongs to friends.
- **Friends (UC-02-0004…0008):** bạn bè is not tied to any chuyến đi and grants no access to one. A declined request is deleted and the sender is not told; either side can unfriend alone. The friend list is a quick source of recipients for UC-04-0001.

## UC-03 Nhóm (U)

Every use case here acts on the nhóm of a chuyến đi. There is no use case for creating a nhóm: the nhóm and its hội thoại are created with the chuyến đi (UC-05-0001, UC-05-0002, UC-09-0005). The old UC-03-0001 Tạo nhóm was dropped on 2026-11-18 and the family renumbered; its specification is archived in `report/Sections/luu-tru/phu-luc-use-case-nhom-doc-lap.tex`.

| ID | Use case | Actor | Relations | Source |
| --- | --- | --- | --- | --- |
| UC-03-0001 | Chỉnh sửa thông tin chuyến đi | Phó nhóm |  | FR-34, FR-93, US-50, US-33 |
| UC-03-0002 | Xem thành viên | Khách du lịch |  | FR-13, US-36 |
| UC-03-0003 | Rời nhóm | Khách du lịch |  | FR-14, FR-41, FR-104, US-37 |
| UC-03-0004 | Loại thành viên khỏi nhóm | Phó nhóm |  | FR-40, FR-104, US-38 |
| UC-03-0005 | Chuyển vai trò | Phó nhóm |  | FR-41, US-39 |
| UC-03-0006 | Lưu trữ chuyến đi | Trưởng nhóm |  | FR-35, US-53, US-34 |

UC-03-0001 is how the Trưởng nhóm or a Phó nhóm changes a chuyến đi's name, description, cover photo and dates (FR-34); the name must not be empty (FR-93). Rules: a Trưởng nhóm must transfer leadership before leaving, and the two people swap roles; a Phó nhóm can hand their own role to a plain member, with the same swap; a Phó nhóm can remove members except another Phó nhóm and the Trưởng nhóm. Leaving (UC-03-0003) only affects that chuyến đi. UC-03-0006 archives the chuyến đi (its nhóm and hội thoại become read-only with it) and needs the chuyến đi to have ended; open khoản nợ do not block it. When a member who declared yêu cầu cá nhân leaves or is removed, the system suggests again (before chốt) or re-evaluates the effective itinerary (after chốt): the Trưởng nhóm sees the new cost per person and how many members would have to change their khai báo if the itinerary is kept, each of those members is told privately what to change, and the Trưởng nhóm keeps it or asks for an adjustment proposal (FR-104).

## UC-04 Lời mời (U)

Each use case acts on a chuyến đi (its own nhóm). A lời mời and an invitation link last 7 days by default; the inviter can change that. There is no limit on the number of members. A lời mời is an entity: one invitation can go to several people, and accepting or declining belongs to each recipient.

| ID | Use case | Actor | Relations | Source |
| --- | --- | --- | --- | --- |
| UC-04-0001 | Mời người dùng | Phó nhóm | ext → UC-05-0002 | FR-38, US-04, US-51 |
| UC-04-0002 | Chia sẻ liên kết mời | Phó nhóm | ext → UC-04-0001 | FR-38, US-04 |
| UC-04-0003 | Xác nhận lời mời | Khách du lịch |  | FR-11, FR-12, US-52, US-54, US-55 |
| UC-04-0004 | Thu hồi lời mời | Phó nhóm |  | FR-39, US-57 |

- **UC-04-0001** searches any account by e-mail. Alternatives: pick from the friend list (filtered by display name), or pick a previous chuyến đi the inviter took part in and choose from everyone who was on it, friends or not. Only existing accounts can be invited; when nobody is found, the app suggests sharing the link. People who are members or have a pending invitation cannot be selected.
- **UC-04-0002** covers the link (basic flow) and the QR code of that link (alternative flow). Each nhóm has at most one active link; creating a new link revokes the old one. Exception: invitation invalid or expired.
- **UC-04-0003** lets each invitee accept or decline. A guest registers or signs in first and then returns. Exceptions: expired or revoked; already a member. On acceptance the person is added as a member of the nhóm (for a chuyến đi, its own nhóm).
- **UC-04-0004** revokes the invitation of one person who has not responded. The invitation link is unaffected. Exception: the person has just responded.

## UC-05 Hội thoại và chuyến đi (T: requests, polls, notifications; U: the rest)

| ID | Use case | Actor | Relations | Source |
| --- | --- | --- | --- | --- |
| UC-05-0001 | Tạo chuyến đi nhanh | Khách du lịch (becomes Trưởng nhóm) |  | FR-09, US-62 |
| UC-05-0002 | Tạo chuyến đi | Khách du lịch (becomes Trưởng nhóm) |  | FR-09, FR-38, FR-93, US-31 |
| UC-05-0003 | Truy cập chuyến đi | Khách du lịch |  | FR-10, US-32 |
| UC-05-0004 | Gửi tin nhắn cho hội thoại | Khách du lịch |  | FR-17, US-41 |
| UC-05-0005 | Tham chiếu đối tượng trong tin nhắn | Khách du lịch | ext → UC-05-0004 | FR-17, US-63 |
| UC-05-0006 | Đọc lịch sử hội thoại | Khách du lịch |  | FR-18, US-42, US-64 |
| UC-05-0007 | Gửi yêu cầu đến hệ thống | Khách du lịch |  | FR-19, US-03, US-07, US-43, US-44, US-45 |
| UC-05-0008 | Khai báo yêu cầu cá nhân | Khách du lịch |  | FR-13, FR-15, FR-19, US-02, US-05, US-40 |
| UC-05-0009 | Cập nhật yêu cầu cá nhân | Khách du lịch |  | FR-13, FR-16, FR-19, US-02, US-05, US-09, US-40 |
| UC-05-0010 | Xem trạng thái khai báo của thành viên | Khách du lịch | ext → UC-03-0002 | FR-13, FR-64, US-36 |
| UC-05-0011 | Tạo bình chọn | Khách du lịch |  | FR-19, FR-59, FR-62, US-71, US-74 |
| UC-05-0012 | Bỏ phiếu | Khách du lịch |  | FR-60, FR-62, US-72 |
| UC-05-0013 | Đóng bình chọn | Khách du lịch |  | FR-61, FR-96, FR-62, US-73, US-74 |
| UC-05-0014 | Xem thông báo trong ứng dụng | Khách du lịch |  | FR-63, US-75 |
| UC-05-0015 | Xóa tin nhắn | Khách du lịch |  | FR-17, FR-18, FR-56, US-67, US-68 |
| UC-05-0016 | Trả lời tin nhắn | Khách du lịch | ext → UC-05-0004 | FR-57, US-69 |
| UC-05-0017 | Đính kèm tệp vào tin nhắn | Khách du lịch | ext → UC-05-0004 | FR-58, US-70 |

- **Family scope:** UC-05-0001…0003 create and reopen a chuyến đi; the chat use cases (UC-05-0004…0007, 0011…0017) act on the hội thoại of a chuyến đi's nhóm; UC-05-0008…0010 act on a chuyến đi.
- **UC-05-0001:** typing a destination on the home page creates a chuyến đi named after it; names may repeat; metadata and invitations come later. **UC-05-0002:** a form with metadata and an optional step that invites friends or people from a previous chuyến đi. Whether these belong in UC-08 is open (Open items).
- **UC-05-0003:** the list includes ended chuyến đi (history, read-only: nhóm, hội thoại, sổ chi tiêu).
- **UC-05-0005:** typing `@`, `#` or `!` shows a suggestion list: `@` lists the members of the nhóm, `#` lists places, `!` lists phương án of the chuyến đi tied to the hội thoại . `@HarmoTrek` is not a reference; choosing it makes a public request (UC-05-0007).
- **UC-05-0007** is the AI channel in the chat, with free-form content (the chuyến đi, app features and the FAQ, which the AI reads through a tool, or anything else). Private ("chỉ mình bạn thấy") by default; the private result is saved for the sender. Typing `@HarmoTrek` makes it public: the whole nhóm sees the question and the system replies directly under it. A private result never replies to a message.  Cancel and retry are flows inside it.
- **UC-05-0008 / 0009** are done in the Khai báo tab of the chuyến đi; `/khai-bao` in the chat is a shortcut. **UC-05-0010** shows, per chuyến đi, chưa khai, nháp or đã xác nhận.
- **Polls** belong to the hội thoại of a chuyến đi. They are advisory and on any topic; they carry no references. A poll may allow multiple choices. Once created (opened to the nhóm) a poll cannot be edited: the question, existing options, the multiple-choice setting and the closing time stay as they are, and members can only add new options. A draft is still editable by its creator. Only the creator closes it; the system closes it at the set time or when the creator leaves or is removed. The result (people per option and total participants) is posted to everyone. The Trưởng nhóm still decides.
- **Message extras (assumed, to confirm):**
  - **UC-05-0015:** only the author deletes their own message; nobody else, including a Phó nhóm or Trưởng nhóm, can delete it. A placeholder "tin nhắn đã bị xóa" stays in the history.
  - **UC-05-0016:** a reply quotes the original message and notifies its author. A deleted message cannot be picked; a reply stays when its original is deleted later.
  - **UC-05-0017:** png, jpeg, webp, pdf, docx, xlsx, mp4 and mov files up to 25 MB each, visible to all members. Exceptions: file too large; format not allowed.
  - Messages written by the system and private yêu cầu hệ thống cannot be deleted by members. Sent messages cannot be edited.
- Leaving, removal and role changes act on the chuyến đi's nhóm (UC-03-0003 … UC-03-0005); archiving acts on the chuyến đi itself (UC-03-0006).

## UC-06 Địa điểm (U)

| ID | Use case | Actor | Relations | Source |
| --- | --- | --- | --- | --- |
| UC-06-0001 | Xem gợi ý địa điểm | Khách du lịch |  | FR-19, FR-20, US-23 |
| UC-06-0002 | Xem chi tiết địa điểm | Khách du lịch |  | FR-21, US-20 |
| UC-06-0003 | Chọn địa điểm cho chuyến đi | Khách du lịch |  | FR-15, FR-22, FR-24, US-56, US-47 |
| UC-06-0004 | Bỏ địa điểm đã chọn | Khách du lịch |  | FR-16, FR-23, US-46 |

UC-06-0003 includes setting ưu tiên or bắt buộc and changing it. A chosen place is part of the member's own yêu cầu cá nhân for the chuyến đi, so there is no propose-versus-commit split. UC-06-0001 stores the suggestion list in the result of the yêu cầu hệ thống. UC-06-0002 marks a whole place unverified (not per field); each field's source and update time come from the place's version history.

## UC-07 Phương án lịch trình (T)

| ID | Use case | Actor | Relations | Source |
| --- | --- | --- | --- | --- |
| UC-07-0001 | Yêu cầu gợi ý phương án | Khách du lịch |  | FR-19, FR-26, US-08, US-10, US-11 |
| UC-07-0002 | Giữ phương án | Khách du lịch |  | FR-19, FR-27, US-12 |
| UC-07-0003 | Xóa phương án đã giữ | Khách du lịch; Phó nhóm |  | FR-65, US-77, US-78 |
| UC-07-0004 | Xem chi tiết phương án | Khách du lịch |  | FR-27, US-12 |
| UC-07-0005 | So sánh hai phương án | Khách du lịch |  | FR-27, US-12 |
| UC-07-0006 | Chốt phương án | Trưởng nhóm |  | FR-26, FR-37, FR-66, US-79 |

- **UC-07-0001** is the "Gợi ý phương án" button on the chuyến đi screen; `/goi-y-phuong-an` in the chat is a shortcut. It shows the current parameters first; results appear in the Lịch trình tab, and a system message in the hội thoại is optional. After a phương án is kept (it belongs to the chuyến đi), the system posts a message such as "một phương án từ @… đã được lưu".
- **UC-07-0003:** a member removes only their own; a Phó nhóm or Trưởng nhóm removes any. Removal is soft: an old `!` reference shows "phương án không còn".
- **UC-07-0006:** the Trưởng nhóm chốt a kept phương án of that same chuyến đi; the chuyến đi moves from đang lên kế hoạch to chưa bắt đầu.
- **UC-07-0004 / 0005:** a day-by-day view with a map; the comparison is side by side and needs a clear visualization. The fit score is derived at display time.
- Dropped: draft phương án (FR-46), combining phương án (FR-28), version voting and approval count (FR-29, FR-47), version history and restore (FR-49).

## UC-08 Chuyến đi (T)

| ID | Use case | Actor | Relations | Source |
| --- | --- | --- | --- | --- |
| UC-08-0001 | Theo dõi tiến độ chuyến đi | Khách du lịch |  | FR-30, FR-67, US-15, US-16, US-19 |
| UC-08-0002 | Cấu hình theo dõi chuyến đi | Khách du lịch |  | FR-67, US-80 |
| UC-08-0003 | Gửi đề xuất điều chỉnh | Khách du lịch |  | FR-19, FR-33, US-17 |
| UC-08-0004 | Áp dụng đề xuất điều chỉnh | Trưởng nhóm |  | FR-48, US-17 |
| UC-08-0005 | Xuất và chia sẻ lịch trình | Khách du lịch |  | FR-31, US-14 |
| UC-08-0006 | Kết thúc chuyến đi | Trưởng nhóm |  | FR-37, US-48 |

- **UC-08-0001** uses time and the device's GPS. When the member is not at the event, the system offers to suggest something else through the chuyến đi screen or the chat. Event-time reminders are sent by the system and are not a use case.
- **UC-08-0002** is personal: GPS on or off, whether suggestions are shown, reminder lead time, acceptable radius, and the permission prompt. Location is never shared with others unless the user explicitly allows it.
- **UC-08-0003:** sent from the chuyến đi screen or the chat; the proposal is still posted to the whole nhóm as a system message with a button the Trưởng nhóm uses to open and apply it (UC-08-0004).
- **UC-08-0004:** there is no reject action; a proposal the Trưởng nhóm does not apply stays pending. The system marks pending proposals of the same chuyến đi as expired when another one is applied or when the chuyến đi ends; an expired proposal cannot be applied.
- **UC-08-0006:** the Trưởng nhóm ends the chuyến đi directly and members are notified. The chuyến đi moves to history; its nhóm, hội thoại and sổ chi tiêu stay readable. The old two-step member confirmation is dropped.

## UC-09 Khám phá cộng đồng (new family, U)

| ID | Use case | Actor | Relations | Source |
| --- | --- | --- | --- | --- |
| UC-09-0001 | Đề xuất địa điểm mới | Khách du lịch |  | FR-71, US-81 |
| UC-09-0002 | Đăng chuyến đi tham khảo | Khách du lịch |  | FR-68, US-82 |
| UC-09-0003 | Gỡ chuyến đi tham khảo của mình | Khách du lịch |  | FR-69, US-83 |
| UC-09-0004 | Xem chuyến đi tham khảo | Khách du lịch |  | FR-68, US-84 |
| UC-09-0005 | Tạo chuyến đi từ chuyến đi tham khảo | Khách du lịch |  | FR-70, US-85 |

Any member of the chuyến đi can publish it, whatever their role (changed 2026-11-20; it used to be Trưởng nhóm only). Only the itinerary (places, order, timings) and its tags are published. Only a chuyến đi that has an itinerary (any state but đang lên kế hoạch) can be published, and each chuyến đi has at most one public reference trip; UC-09-0004 filters by tag and place. There is no pre-moderation; a Business Admin can remove violations (UC-10-0004). UC-09-0005 creates a chuyến đi (own nhóm, hội thoại) with one kept phương án copied from the reference trip. UC-09-0001's form has name, map position, address, type, opening hours, cost, nguồn thông tin, notes and a required photo; the proposer sees their own proposals and statuses.

## UC-10 Quản trị (T)

| ID | Use case | Actor | Relations | Source |
| --- | --- | --- | --- | --- |
| UC-10-0001 | Rà soát dữ liệu địa điểm | Business Admin |  | FR-50, US-22, US-86, US-88 |
| UC-10-0002 | Cập nhật dữ liệu địa điểm | Business Admin |  | FR-50, FR-73, US-22, US-87 |
| UC-10-0003 | Duyệt đề xuất địa điểm | Business Admin |  | FR-71, FR-72, US-89 |
| UC-10-0004 | Gỡ chuyến đi tham khảo vi phạm | Business Admin |  | FR-68, FR-74, US-90 |
| UC-10-0005 | Theo dõi lỗi của hệ thống | System Admin; Sentry |  | FR-86, FR-88, US-91 |
| UC-10-0006 | Theo dõi log và số đo của hệ thống | System Admin |  | FR-87, US-92 |
| UC-10-0007 | Cấp và thu hồi vai trò quản trị | System Admin |  | FR-88, US-93 |
| UC-10-0008 | Khóa và mở khóa tài khoản | System Admin |  | FR-92, NFR-06, US-108 |

Every change in UC-10-0002 creates a version of the place recording source, time, editor and reason; the change log is part of this flow, and it includes changing the cover photo. Verification is per place, not per field: in UC-10-0001 marking a place verified creates a version, so the verifier and time are that version's editor and edit time. UC-10-0003 has three outcomes: approve and add to the map (the proposal photo becomes the cover photo, credited to the proposer), request more information, or reject; a reason is required for the last two, and proposals near an existing place are labelled "Có thể trùng". UC-10-0007 and UC-10-0008 are done by the System Admin; the first System Admin is seeded at setup.

## UC-11 Chi tiêu nhóm (new family, U)

| ID | Use case | Actor | Relations | Source |
| --- | --- | --- | --- | --- |
| UC-11-0001 | Khai báo tài khoản nhận tiền | Khách du lịch |  | FR-81, US-94 |
| UC-11-0002 | Thiết lập quỹ nhóm | Trưởng nhóm |  | FR-82, US-95 |
| UC-11-0003 | Góp tiền vào quỹ nhóm | Khách du lịch |  | FR-82, FR-84, US-96 |
| UC-11-0004 | Ghi khoản chi | Khách du lịch |  | FR-32, FR-75, FR-82, US-21, US-97 |
| UC-11-0005 | Chia khoản chi theo món | Khách du lịch | ext → UC-11-0004, ext → UC-11-0008 | FR-76, US-98 |
| UC-11-0006 | Đính kèm ảnh hóa đơn | Khách du lịch | ext → UC-11-0004, ext → UC-11-0008 | FR-77, US-99 |
| UC-11-0007 | Gắn địa điểm cho khoản chi | Khách du lịch | ext → UC-11-0004, ext → UC-11-0008 | FR-67, FR-78, US-100 |
| UC-11-0008 | Chỉnh sửa khoản chi | Khách du lịch |  | FR-79, US-101 |
| UC-11-0009 | Xóa khoản chi | Khách du lịch |  | FR-79, US-102 |
| UC-11-0010 | Xem sổ chi tiêu | Khách du lịch |  | FR-80, US-21, US-103 |
| UC-11-0011 | Thanh toán khoản nợ bằng VietQR | Khách du lịch |  | FR-84, US-105 |
| UC-11-0012 | Xác nhận đã nhận tiền | Khách du lịch |  | FR-85, US-106 |

- **HarmoTrek never holds or moves money.** Every transfer goes between members' own bank accounts; the app records it, builds the VietQR code and keeps the ledger. Holding members' money would make the app a payment intermediary, which needs a licence.
- **Quỹ nhóm** is a ledger over the real account of one Phó nhóm, chosen by the Trưởng nhóm (UC-11-0002). Its balance follows the amounts that Phó nhóm enters as received (UC-11-0012). Confirming a debt payment (UC-11-0012) only notifies the nhóm and labels the khoản nợ; the amount owed does not change.
- **UC-11-0004** covers equal, exact-amount and share-based splits and a payer that is one or several members or the quỹ nhóm. Itemised splitting (UC-11-0005), receipt photos (UC-11-0006) and places (UC-11-0007) extend it. Reading amounts and items from a receipt photo is a system step inside UC-11-0006, confirmed by the user.
- **Sổ chi tiêu** belongs to the chuyến đi, one to one.
- **No settlement step.** The old UC-11-0011 Quyết toán chi tiêu was dropped on 2026-11-20 and UC-11-0012/0013 renumbered to UC-11-0011/0012; its specification is archived in `report/Sections/luu-tru/phu-luc-use-case-quyet-toan.tex`. The system keeps every member's net balance (paid and contributed, minus shares; the Phó nhóm holding the quỹ also subtracts the fund balance they hold) and turns the balances into at most n − 1 khoản nợ, recomputed whenever the sổ changes (FR-83). Debts include people who have left the chuyến đi's nhóm (FR-14). Nobody settles or locks the sổ. Expenses stay editable until the chuyến đi is archived (UC-03-0006).
- **Roles:** the person who recorded an expense, or the Trưởng nhóm, can edit or delete it. The quỹ is held by a Phó nhóm; that is a duty, not a separate role or actor. The receiving member is a Khách du lịch in prose, not an actor.

## Out of scope for this PR

- **Automatic payment matching** (reading bank transactions through a provider) and **foreign currencies**. UC-11 works in VND and relies on the receiver's confirmation.
- **Group location sharing.** Location is private unless a user explicitly allows sharing; no sharing use case yet.
- **Notification channel preferences** and pre-moderation of reference trips.

## Open items

1. **Requirement tables** (settled): the FR, NFR and user-story tables now live in `report/Sections/he-thong-de-xuat.tex` and every use case cites existing keys.
2. **Stale documents:** `usecases_inventory.vi.md`, `requirements_to_uml.md` and `requirements_to_uml.vi.md` describe the old inventory and are left unchanged until this one is approved.
3. **Ownership:** UC-05 (requests, polls, notifications), UC-07, UC-08 and UC-10 come from families your teammates owned; ask them to review.
4. **Numbering** may change before approval, for example if UC-09 should merge into another family.
5. **Trip model (2026-11-15):** whether UC-05-0001…0003 (create and reopen a chuyến đi) stay in UC-05 or move to UC-08 Chuyến đi; whether the "Hội thoại" label in the UI navigation becomes "Chuyến đi".
6. **UC-10-0008** being done by the System Admin is an assumption waiting for confirmation (decision 13). The admin UI still says "Quản trị hệ thống gốc · Siêu quản trị viên" and must be aligned with the two roles.

## Next steps

1. You review this inventory.
2. Then draw.io: one HarmoTrek page per family plus the UC tổng overview, in the unified UML style from the contract.
3. Then the report: Vietnamese specifications for the 80 use cases, with the requirement tables updated first.
