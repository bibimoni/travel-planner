from eerd_lib import Page


def build():
    p = Page('eerd-4', '4. Yêu cầu', 1880, 2010)
    p.title('4. Yêu cầu hệ thống, yêu cầu cá nhân, bình chọn và thông báo', x=16, y=8)

    # entities
    p.entity('tb', 'THÔNG BÁO', 276, 238)
    p.entity('ycht', 'YÊU CẦU HỆ THỐNG', 963, 289)
    p.entity('pa', 'PHƯƠNG ÁN LỊCH TRÌNH', 1700, 207, ghost=True)
    p.entity('tnht', 'TIN NHẮN HỆ THỐNG', 1700, 361, ghost=True)
    p.entity('nd', 'NGƯỜI DÙNG', 307, 679, ghost=True)
    p.entity('yccn', 'YÊU CẦU CÁ NHÂN', 963, 679, weak=True)
    p.entity('ht', 'HỘI THOẠI', 1619, 679, ghost=True)
    p.entity('dd', 'ĐỊA ĐIỂM', 963, 1047, ghost=True)
    p.entity('bc', 'BÌNH CHỌN', 963, 1334)
    p.entity('lc', 'LỰA CHỌN', 635, 1641, weak=True)
    p.entity('dttc', 'ĐỐI TƯỢNG THAM CHIẾU', 1619, 1641, ghost=True)

    # relationships
    p.rel('r_thu', 'thử lại', 676, 289)
    p.line('r_thu', 'ycht', points=[(707, 272), (870, 272)])
    p.line('r_thu', 'ycht', points=[(707, 305), (870, 305)])
    p.text('lb_goc', '<i>bản gốc (1)</i>', 790, 250, 90, 20, size=11)
    p.text('lb_thu', '<i>lần thử lại (N)</i>', 785, 309, 100, 20, size=11)

    p.rel('r_taora', 'tạo ra', 1393, 207)
    p.line('ycht', 'r_taora', card_a='1')
    p.line('r_taora', 'pa', card='N')
    p.rel('r_dkq', 'đăng kết quả', 1393, 361)
    p.line('ycht', 'r_dkq', card_a='1')
    p.line('r_dkq', 'tnht', card='1')

    p.rel('r_nhan', 'nhận', 292, 458)
    p.line('tb', 'r_nhan', total=True, card_a='N')
    p.line('r_nhan', 'nd', card='1')
    p.rel('r_gui', 'gửi', 615, 515)
    p.line('nd', 'r_gui', card_a='1')
    p.line('r_gui', 'ycht', total=True, card='N')
    p.rel('r_trong', 'trong', 1291, 515)
    p.line('ycht', 'r_trong', total=True, card_a='N')
    p.line('r_trong', 'ht', card='1')

    p.rel('r_khai', 'khai', 635, 679, ident=True)
    p.line('nd', 'r_khai', card_a='1')
    p.line('r_khai', 'yccn', total=True, card='N')
    p.rel('r_cho', 'cho', 1291, 679, ident=True)
    p.line('yccn', 'r_cho', total=True, card_a='N')
    p.line('r_cho', 'ht', card='1')
    p.rel('r_chon', 'chọn', 963, 873)
    p.line('yccn', 'r_chon', card_a='M')
    p.line('r_chon', 'dd', card='N')
    p.attr('chon_a0', 'level', 1114, 853)
    p.line('chon_a0', 'r_chon')
    p.attr('chon_a1', 'chosen_at', 1114, 894)
    p.line('chon_a1', 'r_chon')

    p.rel('r_bp', 'bỏ phiếu', 307, 1334)
    p.line('nd', 'r_bp', card_a='M')
    p.line('r_bp', 'lc', card='N')
    p.attr('bp_a0', 'voted_at', 160, 1334)
    p.line('bp_a0', 'r_bp')
    p.rel('r_tao', 'tạo', 656, 1334)
    p.line('nd', 'r_tao', card_a='1')
    p.line('r_tao', 'bc', total=True, card='N')
    p.rel('r_co', 'có', 1291, 1334)
    p.line('bc', 'r_co', total=True, card_a='N')
    p.line('r_co', 'ht', card='1')
    p.rel('r_gom', 'gồm', 799, 1488, ident=True)
    p.line('bc', 'r_gom', total=True, card_a='1')
    p.line('r_gom', 'lc', total=True, card='N')
    p.rel('r_gan', 'gắn', 1291, 1488)
    p.line('bc', 'r_gan', card_a='N')
    p.line('r_gan', 'dttc', card='1')

    # attributes
    def attrs(owner, items):
        for i, (name, x, y, kind) in enumerate(items):
            p.attr(f'{owner}_a{i}', name, x, y, kind)
            p.line(f'{owner}_a{i}', owner)

    attrs('tb', [('notification_id', 79, 94, 'key'), ('type', 79, 135, 'normal'),
                 ('title', 79, 176, 'normal'), ('body', 79, 217, 'normal'),
                 ('channel', 79, 258, 'normal'), ('link', 79, 299, 'normal'),
                 ('read_at', 79, 340, 'normal'), ('created_at', 79, 381, 'normal')])
    attrs('ycht', [('request_id', 750, 197, 'key'), ('kind', 868, 197, 'normal'),
                   ('body', 974, 197, 'normal'), ('status', 1081, 197, 'normal'),
                   ('stage', 1187, 197, 'normal'), ('job_id', 819, 148, 'normal'),
                   ('trace_id', 930, 148, 'normal'), ('created_at', 1052, 148, 'normal'),
                   ('finished_at', 1184, 148, 'normal')])
    attrs('yccn', [('budget_max', 750, 587, 'normal'), ('energy_limit', 886, 587, 'normal'),
                   ('constraints', 1024, 587, 'normal'), ('shared_fields', 1166, 587, 'multi'),
                   ('status', 873, 537, 'normal'), ('confirmed_at', 998, 537, 'normal')])
    p.attr('yccn_dr', 'date_range', 1133, 537)
    p.line('yccn_dr', 'yccn')
    p.attr('yccn_dr0', 'start_date', 1088, 490)
    p.line('yccn_dr0', 'yccn_dr')
    p.attr('yccn_dr1', 'end_date', 1186, 490)
    p.line('yccn_dr1', 'yccn_dr')
    attrs('bc', [('poll_id', 852, 1242, 'key'), ('question', 964, 1242, 'normal'),
                 ('status', 1074, 1242, 'normal'), ('close_at', 884, 1193, 'normal'),
                 ('closed_at', 1002, 1193, 'normal'), ('created_at', 1128, 1193, 'normal')])
    attrs('lc', [('option_no', 592, 1734, 'partial'), ('label', 686, 1734, 'normal')])

    p.note('note', [
        '• YCHT chỉ người gửi thấy; kind ∈ {khai báo yêu cầu, tạo bình chọn, gợi ý phương án, '
        'đề xuất điều chỉnh, …}; status ∈ {đang xử lý, chờ làm rõ, hoàn tất, đã hủy, lỗi}.',
        '• YCCN định danh bởi (người dùng, hội thoại); shared_fields mặc định rỗng (riêng tư).',
        '• level ∈ {ưu tiên, bắt buộc}.',
        '• BC.status ∈ {nháp, đang mở, đã đóng}; mỗi người tối đa một phiếu trong một bình chọn.',
        '• Kết quả đóng bình chọn, giữ phương án, bắt đầu chuyến đi… là TIN NHẮN HỆ THỐNG '
        'với event_type tương ứng.',
    ], 1374, 1766, 470, 222)
    return p
