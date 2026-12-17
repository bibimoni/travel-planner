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

## Kết chương
Ở phần **Kết chương**, nêu kết quả chính và yêu cầu mà chương đã giải quyết. Dùng kết quả đó để chuyển sang phần sau nếu hai chương có liên hệ trực tiếp. Trong phần Tổng kết, gắn từng hạn chế với hướng phát triển phù hợp.
