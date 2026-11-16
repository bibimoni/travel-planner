# Xuất cho Figma (html.to.design)

Thư mục này chứa các màn HarmoTrek ở dạng HTML tĩnh: style đã inline, ảnh đã nhúng sẵn trong file dưới dạng data URL, nên extension html.to.design không phải đọc file ảnh riêng trên máy. Mỗi màn là một khung có kích thước cố định, xếp theo nhóm use case và theo thứ tự flow.

| File | Nội dung |
| --- | --- |
| `desktop.html` | Toàn bộ màn desktop 1440 px, 112 khung, 11 nhóm |
| `mobile.html` | Bản responsive 390 px, 104 khung |
| `desktop/*.html`, `mobile/*.html` | Từng nhóm use case tách riêng, dùng khi file tổng quá nặng để import một lần. Chỉ có trên máy, không đưa vào git (xem `.gitignore`) |

## Cách import

1. Cài extension html.to.design cho Chrome. Trong `chrome://extensions`, mở chi tiết extension và bật **Allow access to file URLs** để nó đọc được file trên máy.
2. Mở `desktop.html` (hoặc từng file trong `desktop/`) bằng Chrome, chạy extension để chụp trang rồi mở trong Figma.
3. Trong Figma, đặt bản desktop ở page **Desktop**, bản `mobile.html` ở page **Mobile**.
4. Mỗi nhóm là một khối có tiêu đề lớn; mỗi màn là một frame con có nhãn tên màn ngay phía trên. Khối màn hình mang `id` HTML trùng cột Frame bên dưới (ví dụ `ws-msg`); tùy html.to.design, tên layer có thể là id này hoặc tên thẻ, nên đổi tên theo nhãn nếu cần. Chọn các frame màn hình rồi kéo ra ngoài khối cha (hoặc bỏ auto layout của khối cha) để chúng thành frame cấp cao nhất trước khi nối prototype.

Lưu ý: ảnh địa điểm trong bản HTML gốc (`/_blob/...`) bị thiếu file, nên bản xuất này thay bằng ảnh có sẵn trong bundle cho đúng chủ đề. Đổi lại ảnh thật trong Figma nếu cần.

## Danh sách màn và link prototype gợi ý

Cột "Mở từ" là màn đứng trước và nút cần nối. Màn không ghi là điểm bắt đầu của một nhánh (mở bằng điều hướng chính hoặc từ nhóm khác).

### 01 · Khách và tài khoản (UC-01)

| Frame | Tên màn | Mở từ |
| --- | --- | --- |
| `landing` | Trang giới thiệu cho khách |  |
| `auth-register` | Đăng ký (UC-01-0001) | `landing` → Đăng ký |
| `auth-otp` | Xác minh email bằng mã (UC-01-0001) | `auth-register` → Gửi mã xác minh |
| `auth-welcome` | Tạo tài khoản xong, chào mừng | `auth-otp` → Xác minh và tạo tài khoản |
| `auth-login` | Đăng nhập (UC-01-0002) | `landing` → Đăng nhập |
| `auth-login-invite` | Đăng nhập khi đến từ lời mời | `inv-link` → Đăng nhập để tham gia |
| `auth-error` | Đăng nhập sai mật khẩu | `auth-login` → Đăng nhập (sai mật khẩu) |
| `auth-forgot` | Quên mật khẩu (UC-01-0004) | `auth-login` → Quên mật khẩu? |
| `auth-sent` | Đã gửi liên kết đặt lại | `auth-forgot` → bấm “Gửi liên kết đặt lại mật khẩu” |
| `auth-newpw` | Đặt mật khẩu mới | `auth-sent` → bấm “Mở liên kết trong email” |
| `auth-reset-ok` | Đăng nhập lại sau khi đổi mật khẩu | `auth-newpw` → bấm “Lưu mật khẩu mới” |

### 02 · Sở thích lần đầu và hồ sơ (UC-02, UC-11-0001)

| Frame | Tên màn | Mở từ |
| --- | --- | --- |
| `onb-q1` | Sở thích · câu 1 | `auth-welcome` → Thiết lập sở thích |
| `onb-q2` | Sở thích · câu 2 | `onb-q1` → Tiếp tục |
| `onb-q3` | Sở thích · câu 3 | `onb-q2` → Tiếp tục |
| `onb-q4` | Sở thích · câu 4 | `onb-q3` → Tiếp tục |
| `onb-q5` | Sở thích · câu 5 | `onb-q4` → Tiếp tục |
| `onb-q6` | Sở thích · câu 6 | `onb-q5` → Tiếp tục |
| `onb-review` | Xem lại trước khi lưu | `onb-q6` → Xem lại |
| `onb-done` | Đã lưu sở thích | `onb-review` → Lưu sở thích |
| `prof-pref` | Hồ sơ · Sở thích (UC-02-0002) | `home` → avatar KN → Hồ sơ |
| `prof-info` | Hồ sơ · Thông tin cá nhân | `prof-pref` → tab Thông tin cá nhân |
| `prof-sec` | Hồ sơ · Đăng nhập và bảo mật (UC-01) | `prof-pref` → tab Đăng nhập và bảo mật |
| `prof-unlink` | Hủy liên kết Google, cần xác nhận | `prof-sec` → bấm “Hủy liên kết” |
| `prof-bank` | Hồ sơ · Tài khoản nhận tiền (UC-11-0001) | `prof-pref` → tab Tài khoản nhận tiền |

### 03 · Trang của tôi và tạo chuyến đi (UC-05-0001…0003, UC-05-0014)

| Frame | Tên màn | Mở từ |
| --- | --- | --- |
| `home-tour1` | Lần đầu · hướng dẫn bước 1 | `onb-done` → vào Trang của tôi |
| `home-tour2` | Hướng dẫn bước 2 | `home-tour1` → Tiếp theo |
| `home-tour3` | Hướng dẫn bước 3 | `home-tour2` → Tiếp theo |
| `home-tour4` | Hướng dẫn bước 4 | `home-tour3` → Tiếp theo |
| `home-tour5` | Hướng dẫn bước 5 | `home-tour4` → Tiếp theo |
| `home-new` | Trang của tôi lần đầu | `home-tour5` → Xong / Bỏ qua |
| `home-create` | Tạo chuyến đi bằng biểu mẫu (UC-05-0002) | `home-new` → bấm “Tạo bằng biểu mẫu” |
| `home` | Trang của tôi khi đã dùng (UC-05-0003) |  |
| `home-bell` | Thông báo trong ứng dụng (UC-05-0014) | `home` → bấm “thông báo” |

### 04 · Nhóm và lời mời (UC-03, UC-04)

| Frame | Tên màn | Mở từ |
| --- | --- | --- |
| `grp` | Nhóm · thành viên và lời mời đang chờ (UC-03-0003) | `home` → menu Nhóm |
| `grp-create` | Tạo nhóm (UC-03-0001) | `grp` → bấm “Tạo nhóm” |
| `grp-invite` | Mời bạn · chọn người (UC-04-0001) | `grp` → bấm “Mời bạn” |
| `grp-link` | Mời bạn · liên kết và mã QR (UC-04-0002) | `grp-invite` → bấm “Liên kết và mã QR” |
| `grp-remove` | Loại thành viên (UC-03-0005) | `grp` → bấm “Loại” |
| `grp-role` | Chuyển vai trò, Trưởng nhóm (UC-03-0006) | bấm “Vai trò” |
| `grp-leave` | Rời nhóm khi là Trưởng nhóm (UC-03-0004) | bấm “Rời nhóm” |
| `grp-archive` | Lưu trữ nhóm (UC-03-0007) | bấm “Lưu trữ nhóm” |
| `home-invite` | Nhận lời mời trong ứng dụng (UC-04-0003) | `home` → Xem lời mời |
| `inv-link` | Mở liên kết mời khi chưa đăng nhập (UC-04-0003) |  |

### 05 · Màn hình chuyến đi và hội thoại (UC-05)

| Frame | Tên màn | Mở từ |
| --- | --- | --- |
| `ws` | Màn hình chuyến đi | `home` → thẻ chuyến đi Hồ Gươm 2 ngày 1 đêm |
| `ws-decl` | Khai báo yêu cầu cá nhân (UC-05-0008) | `ws` → tab Khai báo |
| `ws-decl-review` | Xem lại và chọn mục chia sẻ (UC-05-0010) | `ws-decl` → Xem lại |
| `ws-decl-done` | Đã xác nhận khai báo (UC-05-0009) | `ws-decl-review` → Xác nhận |
| `ws-msg` | Trả lời và đính kèm tệp (UC-05-0017, 0018) | `ws` → Trả lời trên tin nhắn của Linh Hà |
| `ws-attach` | Chọn tệp đính kèm | `ws` → bấm “Đính kèm tệp” |
| `ws-poll` | Tạo bình chọn (UC-05-0011) | `ws` → nút bình chọn trong ô soạn tin |
| `ws-info` | Thông tin chuyến đi (UC-03-0002) | `ws` → nút ⓘ |
| `ws-members` | Thành viên chuyến đi (UC-03-0003, 0005) | `ws` → dãy avatar thành viên |
| `ws-remove` | Loại thành viên, cần xác nhận | `ws-members` → bấm “Loại khỏi chuyến đi” |
| `ws-leave` | Rời chuyến đi (UC-03-0004) | `ws-members` → bấm “Rời chuyến đi” |
| `ws-map` | Tab Bản đồ | `ws` → bấm “Bản đồ” |
| `ws-money` | Tab Chi tiêu | `ws` → bấm “Chi tiêu” |

### 06 · Khám phá địa điểm (UC-06)

| Frame | Tên màn | Mở từ |
| --- | --- | --- |
| `exp` | Khám phá và chọn địa điểm cho chuyến đi | `ws` → menu Khám phá |
| `exp-open` | Lọc đang mở cửa | `exp` → bấm “Đang mở cửa” |

### 07 · Phương án lịch trình (UC-07)

| Frame | Tên màn | Mở từ |
| --- | --- | --- |
| `sg-params` | Yêu cầu gợi ý · xem lại tham số (UC-07-0001) | `ws` → Gợi ý phương án |
| `sg-run` | Đang lập phương án | `sg-params` → bấm “Gợi ý phương án (nút trong hộp thoại)” |
| `sg-result` | Kết quả gợi ý chỉ mình thấy | `sg-run` → tự chuyển khi xong |
| `sg-keep` | Giữ phương án · đặt tên (UC-07-0002) | `sg-result` → bấm “Giữ phương án” |
| `sg-kept` | Đã giữ phương án | `sg-keep` → bấm “Lưu vào chuyến đi” |
| `plan` | Chi tiết phương án (UC-07-0004) | `ws` → Mở chi tiết |
| `plan-cmp` | So sánh hai phương án (UC-07-0005) | `plan` → bấm “So sánh A và B” |
| `plan-chot` | Chốt phương án, cần xác nhận (UC-07-0006) | `plan` → bấm “Chốt phương án” |
| `plan-del` | Xóa phương án đã giữ (UC-07-0003) | `plan` → Xóa phương án đã giữ |
| `plan-deleted` | Đã xóa phương án | `plan-del` → bấm “Xóa phương án” |

### 08 · Chuyến đi đang diễn ra (UC-08)

| Frame | Tên màn | Mở từ |
| --- | --- | --- |
| `on` | Đang diễn ra · điểm tiếp theo (UC-08-0001) | `plan-chot` → Chốt phương án → chuyến đi bắt đầu |
| `on-lead` | Trưởng nhóm thấy đề xuất điều chỉnh (UC-08-0004) | `on` → cùng màn, góc nhìn Trưởng nhóm |
| `on-applied` | Đã áp dụng đề xuất | `on-lead` → bấm “Áp dụng” |
| `on-report` | Báo trễ, đổi kế hoạch · chọn lý do (UC-08-0003) | `on` → bấm “Báo trễ, đổi kế hoạch” |
| `on-alts` | Các phương án thay thế | `on-report` → bấm “Tìm phương án thay thế” |
| `on-sent` | Đã gửi đề xuất cho nhóm | `on-alts` → bấm “Gửi đề xuất cho nhóm” |
| `on-settings` | Cài đặt theo dõi (UC-08-0002) | `on` → bấm “Cài đặt theo dõi” |
| `on-export` | Xuất và chia sẻ lịch trình (UC-08-0005) | `on-settings` → bấm “Xuất và chia sẻ lịch trình” |
| `on-end` | Kết thúc chuyến đi (UC-08-0006) | bấm “Cài đặt theo dõi → Kết thúc chuyến đi” |

### 09 · Sổ chi tiêu và quyết toán (UC-11)

| Frame | Tên màn | Mở từ |
| --- | --- | --- |
| `led` | Sổ chi tiêu (UC-11-0010) | `ws-money` → Mở sổ chi tiêu |
| `led-add` | Ghi khoản chi · chia đều (UC-11-0004) | `led` → bấm “Ghi khoản chi” |
| `led-items` | Chụp hóa đơn, chia theo món (UC-11-0005, 0006) | bấm “Ghi khoản chi → Chụp hóa đơn → Theo món” |
| `led-mine` | Chi tiết khoản chi của mình | `led` → bấm “Bún chả trưa” |
| `led-other` | Chi tiết khoản chi của người khác | `led` → bấm “Cà phê trứng ×4” |
| `led-edit` | Sửa khoản chi (UC-11-0008) | `led-mine` → bấm “Sửa khoản chi” |
| `led-del` | Xóa khoản chi, cần xác nhận (UC-11-0009) | `led-mine` → bấm “Xóa” |
| `led-contrib` | Góp tiền vào quỹ nhóm (UC-11-0003) | `led` → bấm “Góp vào quỹ nhóm” |
| `led-contrib-done` | Đã báo chuyển khoản góp quỹ | `led-contrib` → bấm “Tôi đã chuyển khoản” |
| `led-fund` | Thiết lập quỹ nhóm (UC-11-0002) | `led` → bấm “Thiết lập” |
| `set` | Quyết toán · Trưởng nhóm trước khi khóa sổ (UC-11-0011) | `led` → Quyết toán |
| `set-closed` | Đã khóa sổ, khoản nợ đã gửi | `set` → bấm “Khóa sổ và quyết toán” |
| `set-debtor` | Người nợ · các khoản cần trả | `set-closed` → Quân nhận thông báo khoản nợ |
| `set-qr` | Trả nợ bằng VietQR (UC-11-0012) | `set-debtor` → bấm “Trả nợ bằng VietQR” |
| `set-paid` | Đã báo chuyển, chờ xác nhận | `set-qr` → bấm “Tôi đã chuyển khoản” |
| `set-receiver` | Người nhận · khoản sẽ nhận | `set-paid` → Khánh nhận thông báo đã chuyển |
| `set-got` | Xác nhận đã nhận tiền (UC-11-0013) | `set-receiver` → bấm “Xác nhận đã nhận tiền” |

### 10 · Sau chuyến đi và cộng đồng (UC-05-0003, UC-09)

| Frame | Tên màn | Mở từ |
| --- | --- | --- |
| `ws-ended` | Chuyến đi đã kết thúc, chỉ xem lại (UC-05-0003) | `on-end` → Kết thúc và sang quyết toán |
| `com` | Cộng đồng · chuyến đi tham khảo (UC-09-0004) | `ws-ended` → menu Cộng đồng |
| `com-detail` | Xem chuyến đi tham khảo | `com` → bấm “Một ngày tham quan quanh Hồ Gươm” |
| `com-copied` | Tạo chuyến đi từ chuyến đi tham khảo (UC-09-0005) | `com-detail` → bấm “Tạo chuyến đi từ lịch trình” |
| `com-publish` | Đăng chuyến đi tham khảo (UC-09-0002) | `com` → bấm “Đăng chuyến đi tham khảo” |
| `com-unpub` | Gỡ chuyến đi tham khảo của mình (UC-09-0003) | bấm “Đăng chuyến đi tham khảo → Đăng công khai → Gỡ” |
| `com-propose` | Đề xuất địa điểm mới (UC-09-0001) | `com` → bấm “Đề xuất địa điểm mới” |
| `com-fix` | Bổ sung đề xuất rồi gửi lại | `com` → Bổ sung và gửi lại |

### 11 · Quản trị (UC-10)

| Frame | Tên màn | Mở từ |
| --- | --- | --- |
| `adm` | Business Admin · duyệt đề xuất địa điểm (UC-10-0003) |  |
| `adm-places` | Dữ liệu địa điểm (UC-10-0001) | `adm` → bấm “Dữ liệu địa điểm” |
| `adm-edit` | Cập nhật dữ liệu địa điểm (UC-10-0002) | `adm-places` → Cập nhật |
| `adm-trips` | Chuyến đi tham khảo bị báo cáo | `adm` → bấm “Chuyến đi tham khảo” |
| `adm-remove` | Gỡ chuyến đi tham khảo vi phạm (UC-10-0004) | `adm-trips` → bấm “Gỡ vì vi phạm” |
| `adm-errors` | System Admin · theo dõi lỗi (UC-10-0005) |  |
| `adm-logs` | Log, số đo và trace (UC-10-0006) | `adm-errors` → Log, số đo và trace |
| `adm-accounts` | Tài khoản và vai trò quản trị | `adm-errors` → Vai trò và khóa tài khoản |
| `adm-role` | Cấp và thu hồi vai trò (UC-10-0007) | `adm-accounts` → bấm “Vai trò” |
| `adm-lock` | Khóa tài khoản (UC-10-0008) | `adm-accounts` → bấm “Khóa” |
