# Format user story và đặc tả hệ thống cho báo cáo du lịch nhóm

**Phạm vi:** nghiên cứu cách trình bày; **chưa** sửa `report/`, chưa khẳng định sản phẩm đã có mọi chức năng dự kiến. Các phần “đề xuất” dưới đây là cách tổng hợp cho đề tài này, không phải một biểu mẫu bắt buộc của HCMUT.

## Nguồn sơ cấp đã đọc

1. **Một luận văn phần mềm có cấu trúc sát nhu cầu:** Aarni Komonen, *AI-Powered Log Analysis for Test Automation*, Aalto University, 2025, [PDF trong kho của trường](https://aaltodoc.aalto.fi/server/api/core/bitstreams/76111c77-b2f3-4cfb-8acb-a9ec699a0265/content), mục lục tr. 5 và Chương 3 tr. 29–38. Chương *Requirements Engineering* đi từ mục tiêu nghiệp vụ, thu thập/phân tích yêu cầu đến §3.5.1 *User Stories*, §3.5.2 *Functional Requirements*, §3.5.3 *Non-Functional Requirements*. Bảng 4 (tr. 36) liệt kê mã US và phát biểu theo người dùng; Bảng 5 (tr. 37) liệt kê FR, nguồn US và độ ưu tiên; Bảng 6 (tr. 38) trình bày NFR. Chương 4 mới trình bày thiết kế/hiện thực, Chương 5 đánh giá mức đáp ứng yêu cầu. **Đây là một ví dụ thực tế, không phải quy định bắt buộc.** Luận văn dựa vào phỏng vấn; báo cáo của ta không được ngụ ý đã phỏng vấn nếu chưa thực hiện.
2. **Tài liệu học phần đồ án của một khoa CNTT Việt Nam:** [Khoa CNTT, Đại học Duy Tân, “Hướng dẫn viết Product Backlog”](https://kcntt.duytan.edu.vn/tin-tuc-cong-nghe-l9u/huong-dan-viet-product-backlog). Bài giảng nêu các trường tên mục, mô tả (thường là user story), tiêu chí chấp nhận, độ ưu tiên, ước lượng, trạng thái; có bảng backlog mẫu. Đây là hướng dẫn quản trị backlog của một trường, **không phải mẫu quyển báo cáo tốt nghiệp**.
3. **Quy định trình bày của một khoa CNTT:** [Khoa CNTT, Đại học Mở Hà Nội, “Qui định trình bày Đồ án tốt nghiệp…”](https://cms.fit.hou.edu.vn/assets/fc3b2186-3a3c-4c0f-a899-a17338ced071), mục 1.1 (tr. in 1/PDF 6) yêu cầu có nội dung đồ án, tài liệu tham khảo, phụ lục nhưng không ấn định một chương riêng tên “User stories” hoặc khung FR/NFR. [Đề cương ĐATN của khoa](http://www.fithou.edu.vn/Article.aspx?aid=840&cid=11) là **đề cương đăng ký**, khác quyển báo cáo hoàn chỉnh. Trước khi chốt mẫu trình bày, ưu tiên quy định từ chính khoa/GVHD của nhóm.
4. **Phương pháp user story:** [Atlassian, *User Stories With Examples and a Template*](https://www.atlassian.com/agile/project-management/user-stories) định dạng theo *persona + mục tiêu + lợi ích*; user story diễn đạt nhu cầu chứ không thay thế toàn bộ đặc tả kỹ thuật. [Atlassian, *What is Acceptance Criteria?*](https://www.atlassian.com/work-management/project-management/acceptance-criteria) yêu cầu điều kiện chấp nhận cụ thể, kiểm chứng được; phân biệt tiêu chí của một story với *Definition of Done* áp dụng chung.
5. **Chất lượng và kiểm chứng yêu cầu:** [NASA, *How to Write a Good Requirement—Checklist*](https://www.nasa.gov/seh/appendix-c-how-to-write-a-good-requirement) nêu câu yêu cầu rõ, một ý, có điều kiện/độ đo nếu cần, kiểm chứng được, tránh ngôn ngữ mơ hồ và nêu cách làm thay vì kết quả cần có. [NASA, *Requirements Verification Matrix*](https://www.nasa.gov/reference/appendix-d-requirements-verification-matrix/) minh họa mỗi yêu cầu có ID duy nhất, nguồn và phương thức kiểm chứng. NASA là nguồn tham khảo về kỹ nghệ yêu cầu, **không phải chuẩn bắt buộc cho đồ án**. ISO/IEC/IEEE 29148:2018 có thể tra [mục lục/trang giới thiệu chính thức](https://www.iso.org/standard/72089.html), nhưng bản toàn văn không được xác minh trong lượt nghiên cứu này; **không tuyên bố khung bên dưới tuân thủ toàn văn ISO**.

## Đối chiếu với repo tại thời điểm nghiên cứu

- `report/Sections/phan1.tex`, mục **Phạm vi chức năng**, liệt kê sáu nhóm và dẫn mã `FR-01`, `FR-02`, `FR-04`, `FR-04.3`, `FR-06`, `FR-06.3`, `FR-07`, `FR-08`, `FR-09`, nhưng các mã đó **chưa có bảng đặc tả tương ứng** trong những section hiện được `report/main.tex` nạp.
- Mục **Cấu trúc báo cáo** của cùng file **dự kiến** Chương 4 đặc tả hệ thống (FR/NFR/yêu cầu dữ liệu), Chương 5 thiết kế, Chương 6 hiện thực/kiểm thử, Chương 7 đánh giá. Tuy nhiên `report/main.tex` hiện là `article` và nạp các `\section`; chưa có section “Đặc tả hệ thống” tách riêng. Không dùng số chương cố định trước khi thống nhất lại cấu trúc.
- `SPEC_CORE.md` là hợp đồng cho **phần lõi thực nghiệm đã hiện thực**, gồm schema đầu vào/đầu ra, F1–F9, hàm mục tiêu và bộ kiểm tra; **không** đồng nghĩa toàn bộ chức năng Web/AI/chia sẻ/tái hoạch định trong phạm vi sản phẩm đã hiện thực. Không nhầm `F1–F9` (ràng buộc) với `FR-*` (yêu cầu sản phẩm).
- Phạm vi `report/Sections/phan1.tex` loại trừ đặt chỗ, thanh toán, tách nhóm di chuyển độc lập và đoàn trên 20 người có người điều hành; chức năng tái hoạch định ổn định được nêu là hướng phát triển/thiết kế, chưa phải kết quả đã kiểm chứng. Những story liên quan phải thể hiện trạng thái này.

## Format đề xuất cho phần “Đặc tả hệ thống”

1. **Ngữ cảnh, ranh giới và nguồn yêu cầu.** Bài toán, đầu ra, tác nhân (Leader, Member; bộ giải/bộ kiểm tra là thành phần hệ thống, không tự gán làm người dùng), nguồn rút ra yêu cầu (phạm vi, hành trình khách hàng, `SPEC_CORE.md`; phỏng vấn chỉ khi có bằng chứng).
2. **Hành trình và danh mục user story.** Nhóm theo sáu nhóm chức năng đã công bố; bảng ngắn `ID | Vai trò | Tôi muốn… | Để… | Ưu tiên | Trạng thái | FR liên kết`. Chỉ trình bày những story tiêu biểu trong thân bài; phần còn lại có thể ở phụ lục nếu dài.
3. **Đặc tả chi tiết theo chức năng.** Một mục theo FR hoặc theo luồng tương tác quan trọng: mã/tên, mục đích, tác nhân, tiền điều kiện, kích hoạt/đầu vào, luồng chính, nhánh thay thế/lỗi, hậu điều kiện/đầu ra, quy tắc nghiệp vụ, tiêu chí chấp nhận và mã test, liên kết US/F. Không cần lặp toàn bộ luồng cho từng story nếu nhiều story dùng chung chức năng.
4. **Yêu cầu phi chức năng (NFR) và dữ liệu (DR).** Mỗi yêu cầu có mã duy nhất, điều kiện/phạm vi áp dụng, tiêu chí đo/kiểm chứng, nguồn và trạng thái. NFR về hiệu năng **chưa có số đo** thì để trạng thái “ngưỡng cần xác nhận”, không bịa thời gian/độ chính xác. DR nêu cấu trúc, nguồn/giấy phép, provenance, trường tổng hợp, giới hạn tin cậy, schema và quy tắc kiểm tra; dẫn `SPEC_CORE.md` cho phần lõi, không sao chép cả hợp đồng vào thân bài.
5. **Ma trận truy vết và ranh giới đánh giá.** `nhóm phạm vi → US → FR/NFR/DR → F1–F9 (nếu có) → TC → mức chứng cứ`; các giá trị trạng thái tách `đã hiện thực/đã kiểm thử`, `đã đặc tả/chưa kiểm thử`, `dự kiến`, `ngoài phạm vi`. Ghi “chưa có dữ liệu kiểm chứng” khi thiếu, không điền “đạt”.

### Mẫu user story (đề xuất)

| Trường | Nội dung cần điền |
|---|---|
| ID, nhóm, vai trò | `US-xx`, nhóm chức năng, `Leader` hoặc `Member` |
| Story | “Là [vai trò], tôi muốn [mục tiêu] để [lợi ích].” |
| Ưu tiên, trạng thái | Nhất quán toàn báo cáo; mức ưu tiên không tự chứng minh đã hiện thực |
| Tiêu chí chấp nhận | 1–3 điều kiện đầu vào → hành động → đầu ra có thể quan sát; gồm nhánh lỗi quan trọng |
| Truy vết | `FR-xx`, `TC-xx` dự kiến hoặc đã có, `F#` chỉ khi thực sự liên quan |

**Ví dụ minh họa (đề xuất, không tuyên bố UI đã hiện thực):** `US-GROUP-01`: “Là thành viên của nhóm, tôi muốn xem và xác nhận những ràng buộc được trích từ lời mô tả của mình để lịch trình không dựa trên thông tin mà tôi chưa đồng ý.” Chấp nhận: khi bản trích xuất thiếu/không chắc chắn một trường quan trọng, trạng thái trường đó được hiển thị để người dùng sửa hoặc xác nhận; trước khi chuyển dữ liệu tới bộ giải, các trường đầu vào bắt buộc của schema phải được kiểm tra; thông tin chưa xác nhận không được mô tả là đã xác nhận. Mã FR/TC chính xác sẽ chốt sau khi viết bảng đặc tả, không suy ra từ nhãn trong ví dụ.

### Mẫu yêu cầu/luồng chi tiết (đề xuất)

```text
FR-xx — [Tên khả năng]
Nguồn: US-xx / nhóm phạm vi ...        Trạng thái: ...       Ưu tiên: ...
Tác nhân, phạm vi: ...                 Tiền điều kiện: ...
Kích hoạt và đầu vào: ...              Quy tắc nghiệp vụ: ...
Luồng chính: 1) ... 2) ... 3) ...
Luồng thay thế/lỗi: ...                Hậu điều kiện/đầu ra: ...
Tiêu chí nghiệm thu: khi [điều kiện], [hành động], [kết quả quan sát].
Truy vết: F# nếu liên quan; TC-xx; nguồn dữ liệu/schema liên quan.
```

Ví dụ cho **phần lõi**: chức năng kiểm tra lịch trình nhận đầu vào theo `spip-instance/1` và phương án `spip-plan/1`/`spip-output/1`, rồi trả kết quả kiểm tra các ràng buộc áp dụng F1–F9; thử với một kế hoạch vi phạm điều kiện bắt buộc F8 thì phải bị từ chối (chi tiết cách báo lỗi chỉ ghi khi đã chốt giao diện). Đây là phép thử đề xuất dựa trên `SPEC_CORE.md`, không phải cam kết sản phẩm Web đã có giao diện đó.

## Quy tắc biên tập

- Giữ story ở góc nhìn người dùng (“muốn gì/vì sao”); để thuật toán, JSON, API và UI cụ thể sang FR/DR/thiết kế.
- FR là hành vi có thể kiểm tra; NFR là thuộc tính chất lượng hay ràng buộc toàn hệ thống; DR nêu nguồn và bất biến dữ liệu. Tiêu chí chấp nhận là điều kiện quan sát được, không phải kết quả kiểm thử chưa chạy.
- Không tạo hàng loạt user story cho mọi F1–F9: các ràng buộc toán học đặt dưới FR lập/kiểm tra lịch trình; chỉ có story riêng nếu người dùng có mục tiêu độc lập.
- Chưa tìm thấy mẫu HCMUT công khai ấn định bảng user story; ưu tiên biểu mẫu của khoa/GVHD nếu được cung cấp. Các trường trong bảng ở đây là **đề xuất tổng hợp** dựa vào nguồn kể trên và nội dung repo.
