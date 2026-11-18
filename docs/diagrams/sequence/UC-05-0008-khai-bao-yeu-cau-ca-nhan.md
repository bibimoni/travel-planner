# UC-05-0008: Khai báo yêu cầu cá nhân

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
    actor KDL as Khách du lịch
    participant App as Ứng dụng HarmoTrek
    participant API as Gin API
    participant H as Harness
    participant DB as PostgreSQL

    KDL->>App: Mở tab Khai báo của chuyến đi
    App->>API: Lấy bản khai của mình cho chuyến đi
    activate API
    API->>DB: Kiểm tra thành viên và đọc hồ sơ sở thích dùng chung
    DB--)API: Hồ sơ sở thích, nếu có
    API--)App: Bản khai nạp sẵn từ hồ sơ
    deactivate API
    App--)KDL: Hiển thị biểu mẫu đã nạp sẵn
    KDL->>App: Nhập các trường hoặc lời mô tả tự do rồi gửi
    App->>API: Gửi nội dung khai báo
    activate API
    API->>H: Diễn giải nội dung thành giá trị có cấu trúc
    activate H
    H--)API: Kết quả diễn giải qua SSE
    deactivate H
    alt Lỗi diễn giải
        API--)App: Báo lỗi diễn giải
        App--)KDL: Báo lỗi, giữ nội dung đã nhập để thử lại
    else Nội dung có nhiều cách hiểu
        API--)App: Câu hỏi làm rõ
        App--)KDL: Hỏi lại riêng Khách du lịch, quay lại bước nhập
    else Nội dung rõ ràng
        API--)App: Giá trị có cấu trúc
        App--)KDL: Hiển thị giá trị để xem lại
    end
    deactivate API
    opt Nội dung rõ ràng
        KDL->>App: Chọn mức chia sẻ từng trường
        alt Hủy
            App--)KDL: Không lưu, giữ yêu cầu cá nhân trước đó
        else Xác nhận
            App->>API: Xác nhận bản khai kèm mức chia sẻ
            activate API
            API->>API: Kiểm tra trường bắt buộc và giá trị
            alt Thiếu trường hoặc giá trị không hợp lệ
                API--)App: Lỗi theo từng trường
                App--)KDL: Chỉ rõ trường lỗi, giữ bản khai để sửa
            else Hợp lệ
                API->>DB: Lưu yêu cầu cá nhân và mức chia sẻ từng trường
                API->>DB: Đổi trạng thái khai báo sang đã xác nhận
                API--)App: Đã lưu
                App--)KDL: Hiển thị trạng thái đã xác nhận
            end
            deactivate API
        end
    end
```
