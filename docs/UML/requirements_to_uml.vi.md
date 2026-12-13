# Ánh xạ yêu cầu → UML (bản nháp)

> **ĐÃ ĐƯỢC THAY THẾ — không sử dụng.** Tài liệu này mô tả danh mục 67 tác vụ
> cũ và mô hình "chuyến đi" cũ. Từ 2026-10-20 nó được thay bằng
> [usecases_inventory.md](usecases_inventory.md) (66 use case thuộc 10 họ),
> tuân theo [hợp đồng use case](usecases_contract.md) và
> [`CONTEXT.md`](../../CONTEXT.md). Chỉ giữ lại để tra cứu lịch sử.

Trạng thái: chờ review trước khi thay đổi draw.io hoặc báo cáo. Các quyết định sản phẩm lấy từ [hợp đồng use case](usecases_contract.md). Các câu hỏi về chính sách vẫn được nêu rõ, không tự bịa thêm quyền hạn.

Nguồn báo cáo: `report/Sections/thu-thap-yeu-cau-nghiep-vu.tex`. Các tham chiếu **old UC-01 … old UC-08** là các use case rộng ban đầu của báo cáo, không phải ID trong danh mục mới. `US-*`, `FR-*` và `NFR-*` là các yêu cầu hiện có trong báo cáo. `R-*` bên dưới là mã ánh xạ cục bộ, không phải mã FR mới đã được duyệt trong báo cáo.

## Vai trò tác nhân (actor)

| Vai trò | Trách nhiệm hướng người dùng | Ranh giới |
| --- | --- | --- |
| Người dùng chưa đăng nhập | Khám phá với tư cách khách, đăng ký, đăng nhập và khôi phục mật khẩu; mở các điểm vào lời mời | Không mặc nhiên truy cập được chuyến đi riêng tư. Trạng thái xác thực không đồng nghĩa với tư cách thành viên. |
| Khách du lịch | Hồ sơ dùng lại được, tạo chuyến đi, mở các chuyến đi của mình | Tạo chuyến đi thiết lập tư cách tham gia và quyền trưởng nhóm cho người tạo. |
| Người được mời | Phản hồi lời mời hợp lệ sau khi có quyền truy cập tài khoản | Nhận được link hoặc QR tự nó không cấp tư cách thành viên. |
| Thành viên | Yêu cầu riêng của mình, thảo luận nhóm, yêu cầu hệ thống, khám phá phương án thay thế và bỏ phiếu | Có thể yêu cầu/hủy/thử lại yêu cầu của chính mình; không được thay đổi ràng buộc riêng tư của người khác. |
| Trưởng nhóm | Điều phối việc tham gia, cấu hình số phiếu phê duyệt, xóa khỏi danh sách chuyến đi của mọi người và chốt/áp dụng các phương án đã được duyệt và kiểm tra hợp lệ | Chuyển giao quyền trưởng nhóm thay đổi thẩm quyền, không thay đổi quyền sở hữu dữ liệu cá nhân. Các quyền quản lý còn lại cần được đặc tả. |
| Phó nhóm | Điều phối được ủy quyền, thấp hơn thẩm quyền của trưởng nhóm; có các khả năng của người tham gia thông thường | Vai trò đã xác nhận. Quản lý lời mời/điều phối mức sẵn sàng là quyền đề xuất, chưa được duyệt. Không có thêm quyền truy cập vào dữ liệu chưa được chia sẻ. |
| Quản trị viên | Rà soát và duy trì dữ liệu địa điểm có nguồn | Quyền quản trị không đồng nghĩa với quyền xem thông tin riêng tư của người tham gia. |

Trưởng nhóm và phó nhóm cũng tham gia với tư cách thành viên, và thành viên là một khách du lịch. Phó nhóm không phải là kiểu con của trưởng nhóm; hãy dùng các vai trò thành viên chuyên biệt riêng thay vì kế thừa khiến phó nhóm có mọi quyền của trưởng nhóm. Nếu dùng tổng quát hóa actor, mũi tên đi từ vai trò chuyên biệt tới vai trò tổng quát. Không dùng kế thừa actor để thay cho phân quyền theo từng chuyến đi, và không mô hình hóa người được mời (chưa là thành viên) như thể đã được cấp quyền.

LLM, bộ giải (solver) và bộ kiểm tra độc lập nằm bên trong ranh giới ứng dụng. Nhãn giao diện “Hệ thống” không tạo ra actor bên ngoài. Việc tích hợp nhà cung cấp xác thực không phải lý do để đặt một thành phần lập kế hoạch nội bộ ra ngoài ranh giới.

## Ánh xạ yêu cầu

Một tham chiếu nguồn chứng minh cho khả năng được nêu, không nhất thiết cho mọi chi tiết mới. “Expanded” nghĩa là hợp đồng thay đổi hoặc mở rộng phạm vi của báo cáo cũ. “New” nghĩa là các story/FR của báo cáo phải được bổ sung hoặc sửa đổi sau này.

| Ánh xạ | Khả năng yêu cầu / kết quả quan sát được | Vai trò con người | Nguồn / mức phủ |
| --- | --- | --- | --- |
| R-01 | Truy cập tài khoản bằng Google và email/mật khẩu, khôi phục mật khẩu, khám phá với tư cách khách, quay lại ngữ cảnh lời mời sau khi xác thực | Chưa đăng nhập, khách du lịch, người được mời | Hợp đồng §3; đặc tả luồng tài khoản mới; old UC-02 chỉ nhắc đến đăng ký từ lời mời |
| R-02 | Thiết lập/cập nhật sở thích, điều không thích và giới hạn cá nhân dùng lại được | Khách du lịch | Old UC-01; US-01; FR-06; hợp đồng §1/3/5, mở rộng phạm vi điều không thích |
| R-03 | Tạo không gian làm việc một cách tường minh; mở/tiếp tục các chuyến đi hiện có | Khách du lịch | Old UC-02; US-03; FR-07; hợp đồng §3 thay thế việc tự động tạo từ tin nhắn đầu tiên |
| R-04 | Đổi tên; lưu trữ nhưng vẫn giữ quyền truy cập chỉ đọc; trưởng nhóm kiểm soát việc xóa khỏi danh sách chuyến đi của mọi người | Trưởng nhóm xóa; trưởng nhóm và phó nhóm đổi tên; chỉ trưởng nhóm lưu trữ (đã chốt 2026-10-07); bỏ lưu trữ: chưa quyết | Hợp đồng §3; old UC-02 có đặt tên, lưu trữ/xóa là mới; chính sách xóa vật lý/lưu giữ không được giả định |
| R-05 | Lời mời cho người dùng hiện có, link, QR, chấp nhận/từ chối, hết hạn và thu hồi | Trưởng nhóm/người quản lý lời mời, người được mời | Old UC-02; US-04; FR-06; hợp đồng §3 mở rộng QR và thu hồi |
| R-06 | Xem trạng thái khai báo của thành viên, rời đi/loại người tham gia, chuyển giao quyền trưởng nhóm | Thành viên, trưởng nhóm; quyền cụ thể chưa quyết | Luồng trạng thái old UC-02; US-05; FR-06; hợp đồng §3/5 mở rộng các thao tác thành viên |
| R-07 | Khai báo/cập nhật/xác nhận dữ liệu đầu vào của chuyến đi do chủ sở hữu kiểm soát, tách khỏi hồ sơ dùng lại; `/setup` riêng tư, lưu trữ trong ứng dụng sau khi rà soát và chia sẻ theo từng trường với người tham gia chuyến đi | Chủ sở hữu dữ liệu đầu vào | Old UC-01/02; US-02/05; FR-06; NFR-03–NFR-04, NFR-07–NFR-10; hợp đồng §5 mở rộng chia sẻ có chọn lọc và đề xuất giao diện setup |
| R-08 | Đăng tin nhắn nhóm và đọc hội thoại của chuyến đi | Thành viên | Hợp đồng §4; đặc tả tin nhắn thông thường mới; old UC-07 chứa yêu cầu thay đổi trong hội thoại nhóm, không phải đặc tả nhắn tin đầy đủ |
| R-09 | Gửi yêu cầu hệ thống riêng tư và trả lời làm rõ riêng tư; đăng kết quả an toàn, có tên của hệ thống lên dòng thời gian chung | Thành viên yêu cầu, chủ sở hữu dữ liệu đầu vào liên quan | Old UC-04; US-03/07/09; FR-07; hợp đồng §4 thay đổi khả năng hiển thị của yêu cầu |
| R-10 | Theo dõi/hủy/thử lại yêu cầu hệ thống của chính mình mà không thay thế kế hoạch đang có hiệu lực khi thất bại | Thành viên yêu cầu | NFR-12, NFR-03; old UC-04; hợp đồng §4 mở rộng thử lại và chi tiết riêng tư |
| R-11 | Duyệt/lọc các gợi ý đã xếp hạng và xem chi tiết địa điểm, lý do và nguồn | Thành viên; phạm vi cho khách chưa quyết | Old UC-03; US-23; FR-17; FR-15; NFR-16–NFR-17 |
| R-12 | Thêm/xóa địa điểm đã chọn và đổi trạng thái ưu tiên/bắt buộc trong dữ liệu đầu vào lập kế hoạch | Thành viên đề xuất; thẩm quyền chốt thay đổi chung chưa quyết | Old UC-03; US-23; FR-17; hợp đồng §6; các tác vụ xóa/trạng thái làm rõ việc quản lý lựa chọn |
| R-13 | Rà soát dữ liệu đầu vào đã diễn giải, xác nhận dữ liệu được phép và đề xuất/chỉnh sửa yêu cầu chung | Chủ sở hữu dữ liệu liên quan hoặc người xác nhận dữ liệu chung có thẩm quyền | Old UC-04; US-07/09; FR-07; hợp đồng §5 tách xác nhận dữ liệu khỏi bỏ phiếu |
| R-14 | Yêu cầu các phương án thay thế do bộ giải tạo và được kiểm tra độc lập, gồm bản nháp có gắn nhãn rõ và giải thích khi không khả thi | Thành viên; báo cáo cũ nêu rõ trưởng nhóm xem bản nháp | Old UC-04; US-06/08/10/11; FR-32/04/04.3/06.3; hợp đồng §4 |
| R-15 | Xem chi tiết lịch trình nội tuyến hoặc trang riêng, lưu/so sánh các phương án và yêu cầu phương án kết hợp | Thành viên | Old UC-05/06; US-12/13; FR-10/06/08; hợp đồng §6 mở rộng khám phá trên trang riêng |
| R-16 | Cấu hình số phiếu phê duyệt cần có; bấm OK trên một phiên bản được đề xuất; xem thanh đếm/số phiếu còn thiếu; trưởng nhóm chốt tường minh phiên bản hợp lệ và đủ phê duyệt | Thành viên bỏ phiếu; trưởng nhóm cấu hình số phiếu và chốt | Old UC-05; US-14; FR-33; hợp đồng §5 thêm bỏ phiếu theo cấu hình. Bỏ phiếu cũng xuất hiện trong báo cáo `Sections/thiet-ke-bo-sung.tex` |
| R-17 | Xem/xuất/chia sẻ lịch trình đã chốt và truy cập bản ngoại tuyến | Thành viên | Old UC-05/06; US-14; FR-14; ngoại tuyến/iCalendar là các lựa chọn thay thế tường minh của old UC-06 |
| R-18 | Theo dõi tiến độ, điểm dừng kế tiếp và tuyến đường; truy cập thông tin liên hệ nhà cung cấp | Thành viên | Old UC-06; US-15/16/19/20; FR-13/08/09; NFR-21, NFR-07 |
| R-19 | Ghi nhận chi phí đã trả và xem phần phân bổ của mình so với chi phí ước tính | Thành viên | Old UC-06; US-21; FR-16; không thực hiện thanh toán trong ứng dụng |
| R-20 | Đề xuất điều chỉnh, xem khác biệt/lịch sử, áp dụng hoặc khôi phục các phiên bản đã duyệt và hợp lệ | Thành viên đề xuất, trưởng nhóm áp dụng/khôi phục | Old UC-07; US-17/18; FR-34; NFR-12; hợp đồng §4/5 tương thích chính sách phê duyệt |
| R-21 | Rà soát chất lượng dữ liệu địa điểm, cập nhật bản ghi kèm nguồn gốc và xem nhật ký thay đổi | Quản trị viên | Old UC-08; US-22; FR-45; NFR-16–NFR-17; phạm vi kế thừa, giao diện quản trị không nằm trong thiết kế ứng dụng chính hiện tại |
| R-22 | Hỗ trợ vai trò phó nhóm và việc bổ nhiệm/thu hồi phó nhóm tường minh, thấp hơn thẩm quyền trưởng nhóm | Trưởng nhóm/phó nhóm; quyền gán và quyền của phó nhóm chưa quyết | Hợp đồng §2/3; phạm vi mới; các tác vụ quản lý vai trò chi tiết là đề xuất nháp |

## Quy tắc quan hệ UML

- Liên kết actor thể hiện sự tham gia, không phải quyền thực hiện mọi biến thể của một tác vụ.
- Gom các tác vụ vào một họ tính năng không phải là quan hệ `include`.
- `include` nghĩa là hành vi tái sử dụng bắt buộc; `extend` nghĩa là hành vi bổ sung có điều kiện tại một điểm mở rộng đã xác định. Cả hai đều không có nghĩa là “xảy ra tiếp theo”.
- Lời mời là tùy chọn khi tạo chuyến đi: không biến nó thành một quan hệ include vô điều kiện.
- Đăng ký/đăng nhập từ lời mời phụ thuộc vào trạng thái tài khoản. Quay lại lời mời là một phần của luồng đó; không ngụ ý mọi lần chấp nhận đều tạo tài khoản.
- Mở trang riêng của lịch trình có thể bắt đầu từ thẻ trong chat hoặc từ chế độ xem lịch trình của chuyến đi. Việc này không bắt buộc khi chỉ đọc kết quả nội tuyến.
- Chụm/phóng/kéo thuộc bên trong các luồng khám phá. Chúng không phải actor bên ngoài hay tác vụ cấp cao riêng trong bản nháp này.
- Gửi yêu cầu hệ thống là điểm vào tương tác tái sử dụng cho nhiều mục tiêu, không phải điều kiện tiên quyết buộc người dùng gửi hai yêu cầu riêng.
- Việc tạo và kiểm tra độc lập là hành vi hệ thống bắt buộc để trình bày một kế hoạch hợp lệ. Một kế hoạch được tạo ra không tự động được chốt.
- Phiếu bầu gắn với phiên bản được chọn. Việc trưởng nhóm chốt đòi hỏi đạt ngưỡng, các xác nhận cần thiết từ chủ sở hữu và kiểm tra hợp lệ hiện tại, không chỉ là số phiếu thành công.
- Phiếu bầu không thể ghi đè ràng buộc cứng cá nhân, dù chủ sở hữu chia sẻ hay giữ riêng tư. Thẩm quyền đối với dữ liệu chung phải được đặc tả trước khi vẽ các liên kết actor vô điều kiện cấp quyền đó cho mọi thành viên.
- `/setup` là điểm vào cho dữ liệu cá nhân do chủ sở hữu xác nhận. LLM hỏi/diễn giải; ứng dụng kiểm tra hợp lệ và lưu sau khi rà soát. Chia sẻ theo từng trường là quyết định truy cập, không phải quyền cho người tham gia khác thay đổi giá trị.
- Lưu trữ giữ hội thoại/lịch trình ở chế độ chỉ đọc; việc xem không ngụ ý thẩm quyền chỉnh sửa chuyến đi đã lưu trữ. Việc xóa do trưởng nhóm kiểm soát loại chuyến đi khỏi danh sách của mọi người, không phải xóa vĩnh viễn đã được chứng minh.
- Thanh OK đếm số phê duyệt so với yêu cầu do trưởng nhóm cấu hình cho phiên bản đó. Nó không ngụ ý tự động chốt hay một actor khác.
- QR và link chỉ chuyển tải lời mời; việc mã hóa/giải mã chúng là hành vi nội bộ. Lời mời không hợp lệ hoặc hết hạn thuộc các luồng ngoại lệ.

## Các chính sách cần đặc tả trước khi hoàn thiện sơ đồ

Danh mục có thể chứa các tác vụ này mà không giả vờ rằng chính sách chi tiết đã được chốt:

- Nội dung khám phá cho khách và hành vi liên kết tài khoản.
- Quyền của phó nhóm/bổ nhiệm/thu hồi và các quyền mời/thu hồi/loại/chuyển giao/bỏ lưu trữ còn lại. Thẩm quyền của trưởng nhóm với cấu hình số phiếu phê duyệt và xóa khỏi danh sách chung, quyền đổi tên của trưởng nhóm và phó nhóm, và lưu trữ chỉ dành cho trưởng nhóm đã được chốt.
- Chấp nhận chuyển giao, thời hạn lời mời, lưu giữ khi xóa và hành vi link trực tiếp. Quyền truy cập chỉ đọc khi lưu trữ và việc xóa khỏi danh sách của mọi người đã được chốt.
- Rà soát biểu mẫu nhập `/setup` đề xuất và hành vi chia sẻ theo từng trường với người tham gia.
- Thẩm quyền chốt các thay đổi dữ liệu chung. Thành viên có thể đề xuất yêu cầu, nhưng việc gửi tự nó không phải là sự cho phép chốt.
- Cử tri bỏ phiếu và tác động của việc bỏ phiếu trắng/thay đổi thành viên hoặc đổi phiếu/ngưỡng trong lúc bỏ phiếu. Giao diện số phiếu phê duyệt tuyệt đối đã được chốt.
- Công bố kết quả công khai khi có thay đổi đồng thời, hủy hoặc thử lại; không yêu cầu cũ nào được âm thầm thay thế kế hoạch hiện tại.
- Cách người dùng nói “cập nhật dữ liệu đầu vào” tạm được hiểu là cập nhật dữ liệu lập kế hoạch liên quan đến thành viên; điều kiện này vẫn được giữ trong hợp đồng.

Danh mục chi tiết là sản phẩm tiếp theo. Bản ánh xạ này không cho phép thay đổi sơ đồ đang dùng hay báo cáo.
