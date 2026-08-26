# MÔ HÌNH TỐI ƯU LỊCH TRÌNH DU LỊCH

## 1. Vấn đề

Cho một hoặc nhiều người du lịch, các địa điểm, chi phí, khung thời gian và sở thích. Cần tính toán `K >= 1` lịch trình thỏa mãn các ràng buộc, có sự khác nhau và tối đa hóa sự hài lòng của nhóm.

Mô hình được xây dựng theo **địa điểm**. Một địa điểm có thể là điểm tham quan, khách sạn, nhà ga, sân bay, cửa khẩu, đại sứ quán hoặc trung tâm visa.

Nhiều ngày và nhiều quốc gia chỉ là trường hợp tổng quát. Chuyến đi trong một ngày và trong cùng một thành phố là trường hợp `D = 1` và `|C| = 1`.

## 2. Input

Dưới đây là định nghĩa sơ bộ của nhóm chúng em.

Một trạng thái đầu vào là:

`I = (H, P, C, D, M, E, W, Pred, Mand, Exc, theta, G, {B[d]}, S, K, D_min)`

Trong đó:

- `H`: tập những người tham gia chuyến đi.
- `P`: tập các địa điểm.
- `C`: tập các quốc gia.
- `D = {1, ..., D_bar}`: tập các ngày.
- `M`: tập các phương tiện di chuyển.
- `E[d,m]`: các tuyến có thể dùng trong ngày `d` bằng phương tiện `m`.
- `W[i,d]`: các khung giờ của địa điểm `i` trong ngày `d`.
- `Pred`: các quan hệ phải làm trước - sau.
- `Mand`: các địa điểm bắt buộc.
- `Exc`: các cặp địa điểm không thể chọn cùng lúc.
- `theta[h]`: sở thích của người `h`.
- `G`: tổng ngân sách.
- `B[d]`: giới hạn thời gian của ngày `d`.
- `S`: tập các kịch bản bất định.
- `K`: số lịch trình cần trả về.
- `D_min`: độ khác nhau tối thiểu giữa hai lịch trình.

Tập địa điểm được chia thành:

`P = O union B union T union F`

- `O`: điểm tham quan, nhà hàng hoặc hoạt động.
- `B`: nơi lưu trú.
- `T`: nhà ga, sân bay, bến xe hoặc cửa khẩu.
- `F`: đại sứ quán, lãnh sự quán hoặc trung tâm visa.

Mỗi địa điểm có thời gian tham quan, phí, mức mệt mỏi, quốc gia và giá trị sở thích riêng cho từng người:

`v[h,i]` = giá trị của địa điểm `i` đối với người `h`, được tính từ `theta[h]`.

Mỗi tuyến `(i,j)` có thời gian và chi phí phụ thuộc vào giờ khởi hành:

`t[i,j,m](tau)` và `c[i,j,m](tau)`.

## 3. Output

Kết quả là:

`Pi = {pi[k] | k = 1, ..., K}`

Mỗi lịch trình gồm các biến chính:

- `y[i] in {0,1}`: có đi địa điểm `i` hay không.
- `z[i,d] in {0,1}`: địa điểm `i` thuộc ngày `d` hay không.
- `x[i,j,d,m] in {0,1}`: có đi từ `i` đến `j` bằng phương tiện `m` trong ngày `d` hay không.
- `a[i,d]`, `s[i,d]`, `q[i,d]`: thời gian đến, bắt đầu và thời gian ở lại.
- `u[b,d] in {0,1}`: có ngủ tại nơi `b` sau ngày `d` hay không.
- `eta[h,c,d] in {0,1}`: người `h` có mặt tại quốc gia `c` trong ngày `d` hay không.

Trong phiên bản cơ bản, cả nhóm đi cùng một tuyến. Mỗi người vẫn có sở thích, giới hạn mệt mỏi, khả năng tiếp cận và yêu cầu visa riêng.

Việc các thành viên tách ra rồi gặp lại cần thêm biến `x[h,i,j,d,m]`. Đây là phần mở rộng, chưa phải phạm vi chính.

Để so sánh lịch trình `a` và `b`, đặt:

`A[a] = {(i,d) | z[a,i,d] = 1}`

`A[b] = {(i,d) | z[b,i,d] = 1}`

Khi đó:

`JaccardDistance(pi[a], pi[b]) = 1 - |A[a] intersection A[b]| / |A[a] union A[b]|`

và yêu cầu:

`JaccardDistance(pi[a], pi[b]) >= D_min`.

## 4. Hàm mục tiêu

Mức hài lòng đã chuẩn hóa của người `h` là:

`V[h] = (sum over i,d of v[h,i] * z[i,d]) / R[h]`

Gọi `U[d]` là mức hài lòng của nhóm trong ngày `d`, `mu_D` là điểm của ngày tệ nhất và `mu_H` là điểm của người ít hài lòng nhất.

Hàm mục tiêu được chia thành ba mức:

### Mức 0 - Tính hợp lệ

Tất cả ràng buộc cứng phải được thỏa mãn. Ví dụ: không vượt ngân sách, không trễ chuyến bay và không nhập cảnh khi chưa đủ điều kiện visa.

### Mức 1 - Mức hài lòng

`maximize sum over h of omega[h] * V[h] + lambda_D * mu_D + lambda_H * mu_H`

- Thành phần đầu tối đa hóa tổng mức hài lòng.
- `mu_D` tránh một ngày có lịch trình quá kém.
- `mu_H` tránh một thành viên bị bỏ qua.

### Mức 2 - Chi phí phụ

Sau đó hệ thống giảm tổng chi phí, thời gian di chuyển và mức mệt mỏi.

Nhóm không gộp ràng buộc cứng vào điểm sở thích. Một lịch trình sai visa hoặc vượt ngân sách không thể được bù bằng điểm tham quan cao hơn.

## 5. Khả năng của mô hình

Mô hình hỗ trợ:

1. Một người hoặc một nhóm người.
2. Một ngày, nhiều ngày, cùng thành phố hoặc nhiều quốc gia.
3. Sở thích và giới hạn riêng của từng người.
4. Cân bằng mức hài lòng giữa các thành viên.
5. Giờ mở cửa, cuộc hẹn, thời gian chờ và quan hệ trước - sau.
6. Thời gian di chuyển thay đổi theo giờ khởi hành.
7. Ngân sách, giới hạn mỗi ngày, mức mệt mỏi và khả năng tiếp cận.
8. Nơi lưu trú và sự liên tục giữa hai ngày.
9. Nộp visa, chờ xử lý, nhận visa và điều kiện nhập cảnh.
10. Deadline của chuyến bay, cửa khẩu hoặc cuộc hẹn.
11. Kịch bản bất định và lập lại lịch trình khi có thay đổi.
12. Trả về `K` phương án có sự khác nhau rõ ràng.

Do đó, mô hình vẫn áp dụng cho một nhóm bạn đi trong cùng một thành phố. Khác biệt chỉ nằm ở dữ liệu đầu vào, không cần thay đổi mô hình chính.

## 6. Các phương pháp dự kiến so sánh

Mô hình toán học không phụ thuộc vào một phương pháp giải cụ thể. Nhóm sẽ so sánh `MILP`, `CP-SAT`, `ALNS` và các phương pháp kết hợp. Một phương án ứng viên là **ALNS + CP-SAT**.

- `CP-SAT` hoặc `MILP` xử lý ràng buộc cứng, bài toán nhỏ và cận tối ưu.
- `ALNS` là phương pháp tìm kiếm chính cho bài toán lớn.
- `CP-SAT` sửa chính xác một phần lịch trình do `ALNS` chọn.
- Quy hoạch động được dùng cho một số bài toán con nhỏ.

Phương pháp cuối cùng được chọn dựa trên tính hợp lệ, chất lượng lời giải, cận tối ưu và thời gian chạy. Mọi kết quả vẫn được kiểm tra lại bằng một chương trình độc lập trước khi trả cho người dùng.
