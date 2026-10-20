# UC-05-0016: Xóa tin nhắn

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
    actor ACTOR as Khách du lịch / Phó nhóm
    participant UI as Ứng dụng HarmoTrek
    participant API as Backend
    participant DB as Cơ sở dữ liệu

    ACTOR->>UI: Chọn tin nhắn cần xóa và xác nhận
    UI->>API: Gửi yêu cầu xóa tin nhắn
    API->>DB: Kiểm tra loại tin nhắn và quyền xóa
    alt Tin nhắn hệ thống hoặc yêu cầu riêng tư
    API-->>UI: Từ chối: tin hệ thống hoặc yêu cầu riêng tư không thể xóa
    UI-->>ACTOR: Hiển thị lý do
    else Không có quyền xóa
    API-->>UI: Từ chối: tác giả chỉ xóa tin của mình, Phó nhóm/Trưởng nhóm xóa bất kỳ
    UI-->>ACTOR: Hiển thị lý do
    else Có quyền xóa
    API->>DB: Xóa nội dung tin nhắn
    API->>DB: Giữ placeholder tin nhắn đã bị xóa trong lịch sử
    API-->>UI: Xác nhận đã xóa
    UI-->>ACTOR: Hiển thị placeholder trong lịch sử
    end
```
