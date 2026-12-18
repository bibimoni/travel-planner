# Quy tắc viết báo cáo

Áp dụng cho **toàn bộ báo cáo**, từ Tóm tắt đến Phụ lục.

Mục tiêu là văn báo cáo khoa học tiếng Việt: các đoạn văn liền mạch, câu nối với nhau bằng từ chuyển ý, giọng khách quan. Mỗi khẳng định có nguồn hoặc số liệu.

Bộ quy tắc trước đây dựa trên ASD-STE100. Chuẩn này viết cho tài liệu bảo trì kỹ thuật, nên văn ở Mục 5.2 trở đi bị gãy thành chuỗi câu ngắn lặp chủ ngữ. Bản này thay thế bộ quy tắc đó. Bản này lấy *cách hành văn* của báo cáo mẫu HK251-DAGD1-332. Bản này **không** lấy các khẳng định thiếu nguồn và từ ngữ phóng đại của báo cáo mẫu.

## 1. Đoạn văn

- Đơn vị viết là **đoạn văn**, không phải câu. Mỗi đoạn có 3–6 câu và chỉ nói về một ý chính.
- Câu đầu đoạn là câu chủ đề: câu này nêu ý chính của đoạn. Các câu sau giải thích, dẫn chứng hoặc rút ra hệ quả của ý đó.
- Không viết đoạn chỉ có một câu, trừ câu dẫn vào bảng, hình hoặc danh sách.

## 2. Câu

- Độ dài câu nên thay đổi trong khoảng 15–35 từ. Câu dài quá khoảng 45 từ thì tách thành hai câu. Quy tắc này áp dụng cả cho Chương 1, nơi có câu dài quá 60 từ.
- Gộp các câu ngắn cùng chủ ngữ thành một câu. Có thể nối các vế bằng dấu phẩy, "và", "đồng thời" hoặc dấu chấm phẩy.
- Không để hai câu liền nhau mở đầu bằng cùng một chủ ngữ. Có ba cách thay:
  - đổi chủ ngữ: "Thành phần này", "Hệ thống", "Framework này";
  - đảo cấu trúc câu: "Dữ liệu được Gin API ghi vào PostgreSQL";
  - lược bỏ chủ ngữ khi ngữ cảnh đã rõ.
- Ưu tiên câu chủ động. Câu bị động với "được" vẫn dùng được khi tác nhân không quan trọng, ví dụ "Mọi yêu cầu đều được xác thực".
- Dùng từ nối để nêu quan hệ giữa các câu:

| Quan hệ | Từ nối |
|---|---|
| Liệt kê, thứ tự | Trước hết, Thứ nhất / Thứ hai, Tiếp theo, Cuối cùng |
| Bổ sung | Bên cạnh đó, Ngoài ra, Đồng thời |
| Tương phản | Tuy nhiên, Ngược lại, Trong khi đó |
| Nhân quả | Do đó, Vì vậy, Nhờ đó, Từ đó |
| Cụ thể hoá | Cụ thể, Chẳng hạn, Ví dụ |
| Tổng kết | Tóm lại, Như vậy |

  Không mở đầu mọi câu bằng từ nối. Mỗi đoạn chỉ cần 1–3 từ nối.

## 3. Giọng văn và xưng hô

- Các cách gọi cố định:
  - "Nhóm": tác giả, khi nói về việc nhóm đã làm hoặc đã chọn. Ví dụ: "Nhóm chọn Rust vì…".
  - "Đồ án" hoặc "đề tài": công trình.
  - "HarmoTrek": hệ thống.
  - Không dùng "chúng tôi", trừ Lời cam đoan và Lời cảm ơn.
- Được viết câu quyết định của nhóm khi câu đó có lý do kèm nguồn. Ví dụ: "Nhóm chọn Go vì goroutine tốn ít tài nguyên~\cite{effective-go}".
- Không viết nhận định hay dự đoán không có nguồn, như "nhóm đánh giá", "nhóm kỳ vọng", "hứa hẹn". Xoá câu đó.
- Không dùng từ đánh giá khi không có số liệu hoặc nguồn. Ví dụ: "vượt trội", "tuyệt đối", "triệt để", "mạnh mẽ", "mượt mà", "gọn", "nhẹ", "hiện đại". "Tối ưu" cũng thuộc nhóm này khi dùng làm lời khen, ví dụ "giao diện tối ưu". "Tối ưu" vẫn dùng được khi là thuật ngữ, ví dụ "bài toán tối ưu". Thay từ đánh giá bằng sự thật kiểm chứng được.
  - Sai: "Next.js cho hiệu suất tải trang vượt trội."
  - Đúng: "Server Components giảm lượng JavaScript mà trình duyệt phải tải~\cite{…}."
- Không dùng ẩn dụ, như "ở biên", "linh hồn của", "lấp đầy khoảng trống".
- Không viết "sẽ cập nhật" hoặc "sẽ bổ sung". Để trống phần chưa có. Chỉ Mục Hướng phát triển và Kế hoạch thực hiện được nói về việc làm trong tương lai.

## 4. Danh sách gạch đầu dòng

- Chỉ dùng gạch đầu dòng khi các ý song song và độc lập với nhau, ví dụ các ưu điểm hoặc các hạn chế. Viết thành đoạn văn khi các ý có quan hệ nhân quả hoặc trình tự.
- Khi một mục liệt kê mở đầu bằng nhãn in đậm, đặt dấu hai chấm ngay sau nhãn và trong phần in đậm. Trong LaTeX, đổi `\textbf{Tiêu đề.}` thành `\textbf{Tiêu đề:}`. Sau nhãn là 2–3 câu giải thích. Không viết mục chỉ có một mảnh câu.
- Tiêu đề in đậm nêu một sự thật kiểm chứng được.
  - Đúng: "Biên dịch ra mã máy".
  - Sai: "Biên dịch nhanh, triển khai gọn".
- Viết một câu dẫn trước danh sách. Ví dụ: "Go có ba ưu điểm đối với Gin API:".

## 5. Bảng và hình

- Viết một câu dẫn trước mỗi bảng và hình. Câu này nêu bảng hoặc hình trình bày gì, ví dụ "Bảng~\ref{…} so sánh Gin với ba framework backend theo ba tiêu chí."
- Viết một đoạn nhận xét ngắn sau mỗi bảng và hình. Đoạn này nêu điều người đọc cần rút ra, ví dụ lựa chọn nào gần nhất và vì sao nhóm vẫn chọn phương án đã chọn.
- Mỗi ô trong bảng so sánh có nguồn. Nếu không có nguồn, ghi "Không đối chiếu" hoặc "Chưa có nguồn". Không tự chấm Cao/Thấp.

## 6. Cấu trúc chương

Theo template của khoa:

- Không viết đoạn dẫn ngay dưới tiêu đề chương để giới thiệu chương nói về gì, ví dụ "Chương này trình bày…". Mục đầu tiên của chương bắt đầu ngay sau tiêu đề chương.
- Chương 2 đến Chương 7 kết thúc bằng mục **Kết chương**, gồm 1–2 đoạn với ba nội dung:
  1. Tóm tắt những gì chương đã trình bày.
  2. Khẳng định chương đã đáp ứng yêu cầu nào. Ví dụ, Chương 2 đã bao quát đủ nền tảng mà đề tài cần.
  3. Một câu chuyển sang chương sau.
- Chương 3 kết thúc bằng phân tích khoảng trống của các công trình liên quan và vị trí của đề tài.
- Mục Hạn chế ở Chương 8 liên kết từng hạn chế với một hướng phát triển.

## 7. Phần giới thiệu công nghệ (Mục 5.2)

Mỗi công nghệ trình bày theo bốn phần:

1. **Giới thiệu:** Một đoạn có hai ý:
   - công nghệ đó là gì: diễn đạt lại từ tài liệu chính thức, có trích dẫn;
   - HarmoTrek dùng công nghệ đó vào việc gì.
2. **Ưu điểm:** Một danh sách theo Mục 4. Mỗi ưu điểm liên hệ với một nhu cầu cụ thể của HarmoTrek.
3. **So sánh:** Một câu dẫn, một bảng (theo Mục 5) và một đoạn nhận xét.
4. **Lý do lựa chọn:** Một đoạn nêu phương án thay thế gần nhất, lý do nhóm vẫn chọn công nghệ này và cái giá của lựa chọn đó.

## 8. Thuật ngữ

- Một khái niệm có một tên, dùng nhất quán.
- Thuật ngữ chuẩn của ngành giữ tiếng Anh, ví dụ middleware, goroutine, framework. Giải nghĩa tiếng Việt trong ngoặc ở lần dùng đầu tiên.
- Từ mới như "harness" cần được giải nghĩa và trích dẫn ở lần xuất hiện đầu tiên.
- Dùng "nhật ký" cho thứ người dùng thấy hoặc thứ UC ghi lại, ví dụ nhật ký quyết định.
- Dùng "log" khi nói về kiến trúc và vận hành, ví dụ log của hệ thống, Sentry, Loki.

### Tên thành phần cố định

| Tên | Nghĩa |
|---|---|
| Gin API | Máy chủ ứng dụng viết bằng Go và Gin |
| Rust worker | Tiến trình Rust chạy bộ giải và bộ kiểm tra |
| Harness | Tiến trình Pi (TypeScript) nối với nhà cung cấp LLM |
| Hàng đợi Redis | Hàng đợi tác vụ giữa Gin API và Rust worker |

Không dùng "dịch vụ Gin", "dịch vụ Rust" hoặc "dịch vụ tính toán".

## 9. Trích dẫn

- Mỗi khẳng định về công nghệ có trích dẫn tài liệu chính thức hoặc bài báo đã kiểm chứng. Theo template, mọi phần lấy từ nguồn khác hoặc do AI hỗ trợ đều phải có trích dẫn.
- Bài báo arXiv ghi là preprint khi chưa kiểm tra nơi đăng.
- Không dùng từ "ổn định" cho một công nghệ khi chưa có nguồn chứng minh.
- Khi nguồn là tài liệu do chính nhà phát triển công bố, ghi rõ trong câu, ví dụ "Theo tài liệu của FastAPI, …".

## 10. Ví dụ trước và sau khi sửa

### Đoạn giới thiệu (`phan-tich-thiet-ke.tex`, Go và Gin)

**Trước:** 10 câu ngắn, năm câu liền nhau mở đầu bằng "Gin API".

> Go là ngôn ngữ lập trình biên dịch, kiểu tĩnh, có bộ gom rác. Go hỗ trợ xử lý đồng thời bằng goroutine. Gin là framework HTTP viết bằng Go. Gin cung cấp định tuyến, middleware và nhóm route. Gin liên kết dữ liệu JSON vào struct và kiểm tra dữ liệu bằng thẻ khai báo (binding tag). HarmoTrek dùng Gin cho Gin API. Gin API quản lý nhóm, hội thoại, tin nhắn và bình chọn. Gin API xác thực và phân quyền mọi yêu cầu. Gin API gọi Harness và đẩy tác vụ nặng cho Rust worker qua hàng đợi Redis. Gin API truy cập PostgreSQL bằng thư viện pgx.

**Sau:** hai đoạn. Đoạn đầu nói công nghệ là gì, đoạn sau nói HarmoTrek dùng công nghệ vào việc gì. Nội dung và trích dẫn giữ nguyên.

> Go là ngôn ngữ lập trình biên dịch, có kiểu tĩnh và bộ gom rác (garbage collector). Ngôn ngữ này hỗ trợ lập trình đồng thời (concurrency) thông qua goroutine~\cite{go-docs,effective-go}. Gin là một framework HTTP viết bằng Go, cung cấp các chức năng định tuyến, middleware (lớp xử lý trung gian) và nhóm route. Ngoài ra, Gin có thể liên kết dữ liệu JSON vào struct và kiểm tra dữ liệu đó thông qua thẻ khai báo (binding tag)~\cite{gin-docs,gin-binding}.
>
> Trong HarmoTrek, Gin được dùng để xây dựng Gin API, thành phần quản lý nhóm, hội thoại, tin nhắn và bình chọn. Mọi yêu cầu gửi tới Gin API đều được xác thực và phân quyền trước khi xử lý. Bên cạnh đó, Gin API còn điều phối các thành phần khác. Thành phần này gọi Harness (Mục~\ref{sec:gpcn-harness}) và chuyển các tác vụ nặng cho Rust worker qua Hàng đợi Redis (Mục~\ref{sec:gpcn-redis}). Dữ liệu của hệ thống được Gin API đọc và ghi vào PostgreSQL bằng thư viện pgx.

### Một mục ưu điểm

**Trước:**

> **Goroutine tốn ít tài nguyên.** Goroutine là hàm chạy đồng thời trong cùng không gian địa chỉ. Chi phí chỉ hơn việc cấp phát ngăn xếp một chút. Go ghép goroutine lên nhiều luồng của hệ điều hành. Khi một goroutine chờ vào ra, các goroutine khác vẫn chạy. Vì vậy mỗi kết nối SSE của một thành viên tốn ít tài nguyên.

**Sau:**

> **Goroutine tốn ít tài nguyên:** Goroutine là một hàm chạy đồng thời với các goroutine khác trong cùng không gian địa chỉ. Chi phí tạo một goroutine chỉ lớn hơn chi phí cấp phát ngăn xếp một chút. Go phân bổ các goroutine lên nhiều luồng của hệ điều hành, nên khi một goroutine chờ vào/ra thì các goroutine khác vẫn tiếp tục chạy~\cite{effective-go}. Nhờ đó, kết nối SSE mà Gin API giữ cho từng thành viên tốn ít tài nguyên.

### Câu quá dài (Chương 1)

**Trước:** một câu khoảng 80 từ.

> Quy trình thực tế lặp lại một khuôn mẫu quen thuộc đến mức người trong cuộc không còn nhận ra đó là một quy trình: một thành viên xung phong đứng ra tổng hợp, mở ứng dụng bản đồ để ước lượng đường đi, mở một trang đánh giá để chọn quán ăn, mở bảng tính để ghi các khoản chi, đọc ngược lại vài trăm tin nhắn trong nhóm chat để gom mong muốn của từng người, rồi ghép tất cả những mảnh rời rạc đó lại trong đầu thành một lịch trình.

**Sau:** ba câu.

> Trên thực tế, việc lập kế hoạch thường diễn ra theo một khuôn mẫu quen thuộc. Một thành viên đứng ra tổng hợp, lần lượt mở ứng dụng bản đồ để ước lượng đường đi, trang đánh giá để chọn quán ăn và bảng tính để ghi các khoản chi. Người này còn phải đọc lại vài trăm tin nhắn trong nhóm chat để gom mong muốn của từng người, rồi tự ghép các thông tin rời rạc đó thành một lịch trình.

## 11. Phần thiết kế và hiện thực AI

- Tham khảo cách tổ chức của báo cáo mẫu HK251-DAGD1-332. Dẫn người đọc từ vai trò của thành phần đến luồng xử lý, rồi minh họa cấu trúc dữ liệu ở những chỗ cần đối chiếu.
- Trong phần **Thiết kế AI**, giải thích phần việc của LLM, Backend và bộ giải, lý do chọn cách tổ chức prompt và cách các thành phần phối hợp. Có thể nêu tên công cụ như `suggest_itinerary`, `ask_user` và `faq` để mô tả giao diện. Tóm tắt mục đích, ngữ cảnh và đầu ra của bốn nhóm chỉ dẫn, rồi dẫn sang phụ lục. Phụ lục mô tả cách xây dựng agent (tệp cấu hình, cấu trúc prompt, cách kiểm tra) và căn cứ chọn giới hạn; không chép toàn văn prompt. Phần giải thích dài như căn cứ chọn từng giới hạn đặt ở phụ lục, thân bài chỉ giữ bảng giá trị và một đoạn tóm tắt.
- Trong phần **Hiện thực AI**, mô tả từ mã nguồn và cấu hình đang dùng. Dùng sơ đồ cho vòng lặp gọi công cụ, bảng cho trạng thái và trường JSON, cùng một đoạn dữ liệu mẫu khi cần cho thấy cấu trúc thực tế. Nêu rõ điểm kết thúc lượt khi hiển thị biểu mẫu và cách lượt tiếp theo nhận câu trả lời. Phân biệt đầu vào do LLM gửi với bài toán có cấu trúc mà Backend dựng cho Rust worker.
- Khi trình bày AG-UI và SSE, mô tả sự kiện mà Harness tạo, cách Gin API truyền sự kiện và cách giao diện cập nhật nội dung. Viết đầy đủ thuật ngữ ở lần xuất hiện đầu tiên trong báo cáo. Ở các mục sau, dùng tên viết tắt và tham chiếu về mục giải thích nếu cần.
- Ghi rõ phạm vi của từng khẳng định về cấu hình đang dùng, phương án thiết kế và kiểm chứng nghiên cứu. Với JSON minh họa, lấy tên trường từ lược đồ và giá trị mẫu từ dữ liệu kiểm thử khi có. Diễn giải `ready` là đủ điều kiện để gọi lập lịch và `ok` là đã nhận phương án.
