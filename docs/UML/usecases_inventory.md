# Use-case inventory — HarmoTrek revamp, draft for review

This replaces the earlier 67-task inventory. It follows [the contract](usecases_contract.md) and uses the terms in [`CONTEXT.md`](../../CONTEXT.md). It is a proposal until you approve it; IDs are provisional until then.

**82 use cases in 11 families.** The count is a result, not a quota. Tính tiền (expense tracking and splitting) was deferred in the first revamp and is now family UC-11.

## Reading the tables

- **Actors:** Khách (not signed in), Khách du lịch (signed in), Phó nhóm and Trưởng nhóm (each also covered by its child by generalization), and three admin roles: Quản trị viên, Quản trị hệ thống, Siêu quản trị viên. Secondary actors (Google, Sentry) are named after the semicolon in the Actor column.
- **Actor generalization:** Trưởng nhóm → Phó nhóm → Khách du lịch (child → parent). A role applies within the nhóm or hội thoại concerned. Siêu quản trị viên → Quản trị viên: the super admin can do every Quản trị viên use case (UC-10-0001–UC-10-0004); admin roles belong to the account.
- **Relationships:** `inc` = «include», `ext` = «extend», `gen` = generalization. **GYC** = *Gửi yêu cầu đến hệ thống* (UC-05-0007).
- **Source:** the FR codes cited in the specification's Special Requirement row and the US keys of its Related User Stories row (2026-10-24).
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

Dropped: exploring the app before signing in (FR-05, US-29). Registering or signing in from an invitation is a flow inside UC-04-0003, not a use case. Password-recovery e-mail is a system step.

**Account linking policy (assumed, to confirm):** registering or signing in with Google using an e-mail that already has an account links to it automatically (kept from the earlier decision). UC-01-0006 links Google to a signed-in password account; UC-01-0007 unlinks it. Unlinking is refused if it would leave no way to sign in (no password set); UC-01-0008 sets or changes the password. Registering with an e-mail that already has a Google-only account adds a password only after the e-mail is verified (FR-01). Linking a Google account whose e-mail belongs to a different account is refused.

## UC-02 Hồ sơ (U)

| ID | Use case | Actor | Relations | Source |
| --- | --- | --- | --- | --- |
| UC-02-0001 | Thiết lập hồ sơ sở thích ban đầu | Khách du lịch |  | FR-07, US-01 |
| UC-02-0002 | Chỉnh sửa thông tin cá nhân | Khách du lịch |  | FR-53, US-60 |
| UC-02-0003 | Cập nhật hồ sơ sở thích dùng chung | Khách du lịch |  | FR-08, US-30 |

UC-02-0002 changes basic information (name, phone number). UC-02-0004 (payment setup through Link) was removed together with FR-54.

## UC-03 Nhóm (U)

Every use case here acts on a nhóm, whether it is a standalone nhóm or the nhóm of a hội thoại. Each specification names the target and what differs.

| ID | Use case | Actor | Relations | Source |
| --- | --- | --- | --- | --- |
| UC-03-0001 | Tạo nhóm | Khách du lịch (becomes Trưởng nhóm) |  | FR-42, US-49 |
| UC-03-0002 | Chỉnh sửa thông tin nhóm | Phó nhóm |  | FR-34, FR-43, US-50, US-33 |
| UC-03-0003 | Xem thành viên | Khách du lịch |  | FR-13, US-36 |
| UC-03-0004 | Rời nhóm | Khách du lịch |  | FR-14, FR-41, US-37 |
| UC-03-0005 | Loại thành viên khỏi nhóm | Phó nhóm |  | FR-40, US-38 |
| UC-03-0006 | Chuyển vai trò | Trưởng nhóm |  | FR-41, US-39 |
| UC-03-0007 | Lưu trữ nhóm | Trưởng nhóm |  | FR-35, FR-45, US-53, US-34 |

UC-03-0002 is also how the Trưởng nhóm or a Phó nhóm changes a hội thoại's metadata (FR-34, FR-43). Rules: a Trưởng nhóm must transfer leadership before leaving; a Phó nhóm can remove members except another Phó nhóm and the Trưởng nhóm.

## UC-04 Lời mời (U)

Each use case works for both targets (nhóm and hội thoại). The invitation lifetime comes from system configuration.

| ID | Use case | Actor | Relations | Source |
| --- | --- | --- | --- | --- |
| UC-04-0001 | Mời người dùng | Phó nhóm | ext → UC-05-0002 | FR-38, FR-44, US-04, US-51 |
| UC-04-0002 | Chia sẻ liên kết mời | Phó nhóm |  | FR-25, FR-38, US-04 |
| UC-04-0003 | Xác nhận lời mời | Khách du lịch |  | FR-11, FR-12, US-52, US-54, US-55 |
| UC-04-0004 | Thu hồi lời mời | Phó nhóm |  | FR-39, US-57 |

- **UC-04-0001** picks people from a nhóm (untick anyone not wanted) or by search. Exceptions: invitation invalid or expired; an invitation to the same person and target already pending.
- **UC-04-0002** covers the link and the QR code, which differ only in presentation. Exception: invitation invalid or expired.
- **UC-04-0003** lets the invitee accept or decline. A guest registers or signs in first and then returns. Exceptions: expired or revoked; already a member. On acceptance the person is added as a member of the hội thoại or nhóm.
- **UC-04-0004** exception: the invitation was already accepted or has expired.

## UC-05 Hội thoại (T: requests, polls, notifications; U: the rest)

| ID | Use case | Actor | Relations | Source |
| --- | --- | --- | --- | --- |
| UC-05-0001 | Bắt đầu hội thoại nhanh | Khách du lịch (becomes Trưởng nhóm) |  | FR-09, US-62 |
| UC-05-0002 | Tạo hội thoại | Khách du lịch (becomes Trưởng nhóm) |  | FR-09, FR-42, US-31 |
| UC-05-0003 | Xem và mở lại hội thoại | Khách du lịch |  | FR-10, US-32 |
| UC-05-0004 | Gửi tin nhắn cho hội thoại | Khách du lịch |  | FR-17, US-41 |
| UC-05-0005 | Tham chiếu đối tượng trong tin nhắn | Khách du lịch | ext → UC-05-0004 | FR-17, US-63 |
| UC-05-0006 | Đọc lịch sử hội thoại | Khách du lịch |  | FR-18, US-42, US-64 |
| UC-05-0007 | Gửi yêu cầu đến hệ thống | Khách du lịch |  | FR-19, US-03, US-07, US-43, US-44, US-45 |
| UC-05-0008 | Khai báo yêu cầu cá nhân | Khách du lịch | inc → UC-05-0007 | FR-13, FR-15, FR-19, US-02, US-05, US-40 |
| UC-05-0009 | Cập nhật yêu cầu cá nhân | Khách du lịch | inc → UC-05-0007 | FR-13, FR-16, FR-19, US-02, US-05, US-09, US-40 |
| UC-05-0010 | Xem trạng thái khai báo của thành viên | Khách du lịch |  | FR-13, FR-64, US-36 |
| UC-05-0011 | Tạo bình chọn | Khách du lịch | inc → UC-05-0007 | FR-17, FR-19, FR-59, FR-62, US-71, US-74 |
| UC-05-0012 | Bỏ phiếu | Khách du lịch |  | FR-60, FR-62, US-72 |
| UC-05-0013 | Đóng bình chọn | Phó nhóm; Khách du lịch |  | FR-61, FR-62, US-73, US-74 |
| UC-05-0014 | Xem thông báo trong ứng dụng | Khách du lịch |  | FR-63, US-75 |
| UC-05-0015 | Chỉnh sửa tin nhắn | Khách du lịch |  | FR-18, FR-55, US-65, US-66 |
| UC-05-0016 | Xóa tin nhắn | Khách du lịch |  | FR-17, FR-18, FR-56, US-67, US-68 |
| UC-05-0017 | Trả lời tin nhắn | Khách du lịch | ext → UC-05-0004 | FR-57, US-69 |
| UC-05-0018 | Đính kèm tệp vào tin nhắn | Khách du lịch | ext → UC-05-0004 | FR-58, US-70 |

- **UC-05-0001:** typing in the search bar starts a hội thoại straight away; metadata and invitations come later. **UC-05-0002:** a form with metadata and an optional invitation step.
- **UC-05-0007** is private ("chỉ mình bạn thấy"). Cancel and retry are flows inside it. The system may reply only to the sender or post a message to everyone.
- **Polls** are advisory and on any topic; a poll may reference a person, phương án or place (UC-05-0005). The creator or a Phó nhóm closes it, and the result is posted to everyone. The Trưởng nhóm still decides.
- **Declaration status** values belong to the application layer; the use cases do not define them.
- **Message extras (assumed, to confirm):**
  - **UC-05-0015:** only the author edits their own group message; the message is marked "đã chỉnh sửa". There is no time limit unless configured.
  - **UC-05-0016:** only the author deletes their own message; nobody else, including a Phó nhóm or Trưởng nhóm, can delete it. A placeholder "tin nhắn đã bị xóa" stays in the history.
  - **UC-05-0017:** a reply quotes the original message and notifies its author. Replying to a deleted message is refused.
  - **UC-05-0018:** images and files up to a size and type limit set by system configuration, visible to all members. Exceptions: file too large; type not allowed.
  - Messages written by the system and private yêu cầu hệ thống cannot be edited or deleted by members.
- Archiving, leaving and role changes of a hội thoại are UC-03-0004 … UC-03-0007.

## UC-06 Địa điểm (U)

| ID | Use case | Actor | Relations | Source |
| --- | --- | --- | --- | --- |
| UC-06-0001 | Xem gợi ý địa điểm | Khách du lịch | inc → UC-05-0007 | FR-19, FR-20, US-23 |
| UC-06-0002 | Xem chi tiết địa điểm | Khách du lịch |  | FR-21, US-20 |
| UC-06-0003 | Chọn địa điểm cho hội thoại | Khách du lịch | inc → UC-05-0007 | FR-15, FR-22, FR-24, US-56, US-47 |
| UC-06-0004 | Bỏ địa điểm đã chọn | Khách du lịch | inc → UC-05-0007 | FR-16, FR-23, US-46 |

UC-06-0003 includes setting ưu tiên or bắt buộc and changing it. A chosen place is part of the member's own yêu cầu cá nhân, so there is no propose-versus-commit split.

## UC-07 Phương án lịch trình (T)

| ID | Use case | Actor | Relations | Source |
| --- | --- | --- | --- | --- |
| UC-07-0001 | Yêu cầu gợi ý phương án | Khách du lịch | inc → UC-05-0007 | FR-19, FR-26, US-08, US-10, US-11 |
| UC-07-0002 | Giữ phương án | Khách du lịch |  | FR-19, FR-27, US-12 |
| UC-07-0003 | Xóa phương án đã giữ | Khách du lịch; Phó nhóm |  | FR-65, US-77, US-78 |
| UC-07-0004 | Xem chi tiết phương án | Khách du lịch |  | FR-27, US-12 |
| UC-07-0005 | So sánh hai phương án | Khách du lịch |  | FR-27, US-12 |
| UC-07-0006 | Bắt đầu chuyến đi từ phương án | Trưởng nhóm |  | FR-26, FR-37, FR-66, US-79 |

- **UC-07-0001** shows the current parameters first. After a phương án is kept, the system posts a message such as "một phương án từ @… đã được lưu".
- **UC-07-0003:** a member removes only their own; a Phó nhóm or Trưởng nhóm removes any.
- **UC-07-0004 / 0005:** a day-by-day view with a map; the comparison is side by side and needs a clear visualization.
- Dropped: draft phương án (FR-46), combining phương án (FR-28), version voting and approval count (FR-29, FR-47), version history and restore (FR-49).

## UC-08 Chuyến đi (T)

| ID | Use case | Actor | Relations | Source |
| --- | --- | --- | --- | --- |
| UC-08-0001 | Theo dõi tiến độ chuyến đi | Khách du lịch |  | FR-30, FR-67, US-15, US-16, US-19 |
| UC-08-0002 | Cấu hình theo dõi chuyến đi | Khách du lịch |  | FR-67, US-80 |
| UC-08-0003 | Gửi đề xuất điều chỉnh | Khách du lịch | inc → UC-05-0007 | FR-19, FR-33, US-17 |
| UC-08-0004 | Áp dụng đề xuất điều chỉnh | Trưởng nhóm |  | FR-48, US-17 |
| UC-08-0005 | Xuất và chia sẻ lịch trình | Khách du lịch |  | FR-31, US-14 |
| UC-08-0006 | Kết thúc chuyến đi | Trưởng nhóm |  | FR-37, US-48 |

- **UC-08-0001** uses time and the device's GPS. When the member is not at the event, the system offers to suggest something else, which leads into UC-05-0007. Event-time reminders are sent by the system and are not a use case.
- **UC-08-0002** is personal: GPS on or off, whether suggestions are shown, reminder lead time, acceptable radius, and the permission prompt. Location is never shared with others unless the user explicitly allows it.
- **UC-08-0003:** the proposal is posted to the whole nhóm as a system message with a button the Trưởng nhóm uses to open it in the chat and apply it (UC-08-0004).
- **UC-08-0006:** the Trưởng nhóm ends the chuyến đi directly and members are notified. The old two-step member confirmation is dropped.

## UC-09 Khám phá cộng đồng (new family, U)

| ID | Use case | Actor | Relations | Source |
| --- | --- | --- | --- | --- |
| UC-09-0001 | Đề xuất địa điểm mới | Khách du lịch |  | FR-71, US-81 |
| UC-09-0002 | Đăng chuyến đi tham khảo | Trưởng nhóm |  | FR-68, US-82 |
| UC-09-0003 | Gỡ chuyến đi tham khảo của mình | Khách du lịch |  | FR-69, US-83 |
| UC-09-0004 | Xem chuyến đi tham khảo | Khách du lịch |  | FR-68, US-84 |
| UC-09-0005 | Bắt đầu hội thoại từ chuyến đi tham khảo | Khách du lịch |  | FR-70, US-85 |

Only the itinerary (places, order, timings) is published. There is no pre-moderation; administrators can remove violations (UC-10-0004).

## UC-10 Quản trị (T)

| ID | Use case | Actor | Relations | Source |
| --- | --- | --- | --- | --- |
| UC-10-0001 | Rà soát dữ liệu địa điểm | Quản trị viên |  | FR-50, US-22, US-86, US-88 |
| UC-10-0002 | Cập nhật dữ liệu địa điểm | Quản trị viên |  | FR-50, FR-73, US-22, US-87 |
| UC-10-0003 | Duyệt đề xuất địa điểm | Quản trị viên |  | FR-71, FR-72, US-89 |
| UC-10-0004 | Gỡ chuyến đi tham khảo vi phạm | Quản trị viên |  | FR-68, FR-74, US-90 |
| UC-10-0005 | Theo dõi lỗi của hệ thống | Quản trị hệ thống; Sentry |  | FR-86, FR-88, US-91 |
| UC-10-0006 | Theo dõi log, số đo và trace của hệ thống | Quản trị hệ thống |  | FR-87, US-92 |
| UC-10-0007 | Cấp và thu hồi vai trò quản trị | Siêu quản trị viên |  | FR-88, US-93 |
| UC-10-0008 | Khóa và mở khóa tài khoản | Siêu quản trị viên |  | FR-92, NFR-21, US-108 |

Every change in UC-10-0002 records source, time, editor and reason; the change log is part of this flow.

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
| UC-11-0011 | Quyết toán chi tiêu | Trưởng nhóm |  | FR-14, FR-83, US-104 |
| UC-11-0012 | Thanh toán khoản nợ bằng VietQR | Khách du lịch |  | FR-84, US-105 |
| UC-11-0013 | Xác nhận đã nhận tiền | Khách du lịch |  | FR-85, US-106 |

- **HarmoTrek never holds or moves money.** Every transfer goes between members' own bank accounts; the app records it, builds the VietQR code and keeps the ledger. Holding members' money would make the app a payment intermediary, which needs a licence.
- **Quỹ nhóm** is a ledger over the real account of one member, the người giữ quỹ. Contributions (UC-11-0003) and payments of debts (UC-11-0012) count only after the receiver confirms them (UC-11-0013), because the app cannot see bank transactions.
- **UC-11-0004** covers equal, exact-amount and share-based splits and a payer that is one or several members or the quỹ nhóm. Itemised splitting (UC-11-0005), receipt photos (UC-11-0006) and places (UC-11-0007) extend it. Reading amounts and items from a receipt photo is a system step inside UC-11-0006, confirmed by the user.
- **UC-11-0011** runs after the chuyến đi has ended. Each member's net balance is what they paid and contributed minus their shares; the người giữ quỹ also subtracts the fund balance they still hold. The system turns the balances into at most n − 1 transfers and the Trưởng nhóm closes the books, which locks every expense.
- **Roles:** the person who recorded an expense, or the Trưởng nhóm, can edit or delete it. The người giữ quỹ and the receiving member are Khách du lịch in prose, not actors.

## Out of scope for this PR

- **Automatic payment matching** (reading bank transactions through a provider) and **foreign currencies**. UC-11 works in VND and relies on the receiver's confirmation.
- **Group location sharing.** Location is private unless a user explicitly allows sharing; no sharing use case yet.
- **Notification channel preferences** and pre-moderation of reference trips.

## Open items

1. **Requirement tables** (settled): the FR, NFR and user-story tables now live in `report/Sections/he-thong-de-xuat.tex` and every use case cites existing keys.
2. **Stale documents:** `usecases_inventory.vi.md`, `requirements_to_uml.md` and `requirements_to_uml.vi.md` describe the old inventory and are left unchanged until this one is approved.
3. **Ownership:** UC-05 (requests, polls, notifications), UC-07, UC-08 and UC-10 come from families your teammates owned; ask them to review.
4. **Numbering** may change before approval, for example if UC-09 should merge into another family.

## Next steps

1. You review this inventory.
2. Then draw.io: one HarmoTrek page per family plus the UC tổng overview, in the unified UML style from the contract.
3. Then the report: Vietnamese specifications for the 82 use cases, with the requirement tables updated first.
