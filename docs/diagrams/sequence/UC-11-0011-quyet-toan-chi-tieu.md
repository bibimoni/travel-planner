# UC-11-0011: Quyết toán chi tiêu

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
    actor TN as Trưởng nhóm
    participant App as Ứng dụng HarmoTrek
    participant API as Gin API
    participant DB as PostgreSQL
    participant MX as Synapse

    TN->>App: Chọn quyết toán
    App->>API: Yêu cầu quyết toán sổ chi tiêu
    activate API
    API->>DB: Kiểm tra vai trò, chuyến đi đã kết thúc và khoản góp chờ xác nhận
    DB--)API: Các khoản góp chờ xác nhận
    API--)App: Danh sách khoản góp chờ, nếu có
    deactivate API
    opt Còn khoản góp chờ xác nhận
        App--)TN: Hỏi quyết toán ngay hay chờ
        break Trưởng nhóm chọn chờ
            TN->>App: Chọn chờ
            App->>API: Chờ xác nhận khoản góp
            activate API
            API->>DB: Tạo thông báo nhắc người giữ quỹ, giữ sổ chưa quyết toán
            API--)App: Đã nhắc người giữ quỹ
            deactivate API
        end
        TN->>App: Chọn quyết toán ngay
    end
    App->>API: Tính bản xem trước quyết toán
    activate API
    API->>DB: Đọc khoản chi, khoản góp, phần phải chịu và số dư quỹ
    DB--)API: Dữ liệu sổ và phiên bản sổ
    API->>API: Tính số dư ròng của từng người, kể cả người đã rời nhóm
    API->>API: Ghép người nợ nhiều nhất với người được nhận nhiều nhất thành khoản nợ
    API--)App: Bản xem trước kèm phiên bản sổ đã dùng để tính
    deactivate API
    App--)TN: Hiển thị số dư ròng, cách tính và khoản nợ
    alt Hủy
        TN->>App: Hủy quyết toán
        App--)TN: Sổ giữ trạng thái chưa quyết toán
    else Có khoản chi sai
        TN->>App: Sửa hoặc xóa khoản chi theo UC-11-0008, UC-11-0009, rồi tính lại
    else Xác nhận
        TN->>App: Xác nhận quyết toán
        App->>API: Xác nhận kèm phiên bản sổ đã tính
        activate API
        API->>DB: So phiên bản sổ hiện tại với phiên bản đã tính
        DB--)API: Kết quả so sánh
        alt Dữ liệu đã thay đổi
            API--)App: Báo dữ liệu đã thay đổi
            App--)TN: Báo thay đổi và tính lại bản xem trước
        else Không thay đổi
            API->>DB: Chốt sổ, lưu khoản nợ, khóa khoản chi và khoản góp trong một giao dịch
            alt Lỗi khi lưu
                API--)App: Báo lỗi, sổ giữ trạng thái chưa quyết toán
                App--)TN: Báo lỗi, không gửi thông báo
            else Lưu thành công
                par Đăng tin nhắn hệ thống
                    API->>MX: Đăng tin nhắn tóm tắt quyết toán vào hội thoại
                and Thông báo
                    API->>DB: Tạo thông báo khoản phải trả hoặc sẽ nhận cho từng người
                end
                API--)App: Quyết toán thành công
                App--)TN: Hiển thị sổ đã quyết toán
            end
        end
        deactivate API
    end
```
