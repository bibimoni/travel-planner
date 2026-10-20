# UC-08-0001: Theo dõi tiến độ chuyến đi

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
    participant GPS as "GPS thiết bị"
    participant DB as Cơ sở dữ liệu

    KDL->>UI: Mở theo dõi tiến độ chuyến đi
    UI->>API: Yêu cầu tiến độ chuyến đi
    API->>DB: Đọc lịch trình đang có hiệu lực
    API->>GPS: Lấy thời gian và vị trí GPS của thiết bị
    GPS-->>API: Trả thời gian và vị trí
    API->>API: Tính tiến độ theo thời gian và vị trí
    API-->>UI: Trả điểm tiếp theo và mức sớm/trễ
    UI-->>KDL: Hiển thị tiến độ
    alt Thành viên đang ở sự kiện đã lên kế hoạch
    UI->>KDL: Mở đường dẫn bản đồ/dịch vụ di chuyển cho chặng tiếp theo nếu có
    else Thành viên không ở sự kiện đã lên kế hoạch
    API-->>UI: Đề xuất phương án thay thế
    UI-->>KDL: Hiển thị đề xuất thay thế
    KDL->>UI: Chuyển sang luồng gửi yêu cầu hệ thống
    end
```
