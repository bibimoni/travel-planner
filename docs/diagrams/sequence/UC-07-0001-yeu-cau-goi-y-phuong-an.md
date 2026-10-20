# UC-07-0001: Yêu cầu gợi ý phương án

```mermaid
---
config:
  theme: redux
  look: classic
  fontFamily: '''Open Sans Variable'', sans-serif'
  themeVariables:
    fontFamily: '''Open Sans Variable'', sans-serif'
---
sequenceDiagram
    actor KDL as Khách du lịch
    participant UI as Ứng dụng HarmoTrek
    participant API as Backend
    participant AI as "Dịch vụ AI"
    participant Solver as "Bộ giải"
    participant Checker as "Bộ kiểm độc lập"
    participant DB as Cơ sở dữ liệu

    KDL->>UI: Xem các tham số hiện tại
    UI->>API: Yêu cầu tham số hiện tại
    API->>DB: Đọc yêu cầu cá nhân đã xác nhận
    API-->>UI: Trả tham số hiện tại
    KDL->>UI: Gửi yêu cầu gợi ý phương án qua yêu cầu hệ thống
    UI->>API: Gửi yêu cầu gợi ý phương án
    API->>AI: Diễn giải và xác nhận yêu cầu, tham số
    AI-->>API: Trả yêu cầu đã chuẩn hóa
    API->>Solver: Tạo tập nhỏ phương án khác biệt từ yêu cầu đã xác nhận
    Solver-->>API: Trả các phương án
    API->>Checker: Kiểm tra độc lập từng phương án trên đúng đầu vào
    Checker-->>API: Trả kết quả kiểm tra từng phương án
    alt Tìm được phương án khả thi
    API-->>UI: Trả các phương án hợp lệ kèm giải thích
    UI-->>KDL: Hiển thị các phương án hợp lệ
    else Không tìm được phương án khả thi
    API-->>UI: Thông báo và giải thích lý do không khả thi
    UI-->>KDL: Hiển thị giải thích
    end
```
