# Bản nháp user story — ứng dụng lập lịch trình du lịch

**Mục đích:** bản làm việc để trao đổi và sau đó chuyển phần được duyệt vào `report/`; **chưa** phải đặc tả đã chốt, tài liệu nghiệm thu hay mô tả các tính năng đã hiện thực. Mã `US-01`… dưới đây là mã tạm, chưa thay thế các mã `FR-*` và `F1–F9`. Mỗi tiêu chí chấp nhận nêu **hành vi mong muốn**, không khẳng định ca kiểm thử đã chạy.

**Quy ước stakeholder:** `paper/main.tex` (Introduction; Problem definition §Sets and parameters) mô hình hóa **khách du lịch trong một nhóm cùng đi** (`shared party`, mỗi thành viên là `h ∈ H`), không định nghĩa một danh mục vai trò ứng dụng. Trong các story, **Khách du lịch** là stakeholder chính; **Trưởng nhóm** là vai trò điều phối trong chuyến của cùng stakeholder này, theo `report/Sections/phan2.tex` §Quản trị nhóm. **Quản trị viên hệ thống** phụ trách dữ liệu là stakeholder vận hành lấy từ `report/Sections/thu-thap-yeu-cau-nghiep-vu.tex`, không phải tác nhân được mô hình toán của paper mô tả. LLM, solver, checker và nhà cung cấp dữ liệu là thành phần/nguồn phục vụ hệ thống, không tự biến thành người kể chuyện trong user story.

## Hình dung chung và ranh giới

Ứng dụng hỗ trợ lập chuyến đi cho một người hoặc một nhóm, từ lúc nảy ý định đến khi đang di chuyển. Giao diện bắt đầu từ ô nhập hội thoại; khi cần, hệ thống đưa các trường dữ liệu liên quan ra thành phần giao diện để người dùng xem và chỉnh. Mô hình ngôn ngữ (LLM) hỏi lại điều chưa rõ và tạo yêu cầu có cấu trúc; bộ giải tạo lịch; bộ kiểm tra độc lập đánh giá lịch trước khi ứng dụng hiển thị lịch đó. Hướng kiến trúc bạn nêu là `UI → server → worker harness → worker solver`; harness điều phối bước kiểm tra và cổng `finalize trip`, không đồng nghĩa luồng ứng dụng này đã được hiện thực. Người dùng có thể lưu, so sánh, tham chiếu các lịch trong hội thoại. Trên điện thoại, trưởng nhóm xác nhận tiến độ chung và quyết định áp dụng phương án đổi lịch đã được kiểm tra.

**Trạng thái bằng chứng:** `paper/main.tex` và `SPEC_CORE.md` mô tả bộ giải/bộ kiểm tra trên thực thể có cấu trúc, không chứng minh sẵn giao diện hội thoại, quản trị chuyến đi, theo dõi GPS, API của bên thứ ba hay kiểm chứng toàn chuyến liên vùng có chặng qua đêm. Dữ liệu tại `data/instances/` có thực thể 10 ngày, nhưng không phải bằng chứng sản phẩm đáp ứng mọi chuyến dài hoặc giờ/giá ngoài thực tế luôn chính xác. Các câu dưới đây vì thế là **yêu cầu dự thảo**. Lịch hợp lệ theo dữ liệu đầu vào không đồng nghĩa với việc dữ liệu ngoài đời đã được xác minh.

## 1. Hồ sơ sở thích và khởi tạo chuyến đi

### US-01 — Hình thành hồ sơ sở thích
**Là** khách du lịch mới đăng ký, **tôi muốn** trả lời một số câu hỏi về loại địa điểm và hoạt động mình thích, **để** ứng dụng có điểm khởi đầu khi gợi ý lịch trình.

- **Chấp nhận:** Sau đăng ký, người dùng có thể xem và sửa các lựa chọn đã trả lời; câu hỏi có thể bỏ qua không bị ghi thành câu trả lời xác nhận.
- **Chấp nhận:** Điểm sở thích ước lượng từ câu trả lời được phân biệt với thông tin người dùng đã khai trực tiếp cho từng địa điểm; không trình bày giá trị khởi tạo phổ biến như sở thích đã biết chắc của người đó.

### US-02 — Giữ quyền sửa hồ sơ theo chuyến
**Là** khách du lịch tham gia chuyến đi, **tôi muốn** sử dụng hồ sơ có sẵn nhưng thay đổi lựa chọn và giới hạn cho một chuyến cụ thể, **để** kế hoạch phù hợp hoàn cảnh lần đi này.

- **Chấp nhận:** Khi tham gia chuyến, người dùng biết thông tin nào được lấy từ hồ sơ và có thể xác nhận hoặc sửa trước khi dùng để lập lịch.
- **Chấp nhận:** Việc sửa yêu cầu của chuyến hiện tại không tự ghi đè hồ sơ dùng cho các chuyến sau.

### US-03 — Bắt đầu từ hội thoại
**Là** khách du lịch đang tạo chuyến, **tôi muốn** nhập mong muốn đi đâu, khi nào và cùng ai vào ô hội thoại, **để** bắt đầu lập kế hoạch mà chưa phải điền một biểu mẫu dài.

- **Chấp nhận:** Sau lời nhắn đầu tiên, ứng dụng gắn hội thoại với một chuyến đi có thể quay lại và cho người dùng xem những thông tin đã được hiểu.
- **Chấp nhận:** Nếu chưa đủ ngày đi hoặc điểm xuất phát để lập lịch, ứng dụng hỏi thêm thay vì xuất một lịch mang vẻ đã kiểm tra.

## 2. Party và yêu cầu của từng người

### US-04 — Mời người tham gia chuyến
**Là** khách du lịch giữ vai trò Trưởng nhóm, **tôi muốn** mời người đã có tài khoản hoặc gửi liên kết cho người chưa có tài khoản, **để** cùng họ lập một lịch trình chung.

- **Chấp nhận:** Không cần rời cuộc hội thoại để xem thành viên đã tham gia, lời mời đang chờ và trạng thái khai yêu cầu của từng người.
- **Chấp nhận:** Người được mời chỉ truy cập thông tin của chuyến theo quyền đã cấp; liên kết mời không cho người lạ sửa ràng buộc của thành viên khác.
- **Còn mở:** hình thức hiển thị lời mời (thẻ chuyến đi, nút cạnh ô chat, QR…), thời hạn và quyền của liên kết mời.

### US-05 — Khai yêu cầu trước khi tính cho cả nhóm
**Là** khách du lịch được mời vào nhóm, **tôi muốn** khai hoặc xác nhận thời gian tham gia, ngân sách, khả năng di chuyển và các giới hạn quan trọng của mình, **để** lịch chung không dựa vào giả định của người khác.

- **Chấp nhận:** Người đã có tài khoản có thể dùng lại sở thích lưu sẵn; người chưa có tài khoản có đường vào chuyến và cách khai thông tin cho chuyến này.
- **Chấp nhận:** Giá trị sở thích phổ biến chỉ được dùng làm ước lượng khi thiếu dữ liệu mềm; các giới hạn cứng chưa khai được đánh dấu là chưa biết, không tự đặt bằng giá trị trung bình.

### US-06 — Xem lịch nháp khi party chưa đủ dữ liệu
**Là** khách du lịch giữ vai trò Trưởng nhóm, **tôi muốn** xem một phương án tạm trên dữ liệu của những người đã xác nhận, **để** cả nhóm có thứ cụ thể để bàn trong khi chờ thành viên còn lại.

- **Chấp nhận:** Lịch nháp nếu được hiển thị cũng phải qua bộ kiểm tra trên **đúng tập thành viên và dữ liệu đã dùng**; giao diện ghi rõ ai chưa được tính, dữ liệu nào còn thiếu và không gọi đó là lịch đã xác nhận cho cả nhóm.
- **Chấp nhận:** Khi thành viên mới xác nhận hoặc đổi giới hạn, chứng nhận của phiên bản cũ không được dùng cho phiên bản mới; phải giải và kiểm tra lại trước khi chốt.

## 3. Hội thoại, bộ giải và độ tin cậy của lịch

### US-07 — Làm rõ yêu cầu mơ hồ
**Là** khách du lịch đang lập chuyến, **tôi muốn** ứng dụng hỏi lại khi câu nói của mình có nhiều cách hiểu, **để** bộ giải không tự chọn sai một ràng buộc quan trọng.

- **Chấp nhận:** Trước khi lập lịch, các thông tin có ảnh hưởng đến tính khả thi (ngày, địa điểm bắt buộc, giới hạn cá nhân…) có thể được xem và sửa ở dạng có cấu trúc.
- **Chấp nhận:** Nếu người dùng chưa xác nhận cách hiểu có ảnh hưởng đến ràng buộc cứng, ứng dụng tiếp tục hỏi thay vì âm thầm nới hoặc bỏ ràng buộc.

### US-08 — Nhận lịch đã qua bộ giải và bộ kiểm tra
**Là** khách du lịch, **tôi muốn** lịch được tính từ yêu cầu của chuyến và đi qua bộ kiểm tra độc lập, **để** biết nó có thỏa các điều kiện đã khai hay không.

- **Chấp nhận:** LLM không tự viết một lịch rồi đưa thẳng cho người dùng; mọi phương án dạng lịch định hiển thị phải được tạo/chuẩn hóa thành đầu vào bộ giải và qua bước kiểm tra tương ứng trước khi trả ra.
- **Chấp nhận:** Nếu bộ kiểm tra không thông qua, giao diện không gắn nhãn “khả thi”; thông báo nêu phần nào không đạt hoặc còn thiếu để người dùng quyết định bước tiếp theo.

### US-09 — Điều chỉnh tham số mà vẫn giữ ngữ cảnh chat
**Là** khách du lịch, **tôi muốn** sửa một yêu cầu được đề xuất ngay trong thành phần giao diện đi kèm hội thoại hoặc bằng lời nhắn, **để** thấy kết quả thay đổi mà không phải khai lại từ đầu.

- **Chấp nhận:** Thành phần giao diện hiển thị giá trị sẽ đưa cho bộ giải và phân biệt giá trị người dùng đã xác nhận với giá trị ước lượng.
- **Chấp nhận:** Mỗi lần đổi đầu vào có ảnh hưởng tới lịch làm phát sinh phương án mới; kết quả cũ giữ để tham chiếu nhưng không giữ chứng nhận cho đầu vào mới.
- **Còn mở:** hình dạng cụ thể của thành phần giao diện được sinh trong hội thoại.

### US-10 — Biết khi nào không có lịch khả thi
**Là** khách du lịch trong nhóm, **tôi muốn** biết vì sao không tạo được lịch theo yêu cầu hiện tại, **để** nhóm quyết định điều chỉnh điều kiện nào.

- **Chấp nhận:** Khi bộ giải/bộ kiểm tra không tìm được phương án đủ điều kiện, ứng dụng không thay bằng lịch do LLM bịa ra.
- **Chấp nhận:** Nếu có đề xuất nới điều kiện, ứng dụng nêu điều kiện sẽ đổi, ai bị ảnh hưởng và yêu cầu người có quyền xác nhận trước khi tính lại; không tự nới giới hạn riêng của thành viên.

### US-11 — Lập chuyến nhiều vùng, nhiều ngày
**Là** khách du lịch lập chuyến dài ngày, **tôi muốn** đưa các chặng giữa những vùng khác nhau, kể cả chặng qua đêm, vào cùng một kế hoạch, **để** xem được hành trình liên tục thay vì nhiều lịch rời rạc.

- **Chấp nhận:** Ứng dụng có thể giải các đoạn riêng, nhưng chỉ đưa ra lịch toàn chuyến sau khi kiểm tra lại mốc nối, điểm đến/đi, chỗ nghỉ, ràng buộc và chi phí ở cấp toàn chuyến.
- **Chấp nhận:** Nếu thiếu lịch chạy hoặc giá của một chặng quan trọng, ứng dụng cho biết dữ liệu còn thiếu; không gọi lịch đã ghép là lịch cuối đã kiểm chứng chỉ vì từng đoạn riêng lẻ vượt qua checker.
- **Ranh giới:** đây là yêu cầu mở rộng sản phẩm; checker hiện tại trong `paper/` không chứng minh trọn vẹn chặng tàu/xe/máy bay qua đêm.

## 4. Lưu, đối chiếu và chốt lịch

### US-12 — Lưu và đối chiếu phương án
**Là** khách du lịch trong nhóm, **tôi muốn** lưu các lịch mình quan tâm và đặt chúng cạnh nhau, **để** so sánh địa điểm, thời gian, chi phí dự kiến và mức đáp ứng của từng người.

- **Chấp nhận:** Mỗi lịch lưu giữ phiên bản yêu cầu đầu vào, phiên bản dữ liệu nguồn và kết quả kiểm tra gắn với chính lịch đó.
- **Chấp nhận:** Khi hai lịch dựa trên dữ liệu khác thời điểm hoặc khác thành viên, giao diện cho biết khác biệt này trước khi so sánh chỉ số.

### US-13 — Tham chiếu và kết hợp lịch qua hội thoại
**Là** khách du lịch, **tôi muốn** nói “giữ phần này của A, tham khảo phần kia của B”, **để** tạo phương án mới từ những điểm mình thích ở các lịch đã lưu.

- **Chấp nhận:** Khi “giữ” có thể là bắt buộc hoặc chỉ là ưu tiên, LLM hỏi lại; người dùng xem được những lựa chọn đã được chuyển thành yêu cầu cho bộ giải.
- **Chấp nhận:** Ứng dụng giải và kiểm tra phương án mới; không ghép nguyên hai phần lịch rồi mặc định nó còn khả thi.

### US-14 — Chốt lịch của cả nhóm
**Là** khách du lịch giữ vai trò Trưởng nhóm, **tôi muốn** chốt một phiên bản lịch cho chuyến đi, **để** mọi người biết đâu là kế hoạch chung đang có hiệu lực.

- **Chấp nhận:** `finalize trip` từ chối khi còn thành viên phải tính nhưng chưa xác nhận giới hạn cần thiết, lịch chưa qua bộ kiểm tra cho đúng dữ liệu hiện hành, hoặc mốc nối toàn chuyến chưa được kiểm tra.
- **Chấp nhận:** Phiên bản được chốt và căn cứ kiểm tra của nó được lưu; sửa đầu vào sau đó không âm thầm sửa đè lịch đã chốt.
- **Còn mở:** quy tắc bình chọn/đồng thuận trước khi trưởng nhóm chốt.

## 5. Trong chuyến đi

### US-15 — Bắt đầu và xem tiến độ
**Là** khách du lịch đang tham gia chuyến đi, **tôi muốn** khi chuyến đi bắt đầu được xem bản đồ, điểm kế tiếp và mức sớm/trễ so với lịch, **để** biết nhóm đang ở đâu trong kế hoạch.

- **Chấp nhận:** Giao diện phân biệt giờ kế hoạch, ước lượng hiện tại và thời điểm đã được trưởng nhóm xác nhận; không coi vị trí GPS tự động là bằng chứng cả nhóm đã đến điểm.
- **Chấp nhận:** Nếu không có quyền vị trí hoặc mất mạng, trạng thái đã xác nhận trước đó vẫn xem được khi dữ liệu sẵn có; phần ETA chưa cập nhật phải được đánh dấu, không hiện như dữ liệu mới.

### US-16 — Xác nhận mốc và ghi nhật ký
**Là** khách du lịch giữ vai trò Trưởng nhóm, **tôi muốn** xác nhận nhóm đã đến hoặc rời một điểm, **để** tiến độ chung phản ánh điều đã xảy ra thay vì chỉ dựa vào dự báo trên điện thoại.

- **Chấp nhận:** Mỗi lần xác nhận ghi người thực hiện, thời điểm và mốc chuyến đi; thành viên khác xem được tiến độ được xác nhận.
- **Chấp nhận:** Gợi ý từ vị trí/ETA không tự đổi mốc đã xác nhận hoặc tự kích hoạt thay đổi lịch chung.

### US-17 — Đề xuất thay đổi và áp dụng sau kiểm tra
**Là** khách du lịch trong nhóm, **tôi muốn** báo “đang trễ”, “địa điểm đã đóng cửa” hoặc yêu cầu đổi điểm trong chat, **để** nhận phương án tiếp tục chuyến đi khi thực tế khác kế hoạch.

- **Chấp nhận:** Mọi thành viên có thể đề xuất; phương án thay thế thể hiện phần giữ nguyên và phần thay đổi, chỉ dựa trên phần chuyến chưa hoàn thành và được kiểm tra trước khi trình bày thành lịch có thể áp dụng.
- **Chấp nhận:** Chỉ trưởng nhóm áp dụng phiên bản thay thế cho lịch chung; thành viên khác không thể đổi lịch đang có hiệu lực bằng một lời nhắn.
- **Ranh giới:** chuyển trạng thái trong chuyến đi và tái hoạch định ổn định là năng lực sản phẩm cần phát triển thêm, không suy ra từ việc gọi lại solver tĩnh.

### US-18 — Xem lịch sử và quay lại phiên bản trước
**Là** khách du lịch giữ vai trò Trưởng nhóm, **tôi muốn** xem log thay đổi và chọn lại một lịch cũ khi phù hợp, **để** không mất kế hoạch đã thống nhất nếu phương án mới không còn cần thiết.

- **Chấp nhận:** Log thể hiện ai đề xuất, ai áp dụng, lúc nào và điều kiện nào đã thay đổi; không xóa dấu vết khi chuyển phiên bản.
- **Chấp nhận:** “Quay lại” tạo một phiên bản từ lịch cũ cho **trạng thái hiện tại** rồi kiểm tra lại; không áp dụng nguyên chứng nhận cũ cho các mốc đã qua hoặc dữ liệu đã đổi.

## 6. Dịch vụ bên ngoài và chi phí

### US-19 — Mở dịch vụ phù hợp với chặng di chuyển
**Là** khách du lịch đang di chuyển, **tôi muốn** mở hướng đi bộ hoặc đường dẫn đến dịch vụ di chuyển phù hợp với chặng tiếp theo, **để** thực hiện kế hoạch trên điện thoại mà không phải tra lại điểm đi và điểm đến.

- **Chấp nhận:** Ứng dụng chuyển đúng điểm xuất phát, điểm đến và phương thức đang đề xuất sang bản đồ/dịch vụ tương ứng khi bên thứ ba hỗ trợ; nếu không hỗ trợ thì hiển thị thông tin để người dùng tự tra cứu.
- **Chấp nhận:** Giá mô hình, giá ước lượng từ nhà cung cấp và giá đã thanh toán được ghi nhãn riêng; việc mở link không được coi là đã đặt xe hay xác nhận giá.

### US-20 — Xem cách liên hệ hoặc đặt dịch vụ tại địa điểm
**Là** khách du lịch trong nhóm, **tôi muốn** thấy số điện thoại, trang chính thức hoặc liên kết đặt bàn của địa điểm nếu có, **để** liên hệ nhà cung cấp khi cần.

- **Chấp nhận:** Chỉ hiển thị liên kết/thông tin có nguồn và trạng thái cập nhật; thiếu thông tin thì nói là chưa có, không tạo số điện thoại hoặc link từ suy đoán của AI.
- **Chấp nhận:** Khi người dùng mở liên kết ngoài, ứng dụng không tuyên bố đặt bàn thành công nếu không nhận được xác nhận từ dịch vụ đó.

### US-21 — Ghi chi phí thực tế và chia tiền
**Là** khách du lịch trong nhóm, **tôi muốn** ghi khoản đã thanh toán và xem phần chi phí của mình, **để** cả nhóm đối chiếu dự toán với thực tế và quyết toán sau chuyến đi.

- **Chấp nhận:** Mỗi khoản ghi rõ người trả, số tiền, người cùng chia và cách chia đã chọn; tổng phần được phân bổ khớp khoản chi theo quy tắc làm tròn được thống nhất.
- **Chấp nhận:** Chi phí đã trả không tự thay thế chi phí dự kiến của bộ giải; nếu một khoản mới làm thay đổi ràng buộc ngân sách cho phần còn lại, ứng dụng cần tính/kiểm tra lại trước khi đề xuất lịch mới.
- **Còn mở:** chia đều, theo người dùng dịch vụ hay tỷ lệ tùy chọn; đây là quản lý công nợ, không ngụ ý ứng dụng tự chuyển tiền.

## 7. Vận hành dữ liệu

### US-22 — Cập nhật dữ liệu địa điểm có kiểm soát
**Là** Quản trị viên hệ thống phụ trách dữ liệu địa điểm, **tôi muốn** rà soát và cập nhật giờ hoạt động, phí và thông tin địa điểm từ nguồn được phép hoặc chỉnh sửa thủ công có ghi lý do, **để** lịch mới dùng dữ liệu có nguồn gốc rõ ràng.

- **Chấp nhận:** Mỗi trường quan trọng lưu nguồn, thời điểm kiểm tra/cập nhật và trạng thái xác minh; dữ liệu tổng hợp hoặc ước lượng không mang nhãn quan sát thực địa.
- **Chấp nhận:** Bản cập nhật không âm thầm thay đầu vào của lịch đã lưu; ứng dụng báo khi lịch cũ dựa trên dữ liệu đã thay đổi và yêu cầu kiểm tra lại trước khi dùng để chốt hoặc tái hoạch định.
- **Còn mở:** chu kỳ đồng bộ (ví dụ hằng tuần) phụ thuộc nguồn dữ liệu, quyền truy cập và khả năng vận hành; không ấn định một lịch làm mới cho mọi trường.

## Những quyết định chưa chốt trước khi chuyển vào báo cáo

- **Trải nghiệm và nền tảng:** giao diện tạo/mời party; native iOS/Android hay đa nền tảng với trải nghiệm ưu tiên điện thoại; cơ chế hoạt động khi mất mạng.
- **Hồ sơ và quyền riêng tư:** người chưa có tài khoản giữ quyền tham gia qua link đến mức nào; thông tin ngân sách/giới hạn cá nhân nào hiển thị cho trưởng nhóm.
- **Độ tin cậy ngoài đời:** nguồn giờ tàu/xe/máy bay, giá, giờ mở cửa; chính sách khi dữ liệu thiếu/hết hạn; ngưỡng nào cho phép chốt lịch. Checker chỉ kiểm chứng theo dữ liệu đầu vào nếu chưa có kiểm tra nguồn độc lập.
- **Toàn chuyến dài ngày:** hợp đồng dữ liệu và phép kiểm tra xuyên chặng, qua đêm, việc đổi nơi nghỉ; cách tách bài toán để solver gọi nhiều lần mà vẫn bảo đảm lịch toàn chuyến.
- **Quản trị nhóm/chi phí:** quy tắc biểu quyết khi chốt, các lựa chọn chia tiền, quyền chỉnh/sửa hoặc hủy một khoản chi.
- **Tích hợp:** nhà cung cấp bản đồ, xe, đặt bàn; liên kết ra ngoài hay đặt chỗ trong ứng dụng. Chưa coi đặt xe/đặt bàn/thanh toán là giao dịch do nền tảng thực hiện.

## Đối chiếu tối thiểu với tài liệu hiện có

- `report/Sections/phan1.tex` hiện ghi Web/PWA, chuyến 1–3 ngày và địa bàn thí điểm Hoàn Kiếm; **tầm nhìn người dùng vừa nêu rộng hơn**. Cần sửa đồng bộ các giới hạn đó sau khi chốt phạm vi sản phẩm, không đổi số liệu thực nghiệm trong `paper/` thành cam kết sản phẩm.
- `paper/main.tex`, §“Deployment in the application”, phân biệt FR-02/07/08/09 ở lớp ứng dụng với bộ giải/bộ kiểm tra. Phần chặng nhiều phương thức có mô hình theo từng cung, nhưng giá Grab trong nghiên cứu là mô hình, không phải báo giá trực tiếp; lịch qua đêm và kiểm tra toàn chuyến theo flow mới cần thiết kế riêng.
- `data/instances/` có các trường `places[].values` **theo thành viên** (`v_{hp}`), `party.normalizers`, `party.members`; giá trị sở thích mẫu có trường tổng hợp. Onboarding có thể tạo ước lượng ban đầu, không thể coi các điểm này là sở thích người dùng thực đã đo.
- Một bản `report/Sections/thu-thap-yeu-cau-nghiep-vu.tex` chưa commit đã có user story và use case theo phạm vi khác (ví dụ đăng nhập Google, kéo thả, cộng đồng). Bản nháp này **không sửa hoặc xác nhận** các tính năng đó; chỉ dùng ý tưởng bạn vừa mô tả làm phạm vi viết. Đối chiếu và hợp nhất sau khi bạn duyệt.
