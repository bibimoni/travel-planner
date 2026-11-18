# UC-01-0001: Đăng ký tài khoản

```mermaid
---
config:
  theme: redux
  look: classic
  fontFamily: '''Open Sans Variable'', sans-serif'
  themeVariables:
    fontFamily: '''Open Sans Variable'', sans-serif'
  themeCSS: ".actor-line { stroke-dasharray: 5 4; }"
---
sequenceDiagram
    actor Khach as Khách
    participant App as Ứng dụng HarmoTrek
    participant API as Gin API
    participant DB as PostgreSQL
    participant Mail as Dịch vụ email

    Khach->>App: Chọn đăng ký bằng email và mật khẩu
    App--)Khach: Hiển thị biểu mẫu kèm ô đồng ý Điều khoản và Chính sách
    Khach->>App: Nhập email, mật khẩu, đánh dấu ô đồng ý và gửi
    App->>API: Gửi thông tin đăng ký và phiên bản điều khoản
    activate API
    API->>API: Kiểm tra định dạng, mật khẩu và ô đồng ý
    API->>DB: Tìm tài khoản theo email
    DB--)API: Kết quả tìm
    alt Không hợp lệ hoặc chưa đồng ý
        API--)App: Lỗi theo từng trường
        App--)Khach: Chỉ rõ lỗi, giữ phần đã nhập để sửa
    else Email đã có tài khoản mật khẩu
        API--)App: Email đã được đăng ký
        App--)Khach: Đề nghị đăng nhập hoặc khôi phục mật khẩu
    else Hợp lệ
        API->>DB: Lưu đăng ký chờ xác minh với mật khẩu đã băm và mã có thời hạn
        API-)Mail: Gửi liên kết xác minh tới email
        API--)App: Đã gửi liên kết xác minh
        App--)Khach: Hướng dẫn mở email để xác minh
    end
    deactivate API
    opt Khách mở liên kết xác minh
        Khach->>App: Mở liên kết xác minh
        App->>API: Gửi mã xác minh
        activate API
        API->>DB: Đọc đăng ký chờ xác minh theo mã
        DB--)API: Đăng ký và trạng thái mã
        alt Mã hết hạn hoặc đã dùng
            API--)App: Mã không còn hiệu lực
            App--)Khach: Không tạo tài khoản, cho gửi lại liên kết
        else Mã còn hiệu lực
            alt Email thuộc tài khoản chỉ đăng nhập Google
                API->>DB: Gắn mật khẩu đã băm vào tài khoản Google sẵn có
            else Email mới
                API->>DB: Tạo tài khoản, ghi phiên bản và thời điểm đồng ý điều khoản
            end
            API->>DB: Đánh dấu mã đã dùng và tạo phiên đăng nhập trong cùng giao dịch
            API--)App: Phiên đăng nhập
            App--)Khach: Đưa về điểm vào ban đầu
        end
        deactivate API
    end
```
