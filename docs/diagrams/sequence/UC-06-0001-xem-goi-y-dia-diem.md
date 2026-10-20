# UC-06-0001: Xem gợi ý địa điểm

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

    KDL->>UI: Gửi yêu cầu gợi ý địa điểm qua yêu cầu hệ thống
    UI->>API: Gửi yêu cầu gợi ý địa điểm
    API->>DB: Đọc hồ sơ sở thích và ràng buộc đã khai
    API->>AI: Xếp hạng địa điểm theo hồ sơ và ràng buộc
    AI-->>API: Trả địa điểm được xếp hạng kèm lý do và nguồn
    API-->>UI: Trả gợi ý địa điểm
    UI-->>KDL: Hiển thị gợi ý kèm lý do và nguồn dữ liệu
    API->>API: Đánh dấu gợi ý là đầu vào tham khảo, không trình bày như lịch hợp lệ
```
