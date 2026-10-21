# Quy tắc viết báo cáo (Mục 5.2 trở đi)

Quy tắc theo tinh thần ASD-STE100, áp dụng cho tiếng Việt. ASD-STE100 chỉ có bản tiếng Anh, nên đây là bộ quy tắc tương đương do nhóm đặt.

## Câu

- Mỗi câu một ý. Tối đa khoảng 20 từ.
- Chủ ngữ rõ ràng. Dùng câu chủ động.
- Không dùng ẩn dụ hoặc tính từ cảm tính ("ở biên", "gọn", "nhẹ", "mượt").
- Tiêu đề ưu điểm nêu một sự thật kiểm chứng được. Ví dụ: "Biên dịch ra mã máy", không phải "Biên dịch nhanh, triển khai gọn".
- Không viết câu nhận định của nhóm ("nhóm đánh giá", "nhóm kỳ vọng", "chưa đo") khi không có trích dẫn. Xóa câu đó.
- Không viết "sẽ cập nhật" hoặc "sẽ bổ sung". Để trống phần chưa có.

## Thuật ngữ

- Một khái niệm có một tên, dùng nhất quán.
- Thuật ngữ chuẩn của ngành giữ tiếng Anh (middleware, goroutine, framework). Ở lần dùng đầu, giải nghĩa tiếng Việt trong ngoặc hoặc trong câu.
- Từ mới như "harness" cần giải nghĩa và trích dẫn ở lần xuất hiện đầu tiên.

## Tên thành phần cố định

| Tên | Nghĩa |
|---|---|
| Gin API | Máy chủ ứng dụng viết bằng Go và Gin |
| Rust worker | Tiến trình Rust chạy bộ giải và bộ kiểm tra |
| Harness | Tiến trình Pi (TypeScript) nối với nhà cung cấp LLM |
| Hàng đợi Redis | Hàng đợi tác vụ giữa Gin API và Rust worker |

Không dùng "dịch vụ Gin", "dịch vụ Rust", "dịch vụ tính toán".

## Phần giới thiệu công nghệ

1. Một đến hai câu: công nghệ là gì. Diễn đạt lại từ tài liệu chính thức. Có trích dẫn.
2. Một câu: HarmoTrek dùng công nghệ đó để làm gì.

## Trích dẫn

- Mỗi khẳng định về công nghệ có trích dẫn tài liệu chính thức hoặc bài báo đã kiểm chứng.
- Bài báo arXiv ghi dạng preprint khi chưa kiểm tra nơi đăng.
- Không dùng từ "ổn định" cho một công nghệ khi chưa có nguồn chứng minh.

## Thuật ngữ: nhật ký và log

- Dùng "nhật ký" khi nói về thứ người dùng thấy hoặc UC ghi lại, ví dụ nhật ký quyết định.
- Dùng "log" khi nói về kiến trúc và vận hành, ví dụ log của hệ thống, Sentry, Loki.
