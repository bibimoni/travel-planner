# Sơ đồ lớp tổng của HarmoTrek (bản gọn)

Giống `class-diagram.md`, chỉ khác bố cục ELK: `nodePlacementStrategy: NETWORK_SIMPLEX`.

```mermaid
---
config:
  theme: redux
  look: classic
  layout: elk
  elk:
    nodePlacementStrategy: NETWORK_SIMPLEX
    mergeEdges: false
  themeCSS: ".relation { stroke-width: 1px !important; } .marker { stroke-width: 1px !important; }"
  fontFamily: '''Open Sans Variable'', sans-serif'
  themeVariables:
    fontFamily: '''Open Sans Variable'', sans-serif'
  class:
    hideEmptyMembersBox: true
---
classDiagram
    direction TB

    class NguoiDung["Người dùng"] {
        <<abstract>>
        -user_id: UUID
        -email: String
        -password_hash: String
        -is_locked: Boolean
        +login(email, password) void
        +changePassword(oldPassword, newPassword) void
    }

    class KhachDuLich["Khách du lịch"] {
        -display_name: String
        -phone: String
        -account_number: String
        +updateProfile(profile) void
        +setupPayment(bankBin, accountNumber) void
    }

    class HoSoSoThich["Hồ sơ sở thích"] {
        -travel_pace: String
        -place_types: String[*]
        -activities: String[*]
        -avoid_list: String[*]
        +update(preferences) void
    }

    class Admin["Admin"] {
        <<abstract>>
        -role: String
    }

    class BusinessAdmin["Business admin"] {
        +reviewProposal(proposal, decision, reason) void
        +removeReferenceTrip(trip, reason) void
    }

    class SystemAdmin["System admin"] {
        +grantRole(user, role) void
        +lockAccount(user, reason) void
    }

    class Nhom["Nhóm"] {
        -group_id: UUID
        -name: String
        -status: String
        +invite(invitee) void
        +removeMember(member) void
        +transferLeader(member) void
        +archive() void
    }

    class ThanhVienNhom["Là thành viên"] {
        -role: String
        -joined_at: DateTime
        -left_at: DateTime
    }

    class LoiMoi["Lời mời"] {
        -token: String
        -status: String
        -expires_at: DateTime
        +accept(user) void
        +decline(user) void
    }

    class HoiThoai["Hội thoại"] {
        -matrix_room_id: String
        +postSystemMessage(event) void
    }

    class TinNhan["Tin nhắn"] {
        <<abstract>>
        -matrix_event_id: String
        -body: String
        -sent_at: DateTime
    }

    class TinNhanThanhVien["Tin nhắn thành viên"] {
        -edited_at: DateTime
        +edit(body) void
        +delete() void
    }

    class TinNhanHeThong["Tin nhắn hệ thống"] {
        -event_type: String
    }

    class DoiTuongThamChieu["Đối tượng tham chiếu"] {
        <<interface>>
        +getRefId() UUID
        +getDisplayLabel() String
    }

    class YeuCauHeThong["Yêu cầu hệ thống"] {
        -kind: String
        -status: String
        -stage: String
        +cancel() void
        +retry() void
    }

    class YeuCauCaNhan["Yêu cầu cá nhân"] {
        -budget_max: Decimal
        -energy_limit: Integer
        -date_range: DateRange[*]
        -shared_fields: String[*]
        -status: String
        +saveDraft() void
        +confirm() void
    }

    class BinhChon["Bình chọn"] {
        -question: String
        -allow_multiple: Boolean
        -close_at: DateTime
        +vote(voter, options) void
        +close() void
    }

    class LuaChon["Lựa chọn"] {
        -option_no: Integer
        -label: String
    }

    class DiaDiem["Địa điểm"] {
        -place_id: UUID
        -name: String
        -lat: Decimal
        -lon: Decimal
        -opening_hours: String[*]
        -verification_status: String
        +updateData(changes, source, reason) void
    }

    class DeXuatDiaDiem["Đề xuất địa điểm"] {
        -status: String
        -reason: String
        +approve() void
        +reject(reason) void
        +requestMoreInfo(reason) void
    }

    class LichTrinh["Lịch trình"] {
        <<abstract>>
        -itinerary_id: UUID
        -title: String
        -start_date: Date
        -end_date: Date
    }

    class MucLichTrinh["Mục lịch trình"] {
        -day_no: Integer
        -seq_no: Integer
        -depart_at: DateTime
        -arrive_at: DateTime
    }

    class PhuongAnLichTrinh["Phương án lịch trình"] {
        -status: String
        -feasibility: String
        +keep(member) void
        +verify() Boolean
    }

    class ChuyenDiThamKhao["Chuyến đi tham khảo"] {
        -status: String
        -published_at: DateTime
        +publish() void
        +unpublish() void
    }

    class ChuyenDi["Chuyến đi"] {
        -trip_id: UUID
        -status: String
        -started_at: DateTime
        -ended_at: DateTime
        +confirmOption(option) void
        +applyAdjustment(proposal) void
        +end() void
    }

    class DeXuatDieuChinh["Đề xuất điều chỉnh"] {
        -reason: String
        -diff_summary: String
        -status: String
    }

    class SoChiTieu["Sổ chi tiêu"] {
        -status: String
        -settled_at: DateTime
        +previewSettlement() void
        +settle() void
    }

    class KhoanChi["Khoản chi"] {
        -amount: Decimal
        -split_method: String
        -spent_at: DateTime
        +edit(changes) void
        +delete() void
    }

    class QuyNhom["Quỹ nhóm"] {
        -suggested_amount: Decimal
        -due_date: Date
        +handOver(newHolder) void
    }

    class KhoanNo["Khoản nợ"] {
        -amount: Decimal
        -status: String
    }

    class KhoanChuyen["Khoản chuyển"] {
        -amount: Decimal
        -reference_code: String
        -status: String
        +markSent() void
        +confirmReceived(receivedAmount) void
    }

    NguoiDung <|-- KhachDuLich
    NguoiDung <|-- Admin
    Admin <|-- BusinessAdmin
    Admin <|-- SystemAdmin
    TinNhan <|-- TinNhanThanhVien
    TinNhan <|-- TinNhanHeThong
    LichTrinh <|-- PhuongAnLichTrinh
    LichTrinh <|-- ChuyenDiThamKhao
    DoiTuongThamChieu <|.. KhachDuLich
    DoiTuongThamChieu <|.. PhuongAnLichTrinh
    DoiTuongThamChieu <|.. DiaDiem

    KhachDuLich "1" *-- "0..1" HoSoSoThich : có
    Nhom "1" *-- "1..*" ThanhVienNhom : gồm
    Nhom "1" *-- "1" HoiThoai : có
    HoiThoai "1" *-- "0..*" TinNhan : chứa
    BinhChon "1" *-- "2..*" LuaChon : gồm
    LichTrinh "1" *-- "1..*" MucLichTrinh : gồm
    ChuyenDi "1" *-- "1" SoChiTieu : có
    SoChiTieu "1" *-- "0..*" KhoanChi : ghi
    SoChiTieu "1" *-- "0..1" QuyNhom : có
    SoChiTieu "1" *-- "0..*" KhoanNo : sinh ra

    ThanhVienNhom "0..*" --> "1" KhachDuLich : thành viên
    Nhom "1" -- "0..*" LoiMoi : mời vào
    Nhom "1" -- "0..*" ChuyenDi : có
    TinNhanThanhVien "0..*" --> "1" KhachDuLich : viết
    TinNhan "0..*" --> "0..*" DoiTuongThamChieu : tham chiếu
    HoiThoai "1" -- "0..*" BinhChon : trong
    KhachDuLich "1" -- "0..*" YeuCauHeThong : gửi
    YeuCauHeThong "0..1" -- "0..*" PhuongAnLichTrinh : tạo ra
    KhachDuLich "1" -- "0..*" YeuCauCaNhan : khai
    ChuyenDi "1" -- "0..*" YeuCauCaNhan : cho
    ChuyenDi "1" -- "0..*" PhuongAnLichTrinh : giữ
    ChuyenDi "0..*" --> "0..1" PhuongAnLichTrinh : theo lịch
    ChuyenDi "1" -- "0..*" DeXuatDieuChinh : nhận
    DeXuatDieuChinh "0..1" --> "1" PhuongAnLichTrinh : đề xuất
    MucLichTrinh "0..*" --> "1" DiaDiem : tại
    KhachDuLich "1" -- "0..*" DeXuatDiaDiem : đề xuất
    BusinessAdmin "0..1" -- "0..*" DeXuatDiaDiem : duyệt
    DeXuatDiaDiem "0..1" --> "0..1" DiaDiem : tạo thành
    KhoanChi "0..*" -- "1..*" KhachDuLich : trả, chịu phần
    KhoanNo "0..*" --> "2" KhachDuLich : người nợ, người nhận
    QuyNhom "0..*" --> "1" KhachDuLich : giữ quỹ
    KhoanChuyen "0..*" --> "2" KhachDuLich : người chuyển, người nhận
    KhoanChuyen "0..1" --> "0..1" KhoanNo : trả nợ
    KhoanChuyen "0..*" --> "0..1" QuyNhom : góp quỹ
```
