# Cách viết báo cáo HarmoTrek

Hướng dẫn này dùng cho cả báo cáo, từ Tóm tắt đến Phụ lục. Mỗi đoạn nên cho người đọc biết một việc cụ thể, chẳng hạn HarmoTrek dùng công nghệ nào, dùng vào việc gì và vì sao chọn cách đó. Xem cách viết trong [phần Giải pháp công nghệ](../Sections/phan-tich-thiet-ke.tex#L46).

## Viết câu và đoạn

Mỗi đoạn tập trung vào một ý. Nêu ý chính trước, rồi giải thích điều kiện, lý do hoặc hệ quả nếu người đọc cần biết. Một câu có thể đủ để dẫn vào bảng hoặc chốt lý do chọn. Những đoạn mô tả luồng xử lý hay quyết định thiết kế có thể dài hơn nếu mỗi câu bổ sung một thông tin cần thiết.

Viết rõ ai làm gì. Có thể nối hai vế bằng “vì”, “nên” hoặc “còn” khi quan hệ giữa chúng rõ ràng. Tách câu khi chuyển sang thành phần khác hoặc khi nhiều điều kiện khiến câu khó theo dõi. Nếu đoạn đọc gãy vì nhiều câu ngắn cùng nói về một việc, gộp các ý liên quan. Khi cần nhắc lại tên thành phần để tránh nhầm, cứ dùng đúng tên đó.

> HarmoTrek dùng Sentry để phát hiện và phân tích lỗi ứng dụng, còn bộ Grafana theo dõi hoạt động của các container, kể cả Synapse, PostgreSQL và Redis.

Dùng “nhóm” khi nói về việc tác giả đã làm, “đồ án” hoặc “đề tài” khi nói về công trình, và “HarmoTrek” hoặc "hệ thống" khi nói về hệ thống, hạn chế lặp từ. Cách xưng “chúng em" dành cho Lời cam đoan và Lời cảm ơn.

## Giải thích công nghệ và thiết kế

Giới thiệu công nghệ bằng một mô tả ngắn rồi nói ngay vai trò của nó trong HarmoTrek. Chọn ví dụ từ nghiệp vụ hoặc luồng có trong hệ thống. Chi tiết như tên hàm, tham số, cờ cấu hình hay lệnh cài đặt chỉ cần xuất hiện nếu chúng giúp giải thích cách hệ thống hoạt động, một giới hạn hoặc cách tái lập kết quả. Có thể dẫn sang phần hiện thực khi người đọc cần xem cấu hình cụ thể.

> Next.js là framework React để xây dựng ứng dụng web. HarmoTrek dùng App Router và TypeScript cho giao diện web, còn ứng dụng di động dùng React Native.

Dùng danh sách khi cần nêu vài ưu điểm, giới hạn hoặc thành phần song song. Nếu có nhãn, đặt dấu câu trong phần in đậm theo mẫu LaTeX `\textbf{Hỗ trợ TypeScript:}`. Một câu giải thích là đủ nếu đã rõ lợi ích. Với luồng có thứ tự, viết theo từng bước hoặc thành một đoạn nối các bước với nhau.

Sau phần so sánh, nêu lý do chọn gắn với nhu cầu của đồ án. Nhắc đến phương án gần nhất hoặc phần việc phát sinh nếu thông tin đó giúp hiểu quyết định. Có thể đặt lý do chọn ngay sau bảng.

> HarmoTrek chọn PostgreSQL vì cần giao dịch nhất quán cho dữ liệu nghiệp vụ và cấu trúc linh hoạt cho một số thuộc tính địa điểm. MySQL cũng đáp ứng phần lớn các nhu cầu này.

## Viết bảng và dẫn hình

Dùng một câu dẫn ngắn để người đọc biết nên xem gì trong bảng hoặc hình. Đặt tiêu đề bảng phía trên như trong phần so sánh frontend, còn tiêu đề hình phía dưới. Dùng `\ref` để dẫn theo nhãn.

Trong bảng so sánh, đặt tên tiêu chí đủ cụ thể để các ô trả lời cùng một câu hỏi. Viết mỗi ô bằng một cụm hoặc một câu ngắn. Nếu dùng mức “Cao”, “Khá” hay “Hạn chế”, nêu căn cứ ngay trong ô hoặc giải thích thang đánh giá ở câu dẫn. Khi chưa có căn cứ chung để xếp mức, ghi khả năng cụ thể và điều kiện áp dụng. Ví dụ, với Spring Boot, có thể ghi “Có thể dùng luồng ảo từ Java 21 để xử lý nhiều yêu cầu đồng thời”.

## Thuật ngữ và nguồn

Dùng nhất quán các tên thành phần như Gin API, Rust worker, Harness và Hàng đợi Redis. Giữ các thuật ngữ quen thuộc như framework, middleware và goroutine. Giải thích ngắn ở lần xuất hiện đầu tiên nếu người đọc cần biết nghĩa để theo dõi. Dùng “log” khi nói về vận hành hệ thống và “nhật ký” cho nội dung nghiệp vụ như nhật ký quyết định.

Đặt trích dẫn gần câu hoặc ô bảng mà nguồn hỗ trợ. Khi mô tả khả năng của công nghệ, ưu tiên tài liệu chính thức hoặc bài báo đã kiểm chứng. Nếu nhận định về hiệu năng đến từ nhà phát triển, ghi rõ nguồn đó trong câu. Tài liệu tham khảo viết theo dạng IEEE.

Trong phần công nghệ HarmoTrek sử dụng, có thể dẫn một trang tài liệu chính thức cho nhiều tính năng cơ bản nếu trang đó mô tả hoặc dẫn được tới các tính năng đang nói tới. Chẳng hạn, tài liệu Expo SDK có thể dùng chung cho thông báo đẩy, vị trí và chọn tệp. Dẫn thẳng đến trang liên quan khi nhận định phụ thuộc vào phiên bản, hành vi cấu hình, giới hạn, giá, điều khoản hoặc giấy phép. Chẳng hạn, khi nói Pi gửi sự kiện dưới dạng JSONL, dẫn trang mô tả chế độ RPC.
Với phần thiết kế, ko đề cập đến tên công nghệ khi chưa dùng, như Gin API thì là Backend...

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

## Kết chương
Ở phần **Kết chương**, nêu kết quả chính và yêu cầu mà chương đã giải quyết. Dùng kết quả đó để chuyển sang phần sau nếu hai chương có liên hệ trực tiếp. Trong phần Tổng kết, gắn từng hạn chế với hướng phát triển phù hợp.
