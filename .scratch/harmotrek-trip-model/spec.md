# Mô hình chuyến đi mới: thay đổi use case

Status: needs-triage

Chốt trong buổi review EERD ngày 2026-11-13 đến 2026-11-15. File này chỉ ghi **nội dung sẽ sửa**; `docs/UML/usecases_inventory.md`, `CONTEXT.md` và báo cáo chưa được sửa. EERD (`eerd/dacn-eerd.drawio`) do người dùng tự vẽ lại.

## Quyết định đã chốt

1. **Mỗi chuyến đi có nhóm riêng và hội thoại riêng.** Chuyến đi tồn tại ngay từ lúc tạo. Trạng thái: đang lên kế hoạch → chưa bắt đầu (khi Trưởng nhóm chốt phương án) → đang diễn ra → đã kết thúc.
2. **Mọi nhóm có đúng một hội thoại** (1–1). Nhóm độc lập (ví dụ "Hội bạn Bách Khoa") vẫn giữ, dùng để mời nhanh.
3. **Tạo chuyến đi từ một nhóm** = tạo nhóm mới và hội thoại mới, rồi gửi lời mời cho những người được chọn từ nhóm nguồn. Vai trò không copy; người tạo là Trưởng nhóm. Rời chuyến đi không làm rời nhóm nguồn.
4. **Lời mời là một thực thể.** Một lời mời gửi được cho nhiều người; trạng thái chấp nhận/từ chối là của từng người nhận. Liên kết và mã QR dùng chung một token; mỗi nhóm có tối đa một liên kết đang hoạt động. Chỉ mời được tài khoản có sẵn.
5. **Lên kế hoạch không bắt buộc chat.** Cột phải của màn hình chuyến đi (Lịch trình, Bản đồ, Khai báo, Chi tiêu) và slash command trong chat ghi vào cùng một bản ghi. Yêu cầu hệ thống có thuộc tính nguồn ∈ {giao diện, hội thoại}.
6. **Dữ liệu gắn vào đâu.** Chuyến đi: yêu cầu cá nhân, phương án, đề xuất điều chỉnh, sổ chi tiêu (1–1). Hội thoại: tin nhắn, bình chọn, yêu cầu hệ thống (yêu cầu gửi từ giao diện chuyến đi gắn vào hội thoại của chuyến đi đó).
7. **Tin nhắn:** Synapse giữ nội dung. PostgreSQL chỉ lưu `matrix_event_id` (khóa), `sent_at`, người viết và các liên kết. Không dùng sequence number.
8. **Điều khoản sử dụng và chính sách quyền riêng tư** là trang tĩnh, không lưu trong cơ sở dữ liệu. Khách du lịch có `terms_accepted_version` và `terms_accepted_at`. Đồng ý là một bước trong đăng ký và đăng nhập, không phải use case riêng.
9. **FAQ** là trang tĩnh. Không thêm loại tham chiếu mới; tham chiếu giữ `@` người dùng, `!` phương án, `#` địa điểm. Chia sẻ FAQ trong chat bằng link. AI đọc FAQ qua một tool.
10. **Hội thoại nào cũng cùng một tính năng**, dù là của nhóm độc lập hay của chuyến đi. Không giới hạn người dùng gõ gì hay hỏi AI gì. Cái khác nhau theo ngữ cảnh là việc hệ thống **làm được** với câu hỏi đó: ví dụ chỉ hội thoại của chuyến đi mới sinh và lưu được phương án; ở nhóm độc lập AI trả lời bằng chữ và gợi ý tạo chuyến đi.
11. **Tham chiếu là gợi ý tự động trên frontend.** Gõ `@`, `#`, `!` thì hiện danh sách gợi ý. Danh sách theo ngữ cảnh, vì lý do quyền riêng tư chứ không phải cấm người dùng: `@` liệt kê thành viên của nhóm; `#` liệt kê địa điểm; `!` liệt kê phương án của chuyến đi gắn với hội thoại (nhóm độc lập thì danh sách rỗng), không lấy phương án của chuyến đi khác vì người trong nhóm này có thể không phải thành viên chuyến đi kia.

12. **Hỏi AI công khai được.** Thành viên gõ `@HarmoTrek …` thành tin nhắn cả nhóm thấy; hệ thống trả lời bằng tin nhắn hệ thống ngay dưới tin đó. Hỏi riêng (slash command, "chỉ mình bạn thấy") vẫn giữ. Vì vậy:
    - Quan hệ "trả lời" là đệ quy trên **TIN NHẮN** (lớp cha), cả vai trò gốc (1) lẫn trả lời (N): thành viên trả lời được tin hệ thống, hệ thống trả lời được câu hỏi công khai.
    - YÊU CẦU HỆ THỐNG có `visibility` ∈ {riêng tư, công khai} và quan hệ tùy chọn "xuất phát từ" TIN NHẮN THÀNH VIÊN (chỉ có khi công khai).
    - Tin nhắn hệ thống chỉ trả lời tin nhắn đã khởi tạo một yêu cầu công khai. Kết quả của yêu cầu riêng tư không trả lời tin nào, để không lộ người hỏi.
    - `@HarmoTrek` không phải tham chiếu (bot không phải Khách du lịch). Frontend có thể hiện nó đầu danh sách gợi ý `@`, nhưng chọn nó là tạo yêu cầu hệ thống.

13. **Vai trò quản trị theo EERD trang 1** (chốt 2026-11-15). Tác nhân trừu tượng ADMIN (vai trò gắn với tài khoản) có hai lớp con rời nhau:
    - **Business Admin** thay cho "Quản trị viên": dữ liệu địa điểm, đề xuất địa điểm, gỡ chuyến đi tham khảo vi phạm (UC-10-0001…0004).
    - **System Admin** thay cho "Quản trị hệ thống": theo dõi lỗi, log, số đo (UC-10-0005, UC-10-0006), và nay làm thêm **UC-10-0007 Cấp và thu hồi vai trò quản trị** cùng **UC-10-0008 Khóa và mở khóa tài khoản** (giả định, chờ người dùng xác nhận UC-10-0008).
    - **Bỏ Siêu quản trị viên** và quan hệ tổng quát hóa Siêu quản trị viên → Quản trị viên. Tài khoản System Admin đầu tiên được seed khi khởi tạo hệ thống (`seeded_at`).
    - Tên tác nhân viết đúng như EERD: "Business Admin", "System Admin".
14. **Giữ mã UC-05**; họ UC-05 đổi tên thành **"Hội thoại và chuyến đi"**. UC-05-0001/0002/0003 đổi tên, không đánh số lại.

## Thay đổi use case

### UC-01 Tài khoản và xác thực

- **UC-01-0001 Đăng ký:** thêm bước tick "Tôi đồng ý với Điều khoản sử dụng và Chính sách quyền riêng tư" (có link) trước khi tạo tài khoản. Chưa tick thì không đăng ký được.
- **UC-01-0003 Đăng nhập bằng Google:** lần đầu, khi hệ thống tạo tài khoản, thêm bước đồng ý như trên.
- **UC-01-0002 Đăng nhập:** thêm nhánh thay thế: nếu `terms_accepted_version` cũ hơn phiên bản hiện hành thì hiện bước đồng ý lại; từ chối thì không vào app. UC-01-0003 kế thừa nhánh này qua `gen`.

### UC-03 Nhóm

- **Ghi chú họ:** "nhóm độc lập hoặc nhóm của hội thoại" → "nhóm độc lập hoặc nhóm riêng của chuyến đi".
- **UC-03-0001 Tạo nhóm:** hệ thống tự tạo hội thoại cho nhóm.
- **UC-03-0002 Chỉnh sửa thông tin nhóm:** "cách đổi metadata hội thoại" → "cách đổi thông tin chuyến đi"; tên chuyến đi là tên nhóm riêng của nó.
- **UC-03-0004 Rời nhóm:** rời chuyến đi không làm rời nhóm nguồn.
- **UC-03-0007 Lưu trữ nhóm:** không lưu trữ được nhóm riêng của một chuyến đi chưa kết thúc, hoặc có sổ chi tiêu chưa quyết toán.

### UC-04 Lời mời

- **Ghi chú họ:** đích là "nhóm và chuyến đi (nhóm riêng)" thay cho "nhóm và hội thoại".
- **UC-04-0001 Mời người dùng:** một lời mời gửi được cho nhiều người. Chọn từ một nhóm (bỏ tick người không đi) hoặc tìm theo email/tên. Chỉ tài khoản có sẵn; không tìm thấy thì gợi ý chia sẻ liên kết. Ngoại lệ: đã có lời mời đang chờ cho cùng người trong cùng nhóm.
- **UC-04-0002 Chia sẻ liên kết mời:** liên kết và mã QR dùng chung token. Mỗi nhóm tối đa một liên kết đang hoạt động; tạo liên kết mới thì thu hồi liên kết cũ.
- **UC-04-0003 Xác nhận lời mời:** chấp nhận hoặc từ chối là của từng người nhận.
- **UC-04-0004 Thu hồi lời mời:** sau khi thu hồi, người nhận đang chờ không chấp nhận được nữa.

### UC-05 Hội thoại (chỉ còn là chat)

- **UC-05-0001 Bắt đầu hội thoại nhanh, UC-05-0002 Tạo hội thoại** → **Tạo chuyến đi nhanh, Tạo chuyến đi.** Tạo kèm nhóm riêng và hội thoại; trạng thái đang lên kế hoạch; tùy chọn chọn người từ một nhóm (sinh lời mời). Cân nhắc chuyển sang họ UC-08 Chuyến đi.
- **UC-05-0003 Xem và mở lại hội thoại** → **Xem và mở lại chuyến đi.** Danh sách có cả chuyến đi đã kết thúc (lịch sử, chỉ đọc: nhóm, hội thoại, sổ chi tiêu).
- **Ghi chú họ:** mọi use case UC-05 áp dụng như nhau cho hội thoại của nhóm độc lập và hội thoại của chuyến đi.
- **UC-05-0005 Tham chiếu đối tượng trong tin nhắn:** giữ ba loại. Luồng: người dùng gõ `@`, `#` hoặc `!`, hệ thống hiện danh sách gợi ý, người dùng chọn một mục. Danh sách gợi ý theo quyết định 11.
- **UC-05-0007 Gửi yêu cầu đến hệ thống:** kênh hỏi AI trong chat, nội dung tự do (hỏi về chuyến đi, về chức năng hay FAQ của app, hay bất kỳ điều gì). Cho cùng kết quả như giao diện khi câu hỏi thuộc việc lên kế hoạch. Nhánh: hội thoại không gắn chuyến đi mà người dùng yêu cầu phương án thì AI trả lời bằng chữ và gợi ý tạo chuyến đi. Nhánh mới: hỏi công khai bằng `@HarmoTrek`, cả nhóm thấy câu hỏi và câu trả lời (trả lời ngay dưới tin nhắn hỏi); mặc định vẫn là hỏi riêng. Kết quả riêng tư được lưu (`result`, JSON theo `kind`: câu trả lời kèm nguồn, danh sách địa điểm gợi ý kèm lý do, bản diễn giải chờ xác nhận, giải thích xung đột, câu hỏi làm rõ) để người gửi xem lại trong phần hiển thị riêng. Bỏ mọi `inc → UC-05-0007` của các use case lên kế hoạch (danh sách bên dưới).
- **UC-05-0008, UC-05-0009 Khai báo / cập nhật yêu cầu cá nhân:** bỏ `inc → UC-05-0007`. Làm ở tab Khai báo; `/khai-bao` trong chat là lối tắt. Đích là chuyến đi.
- **UC-05-0010 Xem trạng thái khai báo:** theo chuyến đi. Trạng thái: chưa khai (chưa có yêu cầu cá nhân), nháp, đã xác nhận.
- **UC-05-0011 Tạo bình chọn:** bỏ `inc → UC-05-0007`, tạo trực tiếp. Bình chọn thuộc hội thoại nên dùng được cả trong nhóm độc lập. Thêm tùy chọn "cho chọn nhiều đáp án" (`allow_multiple`). Không đổi được tùy chọn này khi đã có phiếu. Bước 3: tham chiếu (người, phương án, địa điểm) gắn được cho câu hỏi và cho từng lựa chọn, đều tùy chọn. Ngoại lệ: ít hơn hai lựa chọn.
- **UC-05-0012 Bỏ phiếu:** bình chọn nhiều đáp án thì chọn hoặc bỏ chọn nhiều lựa chọn; bình chọn một đáp án thì chọn lựa chọn khác sẽ thay phiếu cũ. Một người chọn mỗi lựa chọn tối đa một lần. Sửa FR-60 và Special Requirement ("mỗi thành viên chỉ có một phiếu") theo `allow_multiple`. Nhánh mới "Thêm lựa chọn": thành viên thêm lựa chọn vào bình chọn đang mở, hệ thống ghi người thêm và thời điểm. Không sửa hoặc xóa được lựa chọn đã có phiếu.
- **UC-05-0013 Đóng bình chọn:** kết quả đăng cho cả nhóm ghi số người chọn mỗi lựa chọn và tổng số người tham gia (với bình chọn nhiều đáp án, tổng số phiếu lớn hơn số người).

### UC-06 Địa điểm

- **UC-06-0001 Xem gợi ý địa điểm:** bỏ `inc → UC-05-0007`. Danh sách gợi ý lưu trong `result` của yêu cầu hệ thống.
- **UC-06-0002 Xem chi tiết địa điểm:** nhánh 4.1 đổi từ "gắn nhãn chưa xác minh cho trường đó" thành theo cả địa điểm (`verification_status`). Nguồn và thời điểm cập nhật của từng trường lấy từ lịch sử phiên bản địa điểm.
- **UC-06-0003 Chọn địa điểm cho hội thoại** → **Chọn địa điểm cho chuyến đi**; bỏ `inc → UC-05-0007`.
- **UC-06-0004 Bỏ địa điểm đã chọn:** bỏ `inc → UC-05-0007`.

### UC-07 Phương án lịch trình

- **UC-07-0001 Yêu cầu gợi ý phương án:** bỏ `inc → UC-05-0007`. Nút "Gợi ý phương án" ở cột phải (không ghi dạng slash command); `/goi-y-phuong-an` trong chat là lối tắt. Kết quả hiện ở tab Lịch trình; tin nhắn hệ thống vào hội thoại là tùy chọn.
- **UC-07-0002 Giữ phương án:** phương án thuộc chuyến đi.
- **UC-07-0003 Xóa phương án đã giữ:** xóa mềm; tham chiếu `!` cũ hiển thị "phương án không còn".
- **UC-07-0004 / UC-07-0005:** mức đáp ứng (`fit_score`) là giá trị dẫn xuất, tính lúc hiển thị.
- **UC-07-0006 Bắt đầu chuyến đi từ phương án** → **Chốt phương án.** Chuyến đi chuyển từ đang lên kế hoạch sang chưa bắt đầu. Phương án phải là phương án đã giữ của chính chuyến đi đó.

### UC-08 Chuyến đi

- **UC-08-0001:** "dẫn vào UC-05-0007" → gợi ý thay thế qua giao diện hoặc chat.
- **UC-08-0003 Gửi đề xuất điều chỉnh:** bỏ `inc → UC-05-0007`; vẫn đăng tin nhắn hệ thống cho cả nhóm.
- **UC-08-0004 Áp dụng đề xuất điều chỉnh:** không có thao tác từ chối; Trưởng nhóm không áp dụng thì đề xuất cứ ở trạng thái chờ. Ngoại lệ: đề xuất đã hết hiệu lực thì không áp dụng được. Hệ thống tự chuyển đề xuất đang chờ sang "hết hiệu lực" khi một đề xuất khác của cùng chuyến đi được áp dụng (phương án của nó lập từ lịch cũ) hoặc khi chuyến đi kết thúc. `DXDC.status` ∈ {chờ áp dụng, đã áp dụng, hết hiệu lực}.
- **UC-08-0006 Kết thúc chuyến đi:** kết thúc được từ mọi trạng thái chưa kết thúc, kể cả đang lên kế hoạch. Chuyến đi chuyển vào lịch sử; nhóm, hội thoại và lịch trình chỉ đọc; sổ chi tiêu vẫn mở tới khi quyết toán (UC-11-0011).

### UC-09 Khám phá cộng đồng

- **UC-09-0002 Đăng chuyến đi tham khảo:** chỉ đăng được chuyến đi đã có lịch (trạng thái khác "đang lên kế hoạch"); mỗi chuyến đi có tối đa một chuyến đi tham khảo đang công khai. Trưởng nhóm gắn chủ đề (`tags`).
- **UC-09-0004 Xem chuyến đi tham khảo:** lọc theo chủ đề (`tags`) và địa điểm.
- **UC-09-0005 Bắt đầu hội thoại từ chuyến đi tham khảo** → **Tạo chuyến đi từ chuyến đi tham khảo.** Tạo chuyến đi (nhóm riêng, hội thoại) với một phương án đã giữ chép từ chuyến đi tham khảo.

### UC-11 Chi tiêu nhóm

- **Ghi chú họ:** sổ chi tiêu thuộc chuyến đi (1–1).
- **UC-11-0011 Quyết toán chi tiêu:** quyết toán sổ của một chuyến đi. Sửa Special Requirement: câu "Người đã rời hội thoại không còn số dư khác không (FR-14), nên các khoản nợ chỉ gồm thành viên hiện tại" mâu thuẫn với FR-14 và `CONTEXT.md` (người rời vẫn giữ khoản chi, khoản góp, khoản nợ và được tính khi quyết toán). Viết lại: khoản nợ gồm cả người đã rời nhóm của chuyến đi.

### UC-10 Quản trị

- Đổi tác nhân theo quyết định 13: Quản trị viên → Business Admin; Quản trị hệ thống → System Admin; Siêu quản trị viên → System Admin (UC-10-0007, UC-10-0008).

### Ảnh địa điểm và đề xuất địa điểm (theo UI UC-09, UC-10)

Mỗi địa điểm có đúng một **ảnh đặc trưng**. Không có thư viện ảnh do người dùng tải tự do. Ảnh đến từ ảnh người đề xuất gửi kèm, hoặc do Business Admin tải lên. EERD không lưu tác giả hay giấy phép của ảnh (`cover_photo` gồm `object_key`, `name`, `mime_type`, `size_bytes`); vì vậy chỉ dùng ảnh của người đề xuất hoặc ảnh HarmoTrek có quyền dùng không cần ghi nguồn.

- **UC-09-0001 Đề xuất địa điểm mới:** form gồm tên, vị trí trên bản đồ, địa chỉ, loại, giờ mở cửa, chi phí, nguồn thông tin, ghi chú và **ảnh** (bắt buộc). Người đề xuất xem được danh sách đề xuất của mình cùng trạng thái. (UI form chưa có.)
- **UC-10-0003 Duyệt đề xuất địa điểm:** ba kết quả: duyệt và thêm vào bản đồ (ảnh đề xuất thành ảnh đặc trưng, ghi "Ảnh: <người đề xuất>"), **yêu cầu bổ sung**, từ chối. Lý do bắt buộc khi từ chối hoặc yêu cầu bổ sung (ví dụ "Trùng với địa điểm đã có"). Hệ thống gắn nhãn "Có thể trùng" cho đề xuất gần một địa điểm đã có. Special Requirement: bỏ "Siêu quản trị viên", chỉ Quản trị viên (Business Admin) duyệt.
- **UC-10-0001 Rà soát dữ liệu địa điểm:** xác minh theo cả địa điểm, không theo từng trường. Nhánh 3.1 (lọc trường thiếu hoặc đã cũ) dựa trên lịch sử phiên bản. Nhánh 5.1: xác minh tạo một phiên bản địa điểm (`changes` = `verification_status` → đã xác minh), nên người xác minh và thời điểm là người sửa và `edited_at` của phiên bản đó.
- **UC-10-0002 Cập nhật dữ liệu địa điểm:** gồm đổi ảnh đặc trưng. Bước 2 hiển thị nguồn và thời điểm cập nhật lấy từ lịch sử phiên bản. Ngoại lệ "nguồn mâu thuẫn": đánh dấu cả địa điểm là chưa xác minh, không theo từng trường.
- Điều khoản sử dụng cần có điều khoản người đề xuất cấp quyền cho HarmoTrek hiển thị ảnh gửi kèm.
- `phan-tich-thiet-ke.tex` dòng 602 ("ảnh địa điểm khi được cấp phép") sửa thành: ảnh đặc trưng từ đề xuất của người dùng hoặc do quản trị viên tải lên. Ảnh bìa trang Cộng đồng trong UI đang ghi "CC BY 2.0": nếu giữ ảnh đó thì ghi nguồn cứng trên giao diện, hoặc thay ảnh.
- **Cần đối chiếu:** UI quản trị ghi "Quản trị hệ thống gốc · Siêu quản trị viên", trong khi trang 1 EERD đã bỏ Siêu quản trị viên.

## Ngoài use case (sửa sau)

- **`CONTEXT.md`:** định nghĩa lại Hội thoại (chat của nhóm), Chuyến đi (từ lúc lên kế hoạch tới khi kết thúc), Lời mời, Yêu cầu hệ thống (hai kênh; riêng tư hoặc công khai, bỏ câu "Only the sender sees it" tuyệt đối), điều khoản. Bỏ "Avoid: chuyến đi for the workspace" và quy tắc "một hội thoại có tối đa một chuyến đi chưa kết thúc".
- **`report/Sections/phan-tich-thiet-ke.tex`:**
  - Dòng 517 ghi PostgreSQL lưu "hội thoại, tin nhắn", mâu thuẫn dòng 291 (Synapse lưu tin nhắn).
  - Dòng 602 ghi tệp đính kèm tin nhắn nằm ở object storage; chờ chốt mục mở bên dưới.
  - Dòng 357 và ADR-0001 liệt kê ba việc AI làm; thêm việc trả lời câu hỏi về chức năng nếu làm.
- **`docs/UML/usecases_inventory.md`:** cập nhật theo danh sách trên.

## Còn mở

1. Tệp đính kèm tin nhắn tải qua Synapse (`mxc://`) hay qua Gin API lên object storage. EERD tạm giữ `object_key`; chốt khi hiện thực. Đã chốt: một tin nhắn có nhiều tệp (TIN NHẮN THÀNH VIÊN 1–N TỆP ĐÍNH KÈM); nếu dùng Synapse thì danh sách tệp nằm trong một trường tùy biến của nội dung event, mỗi tệp một URI.
2. ~~Hỏi AI về chức năng là nhánh của UC-05-0007 hay use case riêng.~~ Đã chốt: nằm trong UC-05-0007, vì hỏi AI là nội dung tự do.
5. ~~Yêu cầu hệ thống gắn vào HỘI THOẠI hay CHUYẾN ĐI.~~ Đã chốt: HỘI THOẠI (quyết định 6). `kind` là ý định do hệ thống phân loại, thêm giá trị "hỏi chính sách / chức năng" và "khác". Việc hỏi chính sách thể hiện ở `YÊU CẦU HỆ THỐNG.kind` (trang 4), không ở `tham chiếu.kind` (trang 3).
3. Use case tạo và mở lại chuyến đi nằm ở họ UC-05 hay UC-08.
4. Nhãn "Hội thoại" trên thanh điều hướng của UI có đổi thành "Chuyến đi" không.
