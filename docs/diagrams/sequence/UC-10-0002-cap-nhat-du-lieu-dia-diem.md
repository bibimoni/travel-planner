# UC-10-0002: Cập nhật dữ liệu địa điểm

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
    actor QTV as Quản trị viên
    participant UI as Ứng dụng HarmoTrek
    participant API as Backend
    participant DB as Cơ sở dữ liệu

    QTV->>UI: Chọn địa điểm cần cập nhật
    QTV->>UI: Sửa dữ liệu và nhập nguồn, lý do
    UI->>API: Gửi bản cập nhật
    API->>API: Kiểm tra có nguồn hợp lệ
    alt Thiếu nguồn hợp lệ
    API-->>UI: Từ chối bản cập nhật
    UI-->>QTV: Hiển thị lý do từ chối
    else Có nguồn hợp lệ
    API->>API: Kiểm tra các nguồn có mâu thuẫn
    alt Các nguồn mâu thuẫn
    API->>DB: Đánh dấu trường chưa xác minh
    end
    API->>DB: Lưu bản cập nhật
    API->>DB: Ghi nguồn, thời điểm, người sửa và lý do vào nhật ký thay đổi
    API-->>UI: Xác nhận đã cập nhật
    UI-->>QTV: Hiển thị dữ liệu đã cập nhật
    end
```
