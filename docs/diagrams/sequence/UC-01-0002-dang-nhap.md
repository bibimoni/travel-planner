# UC-01-0002: Đăng nhập

```mermaid
sequenceDiagram
    actor Khach as Khách
    participant UI as Ứng dụng HarmoTrek
    participant API as Backend
    participant DB as Cơ sở dữ liệu

    Khach->>UI: Nhập email và mật khẩu
    UI->>API: Gửi yêu cầu đăng nhập
    API->>DB: Kiểm tra thông tin đăng nhập
    alt Thông tin đăng nhập sai
    DB-->>API: Không khớp
    API-->>UI: Báo lỗi đăng nhập
    UI-->>Khach: Hiển thị lỗi và yêu cầu nhập lại
    else Thông tin đăng nhập đúng
    API->>DB: Tạo phiên đăng nhập
    DB-->>API: Xác nhận phiên
    API-->>UI: Trả về phiên đăng nhập
    opt Có ngữ cảnh xuất phát cần quay lại
    UI-->>Khach: Trả về ngữ cảnh xuất phát
    end
    UI-->>Khach: Mở màn hình chính
    end
```
