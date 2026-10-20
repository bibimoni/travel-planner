# UC-02-0001: Thiết lập hồ sơ sở thích ban đầu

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
    participant DB as Cơ sở dữ liệu

    KDL->>UI: Trả lời câu hỏi sở thích ban đầu
    opt Còn câu hỏi muốn bỏ qua
    KDL->>UI: Bỏ qua các câu hỏi còn lại
    end
    UI->>API: Gửi hồ sơ sở thích
    API->>AI: Diễn giải và chuẩn hóa các sở thích
    AI-->>API: Trả các trường sở thích đã chuẩn hóa
    API->>DB: Lưu hồ sơ sở thích riêng
    DB-->>API: Xác nhận đã lưu
    API->>DB: Đánh dấu hồ sơ sẵn sàng nạp cho từng hội thoại
    API-->>UI: Xác nhận thiết lập hoàn tất
    UI-->>KDL: Hiển thị hoàn tất
```
