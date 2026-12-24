# HarmoTrek — domain glossary

Terms settled in the 2026-10-20 use-case revamp. Vietnamese terms are canonical; English is a gloss. Rules for writing use cases are in [`docs/UML/usecases_contract.md`](docs/UML/usecases_contract.md).

## Spaces and groupings

**Chuyến đi** (trip)
The planning space, from the moment it is created until it ends. It owns the members' yêu cầu cá nhân, the phương án they kept, the đề xuất điều chỉnh and the sổ chi tiêu. States: *đang lên kế hoạch* → *chưa bắt đầu* (when the Trưởng nhóm chốt a phương án) → *đang diễn ra* (from the start date of its itinerary) → *đã kết thúc* (when the Trưởng nhóm ends it, which is allowed before it starts). Only the Trưởng nhóm archives a chuyến đi, and only once it has ended; open khoản nợ do not block archiving. Its nhóm and hội thoại become read-only with it. The phương án a chuyến đi was chốt from cannot be deleted.

**Nhóm** (group)
The people of one chuyến đi, with their roles. A nhóm is created together with its chuyến đi and never on its own; there is no standalone nhóm (dropped 2026-11-18). Each person in it is a Khách du lịch, Phó nhóm or Trưởng nhóm *within that nhóm*. People join by accepting a lời mời. To invite people again, a Phó nhóm or Trưởng nhóm picks any previous chuyến đi they took part in and chooses from everyone who was on it, friends or not; their roles there are not copied. Inviting by e-mail reaches any account; a display name only filters the inviter's bạn bè. There is no limit on the number of members. A lời mời is revoked per person and lasts 7 days, like the invitation link. Membership is counted per stint: each time a person joins is its own record, with its own role and join and leave times. Someone who leaves and is invited back starts a new stint, and the earlier one stays on record.
_Avoid_: "team", "party"; "nhóm độc lập", "nhóm nguồn".

**Hội thoại** (conversation)
The shared chat of a nhóm. Each nhóm has exactly one, created with it. Tin nhắn, bình chọn and yêu cầu hệ thống belong to the hội thoại.
_Avoid_: using it for the planning space; "chat" or "room".

**Rời và loại thành viên** (leaving and removal)
Leaving or being removed acts on the nhóm of one chuyến đi only. A Trưởng nhóm hands the role over before leaving; the last member ends and then archives the chuyến đi instead of leaving. When the Trưởng nhóm hands the role over, the two people swap roles. Members may leave at any time, and the Trưởng nhóm may remove anyone at any time, even with an unsettled balance or debt: their khoản chi, khoản góp and khoản nợ stay in the sổ chi tiêu and keep counting in the balances and debts. If the person was the Phó nhóm holding the quỹ nhóm, the Trưởng nhóm picks another Phó nhóm to hold it. If the person had declared yêu cầu cá nhân, what happens next depends on the chuyến đi. Before a phương án is chốt, the system tells the nhóm and suggests again from the remaining declarations; the older suggestions move to the lịch sử phương án đã gợi ý, marked *mất hiệu lực*. After that, the system re-evaluates the effective itinerary and reports to the Trưởng nhóm, who keeps it or asks for a đề xuất điều chỉnh that changes as little as possible.

## Plans

**Phương án lịch trình** (itinerary option)
A concrete plan of places, order and timings that the system proposed for a chuyến đi.

**Lịch sử phương án đã gợi ý** (suggestion history)
The phương án from earlier suggestions of a chuyến đi, shown collapsed below the latest ones. Nothing is overwritten by a new suggestion.

**Giữ phương án** (keep)
Saving a phương án into the chuyến đi so the members can see, compare and chốt it. Kept phương án are owned by whoever kept them.

**Lịch trình đang có hiệu lực** (effective itinerary)
The phương án a chuyến đi is following. An adjustment changes it only when the Trưởng nhóm applies it.

**Đề xuất điều chỉnh** (adjustment proposal)
A member's suggestion to change the effective itinerary. The Trưởng nhóm can also have the system draft one after a member leaves or is removed. It reaches the whole nhóm as a system message and does nothing until the Trưởng nhóm applies it.

**Chặng** (leg)
The travel between two consecutive stops of a phương án, made in one way: on foot, by motorbike or by car. Changing a chặng before a phương án is chốt makes a new phương án; during the trip it is a đề xuất điều chỉnh.

**Khung chuyến đi** (trip outline)
The frame of a long chuyến đi: which điểm đến in which order, how many days in each, how the nhóm travels between them, and which days are ngày nghỉ. The AI may draft it; it counts only once a member confirms it. The stops of each day are planned afterwards.
_Avoid_: "lịch trình" for the frame, which has no stops yet.

**Điểm đến** (destination)
A city a chuyến đi stays in, with its hotel and its days. A địa điểm is one place to visit inside it.

**Chặng liên tỉnh** (transfer)
The travel from one điểm đến of a khung to the next, by plane, train or coach. Its number, times and price are only what the nhóm typed in; until then it is a block with a typical length and no price. One a changed lịch trình no longer takes is marked "cần đổi hoặc hủy".
_Avoid_: "chặng" alone, which is between two stops.

**Ngày nghỉ** (rest day)
A day the nhóm keeps light on purpose: a late start and at most a couple of easy places near the hotel. A day that merely ended up empty is not one.

**Cảnh báo hành trình** (trip warning)
The system telling the nhóm that the lịch trình đang có hiệu lực may no longer work, with options. It changes nothing. A member can turn an option into a đề xuất điều chỉnh.
_Avoid_: "đề xuất" for the warning itself; only a member sends one.

## People and roles

**Khách du lịch** — a signed-in user. **Phó nhóm** — a Khách du lịch with delegated powers. **Trưởng nhóm** — the Phó nhóm with the final authority. Each role includes the powers of the one before it (Trưởng nhóm → Phó nhóm → Khách du lịch). Roles belong to a nhóm, not to the account.

**Bạn bè** (friends)
Two accounts that both agreed to be friends. It is not tied to any chuyến đi and grants no access to a chuyến đi the other person is not in; its use is picking people quickly when inviting. Each side can end it alone (**hủy kết bạn**); shared chuyến đi are unaffected. Only the owner sees their friend list.
_Avoid_: "follow", "contact".

**Lời mời kết bạn** (friend request)
One account asking another to become bạn bè. It is pending until the recipient accepts (they become bạn bè) or declines (the request disappears and the sender is not told). The sender may revoke it while pending. At most one pending request exists between two people, and none once they are bạn bè.

**Khách** — someone not signed in. Platform administration is split into two roles: **System Admin** — monitors errors, logs, metrics and traces (Sentry, Grafana); grants and revokes the admin roles (creates System Admins and Business Admins); locks and unlocks accounts; does not edit business data; **Business Admin** — manages shared place data, place proposals and published reference trips. Admin roles belong to the account, unlike group roles. The first System Admin account is seeded when the system is set up and always exists; every other admin is created by a System Admin, and the seeded account cannot be granted, revoked, locked or deleted through the app. Both use the same Next.js app. Grafana sits behind Gin API's role check (Nginx `auth_request`); Sentry is hosted (sentry.io) and access to it is managed by hand in the Sentry organisation. **Người được mời** and **Thành viên** are roles seen in prose, not separate actors.

## Interacting with the system

**Yêu cầu hệ thống** (system request)
A question or task a member gives the system from inside a hội thoại; the system's AI assistant answers it. It is private by default: a slash command or "chỉ mình bạn thấy", seen only by the sender. A message starting with **@HarmoTrek** makes it public: the whole nhóm sees the question and the answer. The system may reply to the sender only, or post a message to the whole hội thoại. A result posted to everyone does not copy the private request. Each request ends **hoàn tất**, **đã hủy** or **lỗi**; retrying starts a new run on the same text.
_Avoid_: "chat with AI agent", "AI chat", "bot" for the request itself.

**Yêu cầu cá nhân** (personal requirements)
What one member needs from a chuyến đi: dates, budget, limits, chosen places. Private unless the member shares a field.

**Tình trạng** (current condition)
A member's physical or comfort state for one chuyến đi, in their own words: a sore knee, poor heat tolerance, a wheelchair. It belongs to that chuyến đi only and never falls back to the member's sở thích, because a sprained ankle is not a preference.
_Avoid_: "sở thích", "giới hạn cá nhân" for it.

**Sở thích** (preferences)
What a user lastingly likes and dislikes, set after registering and editable in settings. A chuyến đi's yêu cầu cá nhân overrides it for that chuyến đi.

**Tham số gợi ý** (suggestion parameters)
Everything one gợi ý phương án is solved with: days, dates, budget, number of phương án, required and preferred places, and each member's tình trạng and sở thích, each with where it came from. The sender confirms or edits them before solving unless they turned confirmation off.

**Bình chọn** (poll)
A question put to the members of a hội thoại on any topic. It is advisory: the Trưởng nhóm decides. Once created it cannot be edited; members can only add options. Only its creator closes it; the system closes it at the set time, or when the creator leaves or is removed.

**Tham chiếu** (reference)
A mention inside a message of a person (`@`), a phương án (`!`) or a place (`#`).

**Liên kết tài khoản** (account linking)
Connecting a Google identity to a password account so either signs in to the same account. Accounts are unique by e-mail. Registering with a password creates the account only after the e-mail is verified; for an e-mail that already has a Google-only account, the password is attached only after that verification.

**Tin nhắn** (message)
Text a member posts to a hội thoại, optionally replying to an earlier message or carrying attached files. Only its author can delete it; nobody else can, including a Phó nhóm or Trưởng nhóm. A message cannot be edited after it is sent. A reply stays when its original is deleted, and the quote reads "Tin nhắn đã bị xóa".

**Thông báo** (notification)
Sent by the system by e-mail or inside the app. Users read them; users never send them.

## Places and community

**Địa điểm** (place, POI) — a location the system knows. **Đề xuất địa điểm** — a user's proposal of a new one, reviewed by a Business Admin.

**Chuyến đi tham khảo** (reference trip)
The itinerary of a chuyến đi, in any state (not started, running or ended), that any member of that chuyến đi has published, whatever their role in its nhóm. It is a snapshot taken at publication; later changes to the trip do not update it. Only places, order and timings are published; never members, messages or private requirements. Its author can unpublish it later, even after leaving the chuyến đi's nhóm. Starting a hội thoại from it creates a kept phương án with those places, order and timings, owned by the person who started it.

## Group expenses

**Sổ chi tiêu** (expense ledger)
The shared record of a chuyến đi's money: every khoản chi, the quỹ nhóm and the khoản nợ. Members can add to it from planning until the chuyến đi is archived.

**Khoản chi** (expense)
An amount in VND spent for the group: who paid (one or more members, or the quỹ nhóm), who shares it, and how it is split: equally, by exact amount, by share count or by item. It may carry receipt photos and a place. Its shares always add up to its amount.
_Avoid_: "hóa đơn" for the expense itself; a hóa đơn is the receipt attached to it.

**Quỹ nhóm** (group fund)
Money members pay in advance into the real bank account of one Phó nhóm, chosen by the Trưởng nhóm. Holding the quỹ is a duty of a Phó nhóm, not a separate role; a chuyến đi without a Phó nhóm appoints one before it sets up a quỹ, and a holder who stops being a Phó nhóm is replaced by another. HarmoTrek only keeps the ledger; it never holds or moves money. The balance follows the amounts the Phó nhóm holding the quỹ enters as received.
_Avoid_: "ví" (wallet), which implies the app holds the money.

**Tài khoản nhận tiền** (payout account)
A member's bank, account number and account holder name, used only to build VietQR codes for people who owe that member.

**Khoản nợ** (debt)
Who pays whom and how much. The system derives the khoản nợ from the members' net balances and recomputes them whenever the sổ changes; nobody presses a button to create them. Net balances count only khoản chi and khoản góp, so paying a debt does not change it.
_Avoid_: "quyết toán" (settlement) as a step. It was dropped on 2026-11-20: there is no Trưởng nhóm action that closes or locks the sổ.

**Xác nhận đã nhận tiền** (receipt confirmation)
The receiver telling the nhóm that a transfer has arrived. For a khoản nợ it is only a notice: the debt gets the label "đã báo nhận tiền" and its amount stays the same; the receiver checks the amount in their own bank app. For a khoản góp, the Phó nhóm holding the quỹ enters the amount received and it is added to the quỹ nhóm.
_Avoid_: "tất toán", "chờ xác nhận".

## Out of scope for this revision

**Billing** and connecting a payment method (former UC-02-0004, external provider Link) were removed from scope. The sổ chi tiêu only records money moved outside the app. Automatic matching of bank transactions and foreign currencies are not supported.
