# UC-08-0004: Áp dụng đề xuất điều chỉnh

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
    actor TN as Trưởng nhóm
    participant UI as Ứng dụng HarmoTrek
    participant API as Backend
    participant DB as Cơ sở dữ liệu

    TN->>UI: Mở đề xuất điều chỉnh từ hội thoại và xác nhận áp dụng
    UI->>API: Gửi yêu cầu áp dụng
    API->>DB: Kiểm tra người dùng là Trưởng nhóm
    alt Không phải Trưởng nhóm
    API-->>UI: Từ chối: chỉ Trưởng nhóm được áp dụng
    UI-->>TN: Hiển thị lý do
    else Là Trưởng nhóm
    API->>DB: Áp dụng phương án điều chỉnh đã kiểm tra cho phần chuyến còn lại
    API->>DB: Ghi người thực hiện, thời điểm và giữ phiên bản cũ trong lịch sử
    API-->>UI: Xác nhận đã áp dụng
    UI-->>TN: Hiển thị lịch trình đã cập nhật
    end
```
