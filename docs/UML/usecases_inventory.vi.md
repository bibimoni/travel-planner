# Danh mục use case chi tiết — bản nháp chờ review

> **ĐÃ ĐƯỢC THAY THẾ — không sử dụng.** Tài liệu này mô tả danh mục 67 tác vụ
> cũ và mô hình "chuyến đi" cũ. Từ 2026-10-20 nó được thay bằng
> [usecases_inventory.md](usecases_inventory.md) (66 use case thuộc 10 họ),
> tuân theo [hợp đồng use case](usecases_contract.md) và
> [`CONTEXT.md`](../../CONTEXT.md). Chỉ giữ lại để tra cứu lịch sử.

Đây là một đề xuất phân rã, không phải danh mục cuối cùng đã được duyệt hay bằng chứng về việc đã triển khai. Nó tuân theo [hợp đồng](usecases_contract.md) và [ánh xạ yêu cầu → UML](requirements_to_uml.md).

Dưới đây liệt kê **67 tác vụ chi tiết**: **64 tác vụ của ứng dụng chính và 3 tác vụ quản trị kế thừa**. Phần thảo luận UI hiện tại tập trung vào ứng dụng chính; các use case quản trị được giữ lại để phủ báo cáo, không phải yêu cầu thiết kế màn hình quản trị ngay bây giờ. Con số này không phải chỉ tiêu. ID tuần tự chỉ là tạm thời cho đến khi thứ tự và danh mục được review. Các tiêu đề họ (family) chỉ để tổ chức tác vụ, không phải use case bổ sung.

Các ứng viên quản lý phó nhóm được thêm vào cuối dưới dạng UC-66/67 để bản nháp này tiếp tục tăng dần mà không âm thầm đánh số lại các tham chiếu review hiện có. Vị trí của chúng có thể được điều chỉnh khi thứ tự danh mục được duyệt.

## Cách đọc các bảng

- **G:** người dùng chưa đăng nhập / khách.
- **K:** Khách du lịch.
- **I:** Người được mời.
- **M:** Thành viên (người tham gia); bao gồm trưởng nhóm/phó nhóm khi đóng vai người tham gia.
- **L:** Trưởng nhóm.
- **D:** Phó nhóm; quyền được ủy quyền chính xác vẫn là đề xuất.
- **A:** Quản trị viên.
- **\*:** thẩm quyền của actor là đề xuất hoặc chưa được đặc tả đầy đủ; chưa chuyển thành quyền vô điều kiện trong sơ đồ.
- **TBD:** chính sách chưa giải quyết, không phải actor mới.

`R-*` tham chiếu tới tài liệu ánh xạ, nơi nêu các nguồn US/FR/NFR gốc và phần bổ sung từ hợp đồng. Với chuyến đi một người, người tạo đồng thời giữ vai trò người tham gia và trưởng nhóm. Mỗi tác vụ sau này cần một đặc tả chi tiết; cột hoàn thành chỉ cho biết ranh giới, không phải kịch bản đầy đủ.

## A. Truy cập tài khoản — thiếu trong tám họ ban đầu

| ID | UC chi tiết | Actor | Kết quả quan sát được | Ánh xạ |
| --- | --- | --- | --- | --- |
| UC-01 | Đăng ký tài khoản bằng email | G | Tài khoản được thiết lập; ngữ cảnh lời mời được giữ lại khi áp dụng. | R-01 |
| UC-02 | Đăng nhập bằng email và mật khẩu | G | Người dùng được xác thực và quay lại điểm vào dự định. | R-01 |
| UC-03 | Đăng nhập bằng Google | G | Truy cập tài khoản Google hoàn tất và quay lại điểm vào dự định. | R-01 |
| UC-04 | Đăng xuất | K | Phiên ứng dụng hiện tại kết thúc; không còn truy cập chuyến đi riêng tư qua phiên đó. | R-01 |
| UC-05 | Khôi phục mật khẩu | G | Chủ tài khoản mật khẩu có thể thiết lập thông tin xác thực mới qua luồng khôi phục đã xác minh. | R-01 |
| UC-06 | Khám phá ứng dụng trước khi đăng nhập | G | Người dùng khám phá nội dung công khai được phép mà không có quyền truy cập chuyến đi riêng tư. Nội dung cụ thể cho khách TBD. | R-01 |

Lỗi từ nhà cung cấp Google, thông tin xác thực không hợp lệ và đăng ký từ lời mời là các nhánh của luồng, không phải UC riêng. Liên kết tài khoản không được thêm ở đây vì chính sách chưa được giải quyết.

## B. Hồ sơ dùng lại — old UC-01

| ID | UC chi tiết | Actor | Kết quả quan sát được | Ánh xạ |
| --- | --- | --- | --- | --- |
| UC-07 | Thiết lập hồ sơ sở thích ban đầu | K | Sở thích, điều không thích và giới hạn cá nhân dùng lại được đã được lưu, gồm cả các câu hỏi được phép bỏ qua. | R-02 |
| UC-08 | Cập nhật hồ sơ sở thích dùng chung | K | Hồ sơ dùng lại của chủ sở hữu được cập nhật mà không âm thầm thay đổi dữ liệu chuyến đi đã xác nhận. | R-02, R-07 |

Đọc các giá trị hồ sơ hiện có là một phần của việc cập nhật chúng; bản nháp này không tạo UC xem hồ sơ riêng chỉ để tăng số lượng.

## C. Không gian chuyến đi — old UC-02 cùng các thao tác mới được xác nhận

| ID | UC chi tiết | Actor | Kết quả quan sát được | Ánh xạ |
| --- | --- | --- | --- | --- |
| UC-09 | Tạo chuyến đi | K | Không gian làm việc mới tồn tại trước mọi tin nhắn chat hay lịch trình; người tạo trở thành trưởng nhóm. | R-03 |
| UC-10 | Xem và mở lại chuyến đi | K/M | Người dùng tìm thấy chuyến đi mình được truy cập và tiếp tục không gian làm việc của nó. | R-03 |
| UC-11 | Đổi tên chuyến đi | L, D | Việc đổi tên bởi trưởng nhóm hoặc phó nhóm được lưu. Thẩm quyền đổi tên đã chốt 2026-10-07: trưởng nhóm và phó nhóm. | R-04 |
| UC-12 | Lưu trữ chuyến đi | L | Chuyến đi rời khỏi chế độ xem đang hoạt động nhưng vẫn truy cập được ở chế độ chỉ đọc đối với người tham gia được phép. Thẩm quyền lưu trữ đã chốt 2026-10-07: chỉ trưởng nhóm; bỏ lưu trữ vẫn TBD. | R-04 |
| UC-13 | Xóa chuyến đi | L | Việc xóa do trưởng nhóm kiểm soát loại chuyến đi khỏi danh sách của mọi người; việc lưu giữ vật lý/hành vi link trực tiếp vẫn TBD, không giả định là xóa vĩnh viễn. | R-04 |

Mô hình này không có việc tự động tạo từ tin nhắn đầu tiên. Rời chuyến đi tách biệt với xóa chuyến đi cho mọi người tham gia. Bỏ lưu trữ không được mặc nhiên coi là đã được duyệt cùng với lưu trữ.

## D. Lời mời — old UC-02, mở rộng với QR

| ID | UC chi tiết | Actor | Kết quả quan sát được | Ánh xạ |
| --- | --- | --- | --- | --- |
| UC-14 | Mời người dùng đã có tài khoản | L/D* | Lời mời được gửi tới tài khoản đã chọn, không phải tư cách thành viên ngay lập tức. | R-05 |
| UC-15 | Tạo và chia sẻ liên kết mời | L/D* | Có sẵn một liên kết mời hợp lệ để chia sẻ. | R-05 |
| UC-16 | Hiển thị và chia sẻ mã QR mời tham gia | L/D* | Có sẵn mã QR quét được chứa lời mời; hiệu lực khớp với lời mời. | R-05 |
| UC-17 | Chấp nhận lời mời tham gia chuyến đi | I | Sau khi xác thực và kiểm tra lời mời, người đó trở thành người tham gia. | R-05, R-01 |
| UC-18 | Từ chối lời mời tham gia chuyến đi | I | Việc từ chối được ghi nhận; người đó không được tính là người tham gia. | R-05 |
| UC-19 | Thu hồi lời mời | L/D* | Lời mời đã thu hồi không còn cấp được tư cách thành viên. | R-05 |

Mở link và quét QR dẫn tới luồng phản hồi lời mời. Đăng ký/đăng nhập là có điều kiện, không bắt buộc lại với mọi người được mời đã xác thực. Lời mời hết hạn/bị thu hồi là các ngoại lệ. Quyền của người vận hành lời mời và chi tiết hết hạn vẫn còn mở.

## E. Tham gia và dữ liệu chuyến đi riêng tư mặc định — old UC-02, mở rộng

| ID | UC chi tiết | Actor | Kết quả quan sát được | Ánh xạ |
| --- | --- | --- | --- | --- |
| UC-20 | Xem thành viên và trạng thái khai báo | M/L/D* | Người dùng thấy trạng thái thành viên/khai báo được phép và các trường chủ sở hữu đã chia sẻ, không thấy các trường giữ riêng tư. Quyền điều phối mức sẵn sàng của phó nhóm vẫn là đề xuất. | R-06, R-07 |
| UC-21 | Rời chuyến đi | M | Việc tham gia kết thúc theo chính sách đã thỏa thuận; xử lý khi trưởng nhóm rời đi TBD. | R-06 |
| UC-22 | Loại thành viên khỏi chuyến đi | L* | Việc loại có thẩm quyền hoàn tất; dữ liệu lập kế hoạch bị ảnh hưởng được rà soát. | R-06 |
| UC-23 | Chuyển quyền Trưởng nhóm | L* | Quyền trưởng nhóm thay đổi mà không chuyển giao hay làm lộ dữ liệu cá nhân. Chính sách chấp nhận TBD. | R-06, R-07 |
| UC-24 | Khai báo và xác nhận yêu cầu cá nhân cho chuyến đi | M | Qua `/setup` riêng tư hoặc tương đương, chủ sở hữu rà soát dữ liệu chuyến đi và lựa chọn chia sẻ từng trường; mã ứng dụng kiểm tra/lưu sau khi xác nhận tường minh. Giao diện rà soát cụ thể là đề xuất. | R-07 |
| UC-25 | Cập nhật yêu cầu cá nhân cho chuyến đi | M | Chủ sở hữu chỉnh sửa/xác nhận dữ liệu chuyến đi và lựa chọn chia sẻ mà không thay đổi hồ sơ dùng lại hay âm thầm thay thế lịch trình; nạp sẵn giá trị hiện có để tránh onboarding lặp lại. Giao diện chỉnh sửa chia sẻ cụ thể là đề xuất. | R-07 |

Việc xác nhận dữ liệu cá nhân thuộc về chủ sở hữu. Chia sẻ nghĩa là hiển thị với người tham gia chuyến đi, không phải công khai trên internet hay được người tham gia khác chỉnh sửa. Một cuộc bỏ phiếu nhóm không thể tăng ngân sách của người khác hay bỏ qua lịch rảnh của họ. `/setup` là điểm vào, không phải UC trùng lặp khác; các ứng viên bổ nhiệm/thu hồi phó nhóm nằm ở mục M bên dưới. Việc cập nhật dữ liệu liên quan đến thành viên theo cách diễn giải có điều kiện trong hợp đồng.

## F. Thảo luận chung và yêu cầu hệ thống riêng tư — trước đây chưa được đặc tả đủ

| ID | UC chi tiết | Actor | Kết quả quan sát được | Ánh xạ |
| --- | --- | --- | --- | --- |
| UC-26 | Gửi tin nhắn cho nhóm chuyến đi | M | Tin nhắn xuất hiện trên dòng thời gian chung mà không tự động thay đổi yêu cầu hay chạy bộ giải. | R-08 |
| UC-27 | Đọc lịch sử hội thoại chuyến đi | M | Người dùng có thẩm quyền đọc thảo luận/kết quả chung và ngữ cảnh yêu cầu riêng của mình, không đọc prompt riêng của thành viên khác. | R-08, R-09 |
| UC-28 | Gửi yêu cầu riêng tới hệ thống | M | Yêu cầu của mình được gửi; mọi kết quả công khai đã hoàn tất do hệ thống viết, nêu tên người yêu cầu mà không làm lộ dữ liệu riêng tư. | R-09 |
| UC-29 | Trả lời câu hỏi làm rõ yêu cầu | M/chủ sở hữu dữ liệu | Dữ liệu mơ hồ hoặc thiếu được giải quyết bởi người có thẩm quyền cung cấp/xác nhận. Chi tiết riêng tư vẫn riêng tư. | R-09, R-13 |
| UC-30 | Hủy yêu cầu đang xử lý | M yêu cầu | Kết quả hủy được báo riêng tư; lịch trình hiện tại không bị âm thầm thay đổi. Chính sách chạy đua khi công bố TBD. | R-10 |
| UC-31 | Thử lại yêu cầu | M yêu cầu | Yêu cầu của mình đã thất bại/bị hủy được gửi lại với trạng thái riêng tư hiển thị; chính sách trùng lặp/công bố lỗi thời TBD. | R-10 |

Hiển thị tiến độ là một phần của vòng đời yêu cầu, không phải UC khác. Lệnh slash/nút là các điểm vào; chúng không cần UC trùng lặp riêng cho từng cơ chế nhập. Sửa/xóa tin nhắn, tệp đính kèm và trả lời theo luồng vẫn là phần thêm chưa được duyệt.

## G. Khám phá và chọn địa điểm — old UC-03

| ID | UC chi tiết | Actor | Kết quả quan sát được | Ánh xạ |
| --- | --- | --- | --- | --- |
| UC-32 | Duyệt và lọc địa điểm gợi ý | M | Người dùng thấy các gợi ý đã xếp hạng, lý do và nguồn; lọc/yêu cầu danh sách khác là các biến thể lặp lại của luồng. Phạm vi cho khách TBD. | R-11 |
| UC-33 | Xem chi tiết địa điểm | M | Người dùng xem vị trí đã biết, giờ mở cửa, chi phí, mức phù hợp và độ không chắc chắn của dữ liệu. | R-11 |
| UC-34 | Thêm địa điểm vào yêu cầu chuyến đi | M* | Địa điểm được chọn là ưu tiên/bắt buộc theo chính sách dữ liệu chung; việc chọn không bảo đảm tính khả thi của lịch. | R-12 |
| UC-35 | Bỏ địa điểm khỏi danh sách đã chọn | M* | Lựa chọn bị gỡ theo chính sách dữ liệu chung mà không âm thầm sửa lịch trình đang có hiệu lực. | R-12 |
| UC-36 | Đổi mức ưu tiên hoặc bắt buộc của địa điểm | M* | Trạng thái lựa chọn thay đổi theo chính sách dữ liệu chung và được phản ánh trong dữ liệu lập kế hoạch sau đó. | R-12 |

Chọn từ gợi ý hay tự tìm địa điểm là các biến thể điểm vào. Thêm địa điểm trước khi có chuyến đi phải dùng luồng tạo chuyến đi tường minh trước khi chốt; không giữ hành vi tạo ngầm của old UC-03 nếu chưa được duyệt.

## H. Dữ liệu lập kế hoạch, tạo lịch và chẩn đoán — old UC-04

| ID | UC chi tiết | Actor | Kết quả quan sát được | Ánh xạ |
| --- | --- | --- | --- | --- |
| UC-37 | Xem và xác nhận yêu cầu chung đã diễn giải | Người xác nhận có thẩm quyền TBD | Ngày/điểm đến/yêu cầu chung đã diễn giải nhận được xác nhận có thẩm quyền, không giả định sự đồng thuận. | R-13 |
| UC-38 | Đề xuất và cập nhật yêu cầu chung của chuyến đi | M đề xuất; thẩm quyền chốt TBD | Đề xuất sửa dữ liệu chung được ghi nhận và chỉ được chốt theo chính sách thẩm quyền đã thỏa thuận. | R-13 |
| UC-39 | Yêu cầu tạo các phương án lịch trình | M | Dữ liệu đã xác nhận cho ra các phương án được kiểm tra độc lập hoặc kết quả thất bại/không khả thi tường minh; không tự động chốt. | R-14, R-09 |
| UC-40 | Yêu cầu phương án nháp khi chưa đủ khai báo | L; thẩm quyền rộng hơn TBD | Bản nháp dựa trên người tham gia đã xác nhận được gắn nhãn rõ cùng danh sách người bị bỏ sót và không thể bỏ qua điều kiện tiên quyết để chốt. | R-14 |
| UC-41 | Xem nguyên nhân không lập được lịch và cách điều chỉnh | M | Người dùng hiểu các xung đột được hỗ trợ và đề xuất nới lỏng mà không làm lộ dữ liệu riêng tư; chủ sở hữu phải xác nhận việc đổi giới hạn riêng. | R-14, R-13 |

Tạo nhiều vùng/ngày hoặc chặng qua đêm là biến thể dữ liệu trong việc tạo lịch. Trích xuất của LLM, công việc của bộ giải và kiểm tra độc lập vẫn là các bước bắt buộc/nội bộ khi áp dụng, không phải UC của actor bên ngoài. Các UC yêu cầu/làm rõ chung đặc tả hành vi tương tác dùng chung, không phải thêm một tin nhắn phải đứng trước mọi yêu cầu tạo lịch.

## I. Xem, chọn và phê duyệt lịch trình — old UC-05/06, mở rộng

| ID | UC chi tiết | Actor | Kết quả quan sát được | Ánh xạ |
| --- | --- | --- | --- | --- |
| UC-42 | Xem phương án lịch trình trong hội thoại | M | Người dùng đọc tóm tắt/thẻ kế hoạch nội tuyến trong hội thoại chung. | R-15 |
| UC-43 | Khám phá chi tiết lịch trình và bản đồ | M | Người dùng mở trang riêng và xem các ngày, điểm dừng, thời gian và tuyến đường; gồm các tương tác kéo/thu phóng/đánh dấu. | R-15 |
| UC-44 | Lưu phương án để xem xét | M | Một phương án được lưu để so sánh sau mà không trở thành lịch trình đang có hiệu lực. | R-15 |
| UC-45 | So sánh các phương án lịch trình | M | Các phương án đã chọn được so sánh về tuyến/thời gian/chi phí và thông tin phù hợp an toàn của thành viên. | R-15 |
| UC-46 | Yêu cầu kết hợp các phương án | M | Các phần đã chọn trở thành yêu cầu lập kế hoạch mới, tạo ra phương án mới đã kiểm tra thay vì kế hoạch dán ghép chưa kiểm tra. | R-15, R-14 |
| UC-47 | Thiết lập quy tắc xác nhận của chuyến đi | L | Trưởng nhóm cấu hình số phê duyệt cần có. Thay đổi quy tắc trong lúc bỏ phiếu và chi tiết cử tri vẫn TBD. | R-16 |
| UC-48 | Bình chọn xác nhận một phiên bản lịch trình | M | Người tham gia đủ điều kiện bấm OK trên một phiên bản được đề xuất; mỗi người được tính tối đa một lần cho mỗi phiên bản. Chi tiết đổi phiếu/từ chối TBD. | R-16 |
| UC-49 | Xem trạng thái xác nhận lịch trình | M | Thanh phê duyệt của phiên bản hiển thị số hiện tại/yêu cầu và số phiếu còn thiếu, ví dụ 2/3 và cần thêm 1; đạt đủ số không tự động chốt. | R-16 |
| UC-50 | Chốt phiên bản lịch trình | L | Khi dữ liệu cần thiết đã xác nhận, đủ phiếu và kiểm tra hợp lệ còn hiệu lực, phiên bản được chọn trở thành lịch trình có hiệu lực. | R-16, R-17 |

Xem nội tuyến và khám phá trên trang riêng là hai tác vụ người dùng tách biệt. Các cử chỉ là bước tương tác chi tiết bên trong UC-43. Việc chốt là tường minh ngay cả khi đã đạt ngưỡng phiếu. Bỏ phiếu cho một phiên bản không được nhầm với xác nhận dữ liệu riêng tư của ai đó.

## J. Theo dõi và thực hiện chuyến đi — old UC-06

| ID | UC chi tiết | Actor | Kết quả quan sát được | Ánh xạ |
| --- | --- | --- | --- | --- |
| UC-51 | Theo dõi tiến độ và điểm tiếp theo | M | Người dùng thấy tiến độ hiện tại/trạng thái sớm-muộn và điểm dừng tiếp theo; cập nhật thời gian/vị trí và xác nhận tín hiệu không chắc chắn là hành vi của luồng. | R-18 |
| UC-52 | Mở hướng dẫn hoặc dịch vụ di chuyển cho chặng tiếp theo | M | Điểm đầu-cuối/phương tiện đúng được chuyển tới các liên kết dẫn đường hoặc dịch vụ di chuyển sẵn có. | R-18 |
| UC-53 | Xem thông tin liên hệ hoặc đặt dịch vụ của địa điểm | M | Có thể truy cập điện thoại/liên kết chính thức/đặt chỗ nếu có; dữ liệu thiếu được nêu rõ. Không thêm việc thực hiện đặt chỗ vào phạm vi. | R-18 |
| UC-54 | Xuất và chia sẻ lịch trình | M | Người dùng có thẩm quyền xuất/chia sẻ lịch trình dự định, gồm iCalendar nếu được hỗ trợ. Chính sách hiển thị liên kết bên ngoài TBD. | R-17 |
| UC-55 | Xem lịch trình ngoại tuyến | M | Lịch trình ngoại tuyến đã có trước đó đọc được cùng phiên bản/trạng thái đã lưu. | R-17 |
| UC-56 | Ghi khoản chi đã thanh toán | M | Khoản chi được ghi vào chuyến đi để phân bổ theo quy tắc đã thỏa thuận; ứng dụng không thực hiện thanh toán. | R-19 |
| UC-57 | Xem phần chi phí và đối chiếu dự toán | M | Người dùng thấy tổng chi phí được phép và phần phân bổ của mình so với ước tính. Ranh giới dữ liệu riêng tư vẫn áp dụng. | R-19 |

Việc mở lịch trình chi tiết phục vụ cả chuẩn bị và thực hiện; không tạo UC xem chi tiết trùng lặp chỉ vì chuyến đi đã bắt đầu.

## K. Điều chỉnh và lịch sử — old UC-07

| ID | UC chi tiết | Actor | Kết quả quan sát được | Ánh xạ |
| --- | --- | --- | --- | --- |
| UC-58 | Đề xuất điều chỉnh lịch trình đang có hiệu lực | M | Yêu cầu điều chỉnh được đánh giá cho phần còn lại của chuyến đi; đường không đổi điểm dừng và đổi điểm dừng gọi kiểm tra/giải phù hợp. | R-20 |
| UC-59 | Xem khác biệt của phương án điều chỉnh | M/L | Người dùng xem chính xác điều gì đã thay đổi so với phiên bản đang có hiệu lực. | R-20 |
| UC-60 | Áp dụng phiên bản lịch trình điều chỉnh | L | Bản thay thế đã duyệt và hợp lệ trở thành có hiệu lực; các phiên bản trước vẫn truy vết được. | R-20, R-16 |
| UC-61 | Xem lịch sử phiên bản và quyết định | M/L | Người dùng đọc các phiên bản trước, quyết định và ghi nhận người thay đổi được phép xem. | R-20 |
| UC-62 | Khôi phục một phiên bản lịch trình cũ | L | Một phiên bản cũ đã chọn được kiểm tra so với tiến độ/dữ liệu hiện tại và theo chính sách phê duyệt trước khi có hiệu lực trở lại. | R-20, R-16 |

Không tự động thay thế lịch. Khôi phục một phiên bản không phải đường vòng qua kiểm tra hợp lệ hay quy tắc phê duyệt hiện hành. Việc dùng lại phiếu cũ sau khi tiến độ/dữ liệu thay đổi không được giả định.

## L. Quản trị dữ liệu địa điểm — old UC-08

| ID | UC chi tiết | Actor | Kết quả quan sát được | Ánh xạ |
| --- | --- | --- | --- | --- |
| UC-63 | Rà soát dữ liệu địa điểm | A | Quản trị viên tìm các bản ghi theo độ tin cậy/trạng thái cập nhật và xem các trường mâu thuẫn hoặc thiếu. | R-21 |
| UC-64 | Cập nhật và xác minh dữ liệu địa điểm | A | Các thay đổi có nguồn và có thẩm quyền được ghi kèm lý do, nguồn gốc và mức không chắc chắn phù hợp; nguồn thiếu/không hợp lệ không thể giả làm dữ liệu đã xác minh. | R-21 |
| UC-65 | Xem nhật ký cập nhật dữ liệu địa điểm | A | Quản trị viên xem được nguồn, người sửa, thời gian và lý do gắn với các thay đổi dữ liệu địa điểm. | R-21 |

Làm mới nguồn và sửa tay là các biến thể luồng trừ khi một quy trình nhập riêng được duyệt sau này. Quản lý tài khoản quản trị được nhắc chung chung ở nơi khác trong báo cáo nhưng không được old UC-08 hay hợp đồng chi tiết hiện tại đặc tả; cần rà soát phạm vi riêng thay vì bịa ra thao tác ở đây.

## M. Quản lý vai trò phó nhóm — vai trò mới được yêu cầu

Vai trò phó nhóm đã được xác nhận, nhưng các tác vụ bổ nhiệm/thu hồi dưới đây và thẩm quyền chi tiết là đề xuất nháp. Quyền khuyến nghị là quản lý lời mời và điều phối mức sẵn sàng của thành viên, không gồm chốt lịch của trưởng nhóm, đổi quy tắc bỏ phiếu hay truy cập dữ liệu chưa chia sẻ.

| ID | UC chi tiết | Actor | Kết quả quan sát được | Ánh xạ |
| --- | --- | --- | --- | --- |
| UC-66 | Bổ nhiệm Phó nhóm | L* | Người tham gia được chọn nhận quyền phó nhóm đã thỏa thuận mà không thay đổi quyền sở hữu/truy cập với yêu cầu riêng tư của bất kỳ ai. Chi tiết gán/chấp nhận TBD. | R-22 |
| UC-67 | Thu hồi quyền Phó nhóm | L* | Quyền phó nhóm bị gỡ trong khi tư cách thành viên thường và quyền sở hữu dữ liệu cá nhân không đổi. Chi tiết thẩm quyền TBD. | R-22 |

Phó nhóm chuyên biệt hóa vai trò người tham gia, không phải vai trò trưởng nhóm. Các thao tác mời được hỗ trợ của phó nhóm được đánh dấu D* ở trên vì bộ quyền đề xuất vẫn cần được duyệt.

## Phạm vi phủ và ranh giới review

- Old UC-01 gốc → B; old UC-02 → C/D/E; old UC-03 → G; old UC-04 → H và các tương tác yêu cầu tái sử dụng ở F; old UC-05 → I; old UC-06 → J và xem lịch trình ở I; old UC-07 → K; old UC-08 → L.
- Truy cập tài khoản được làm rõ mới → A; thảo luận chung thông thường và vòng đời yêu cầu riêng tư → F; quản lý, QR và bỏ phiếu theo cấu hình mở rộng các họ hiện có.
- Mọi yêu cầu ánh xạ cục bộ R-01 … R-22 đều có ít nhất một tác vụ ở trên. Đây là độ phủ nguồn/tác vụ, không phải xác nhận rằng mọi kịch bản chi tiết đã đầy đủ.
- NFR-03–NFR-04, NFR-07–NFR-10 (riêng tư/phân quyền), NFR-12 (bảo toàn phiên bản có hiệu lực), NFR-14–NFR-15, NFR-18 (phản hồi/hủy), NFR-21 (di động), NFR-16–NFR-17 (nguồn gốc/độ không chắc chắn) và NFR-20 (bàn phím/không chỉ dựa vào màu) áp dụng xuyên suốt các đặc tả liên quan. Đó là yêu cầu nghiệm thu, không phải sáu UC bổ sung.
- Các lựa chọn association/include/extend cuối cùng của sơ đồ cần luồng đã được review; danh mục không gán quan hệ chỉ dựa trên thứ tự tác vụ.
- Review ranh giới tác vụ và các quyền đánh dấu sao trước khi thay đổi sơ đồ đang dùng. Review riêng phần trình bày sơ đồ trước khi xuất vào báo cáo.

Tiếp theo: người dùng review danh mục này; sau đó draw.io qua MCP; rồi đặc tả báo cáo và tích hợp sơ đồ. Báo cáo và sơ đồ chưa bị thay đổi bởi bản nháp này.
