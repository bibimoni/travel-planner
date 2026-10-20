# UC-05-0007: Gửi yêu cầu đến hệ thống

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
    participant Notif as Dịch vụ thông báo

    KDL->>UI: Gửi yêu cầu hệ thống bằng lệnh gạch chéo, chỉ mình thấy
    UI->>API: Gửi yêu cầu riêng tư
    API->>DB: Lưu yêu cầu riêng tư
    API->>AI: Diễn giải và yêu cầu chủ xác nhận chỗ chưa rõ
    AI-->>API: Trả câu hỏi làm rõ hoặc đầu vào đã hiểu
    API-->>UI: Hiển thị câu hỏi hoặc xác nhận riêng cho người gửi
    KDL->>UI: Xác nhận đầu vào hoặc trả lời câu hỏi làm rõ
    UI->>API: Gửi xác nhận
    API->>API: Xử lý yêu cầu và báo giai đoạn riêng cho người gửi
    alt Người gửi hủy trong khi xử lý
    KDL->>UI: Hủy yêu cầu đang xử lý
    UI->>API: Gửi yêu cầu hủy
    API->>API: Dừng xử lý, không thay đổi lịch trình đang có hiệu lực
    API-->>UI: Xác nhận đã hủy
    else Xử lý lỗi hoặc kết quả không hoàn thành
    API-->>UI: Báo lỗi và đề nghị thử lại
    KDL->>UI: Thử lại trên nội dung gốc
    UI->>API: Gửi lại yêu cầu
    else Xử lý xong và kết quả hoàn thành
    alt Chỉ người gửi cần kết quả
    API-->>UI: Trả kết quả riêng cho người gửi
    UI-->>KDL: Hiển thị kết quả riêng
    else Cần công bố cho cả nhóm
    API->>DB: Đăng kết quả dưới tên hệ thống kèm tên người gửi, không sao chép yêu cầu riêng
    API->>Notif: Gửi thông báo kết quả cho cả nhóm
    API-->>UI: Xác nhận đã công bố
    UI-->>KDL: Hiển thị kết quả công khai
    end
    end
```
