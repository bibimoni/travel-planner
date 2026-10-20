# UC-09-0002: Đăng chuyến đi tham khảo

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

    TN->>UI: Chọn chuyến đi đã kết thúc để đăng làm chuyến đi tham khảo và xác nhận
    UI->>API: Gửi yêu cầu đăng
    API->>DB: Kiểm tra chuyến đi đã kết thúc
    alt Chưa kết thúc
    API-->>UI: Từ chối: chỉ đăng chuyến đi đã kết thúc
    UI-->>TN: Hiển thị lý do
    else Đã kết thúc
    API->>DB: Công bố chỉ địa điểm, thứ tự và thời gian
    API->>DB: Loại bỏ thành viên, tin nhắn và yêu cầu riêng tư khỏi bản công bố
    API-->>UI: Xác nhận đã đăng chuyến đi tham khảo
    UI-->>TN: Hiển thị chuyến đi tham khảo đã đăng
    end
```
