# UC-10-0003: Duyệt đề xuất địa điểm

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
    actor BA as Business Admin
    participant App as Ứng dụng HarmoTrek
    participant API as Gin API
    participant DB as PostgreSQL

    BA->>App: Mở hàng chờ đề xuất địa điểm
    App->>API: Lấy các đề xuất chờ duyệt
    activate API
    API->>DB: Đọc đề xuất chờ duyệt, người đề xuất và ảnh
    DB--)API: Các đề xuất
    API->>DB: Tìm địa điểm đã có ở gần từng đề xuất
    DB--)API: Các địa điểm gần
    API--)App: Danh sách đề xuất kèm nhãn Có thể trùng
    deactivate API
    App--)BA: Hiển thị hàng chờ
    BA->>App: Mở một đề xuất, đối chiếu với nguồn được phép
    App->>API: Lấy chi tiết đề xuất
    activate API
    API->>DB: Kiểm tra đề xuất còn chờ duyệt
    DB--)API: Trạng thái đề xuất
    break Đã được Business Admin khác xử lý
        API--)App: Đề xuất đã có quyết định
        App--)BA: Báo đã có quyết định và làm mới hàng chờ
    end
    API--)App: Chi tiết đề xuất
    deactivate API
    App--)BA: Hiển thị chi tiết
    alt Từ chối hoặc yêu cầu bổ sung
        BA->>App: Chọn từ chối hoặc yêu cầu bổ sung, nêu lý do
        App->>API: Gửi quyết định và lý do
        activate API
        API->>DB: Ghi quyết định, lý do và trạng thái mới, không tạo địa điểm
        API->>DB: Tạo thông báo cho người đề xuất
        API--)App: Đã ghi nhận
        deactivate API
        App--)BA: Hiển thị trạng thái mới của đề xuất
    else Duyệt
        BA->>App: Duyệt và thêm vào bản đồ
        App->>API: Duyệt đề xuất
        activate API
        API->>DB: Kiểm tra trùng với địa điểm đã có
        DB--)API: Kết quả kiểm tra trùng
        alt Trùng địa điểm đã có
            API--)App: Báo trùng
            App--)BA: Đề nghị từ chối với lý do trùng
        else Không trùng
            API->>DB: Tạo địa điểm và cập nhật trạng thái đề xuất trong một giao dịch
            alt Lỗi khi tạo
                API--)App: Báo lỗi, đề xuất giữ trạng thái chờ duyệt
                App--)BA: Báo lỗi
            else Thành công
                API->>DB: Tạo thông báo cho người đề xuất
                API--)App: Đã duyệt
                App--)BA: Hiển thị trạng thái mới của đề xuất
            end
        end
        deactivate API
    end
```
