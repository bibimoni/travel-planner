# UC-03-0004: Rời nhóm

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
    participant DB as Cơ sở dữ liệu

    KDL->>UI: Chọn rời nhóm/hội thoại và xác nhận
    UI->>API: Gửi yêu cầu rời
    API->>DB: Kiểm tra người dùng có đang là Trưởng nhóm
    alt Đang là Trưởng nhóm
    API-->>UI: Yêu cầu chuyển quyền Trưởng nhóm trước khi rời
    UI-->>KDL: Hiển thị yêu cầu chuyển quyền
    else Không phải Trưởng nhóm
    API->>DB: Gỡ người rời khỏi thành viên và thu hồi quyền truy cập
    API->>DB: Loại yêu cầu cá nhân của người rời khỏi đầu vào lập kế hoạch tiếp theo
    API->>DB: Giữ nguyên lịch trình đang có hiệu lực và dữ liệu thành viên khác
    opt Đang rời hội thoại
    API->>DB: Giữ tư cách thành viên trong nhóm gốc
    end
    API-->>UI: Xác nhận đã rời
    UI-->>KDL: Hiển thị xác nhận
    end
```
