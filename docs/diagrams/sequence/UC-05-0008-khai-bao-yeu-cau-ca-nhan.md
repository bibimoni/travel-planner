# UC-05-0008: Khai báo yêu cầu cá nhân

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

    KDL->>UI: Mở khai báo riêng tư qua yêu cầu hệ thống
    UI->>API: Gửi yêu cầu khai báo
    API->>DB: Nạp hồ sơ sở thích dùng chung và yêu cầu của hội thoại
    DB-->>API: Trả dữ liệu nạp sẵn
    API->>AI: Diễn giải và chuẩn hóa yêu cầu cá nhân
    AI-->>API: Trả giá trị đã diễn giải
    API-->>UI: Hiển thị giá trị cho chủ sở hữu xem lại
    KDL->>UI: Xem lại, chỉnh sửa và chọn chia sẻ từng trường
    UI->>API: Gửi bản khai báo
    API->>API: Kiểm tra bản khai báo hợp lệ
    alt Không hợp lệ
    API-->>UI: Báo lỗi cho chủ sở hữu
    UI-->>KDL: Hiển thị lỗi và yêu cầu sửa lại
    else Hợp lệ
    API->>DB: Lưu yêu cầu cá nhân và mức chia sẻ từng trường
    DB-->>API: Xác nhận đã lưu
    API-->>UI: Xác nhận khai báo thành công
    UI-->>KDL: Hiển thị xác nhận
    end
```
