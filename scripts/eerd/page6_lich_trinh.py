from eerd_lib import Page


def build():
    p = Page('eerd-6', '6. Lịch trình', 2220, 1660)
    p.title('6. Phương án lịch trình, chuyến đi và cộng đồng')

    # entities
    p.entity('dd', 'ĐỊA ĐIỂM', 134, 268, ghost=True)
    p.entity('mlt', 'MỤC LỊCH TRÌNH', 624, 268, weak=True)
    p.entity('lt', 'LỊCH TRÌNH', 1138, 268)
    p.entity('pa', 'PHƯƠNG ÁN LỊCH TRÌNH', 788, 665, w=200)
    p.entity('cdtk', 'CHUYẾN ĐI THAM KHẢO', 1488, 665, w=200)
    p.entity('nd', 'NGƯỜI DÙNG', 263, 665, ghost=True)
    p.entity('qtv', 'QUẢN TRỊ VIÊN', 2094, 665, ghost=True)
    p.entity('ht', 'HỘI THOẠI', 263, 992, ghost=True)
    p.entity('cd', 'CHUYẾN ĐI', 1138, 1062)
    p.entity('dxdc', 'ĐỀ XUẤT ĐIỀU CHỈNH', 788, 1435, w=200)
    p.entity('nd2', 'NGƯỜI DÙNG', 1581, 1435, ghost=True)

    # relationships
    p.rel('r_tai', 'tại', 362, 268)
    p.line('dd', 'r_tai', card_a='1')
    p.line('r_tai', 'mlt', total=True, card='N')
    p.rel('r_gom', 'gồm', 881, 268, ident=True)
    p.line('mlt', 'r_gom', total=True, card_a='N')
    p.line('r_gom', 'lt', total=True, card='1')

    # specialization: LỊCH TRÌNH -> d -> {PA, CDTK}
    p.spec('s_d', 'd', 1138, 456)
    p.line('lt', 's_d', total=True)
    p.line('pa', 's_d', subset=True)
    p.line('cdtk', 's_d', subset=True)

    p.rel('r_giu', 'giữ', 519, 665)
    p.line('nd', 'r_giu', card_a='1')
    p.line('r_giu', 'pa', card='N')
    p.attr('giu_a0', 'kept_at', 519, 775)
    p.line('giu_a0', 'r_giu')

    p.rel('r_thuoc', 'thuộc', 554, 875)
    p.line('pa', 'r_thuoc', total=True, card_a='N')
    p.line('r_thuoc', 'ht', card='1')

    p.rel('r_tl', 'theo lịch', 975, 852)
    p.line('pa', 'r_tl', card_a='1')
    p.line('r_tl', 'cd', total=True, card='N')

    p.rel('r_dt', 'đăng thành', 1313, 852)
    p.line('cdtk', 'r_dt', total=True, card_a='N')
    p.line('r_dt', 'cd', card='1')

    p.rel('r_co', 'có', 695, 1027)
    p.line('ht', 'r_co', card_a='1')
    p.line('r_co', 'cd', total=True, card='N')

    p.rel('r_dx', 'đề xuất', 788, 1225)
    p.line('pa', 'r_dx', card_a='1')
    p.line('r_dx', 'dxdc', total=True, card='1')

    p.rel('r_cho', 'cho', 975, 1260)
    p.line('cd', 'r_cho', card_a='1')
    p.line('r_cho', 'dxdc', total=True, card='N')

    p.rel('r_gui', 'gửi', 1184, 1435)
    p.line('dxdc', 'r_gui', total=True, card_a='N')
    p.line('r_gui', 'nd2', card='1')

    p.rel('r_ad', 'áp dụng', 1184, 1598)
    p.line('dxdc', 'r_ad', total=True, card_a='N')
    p.line('r_ad', 'nd2', card='1')
    p.attr('ad_a0', 'applied_at', 1360, 1598)
    p.line('r_ad', 'ad_a0')

    p.rel('r_tg', 'là tác giả', 1581, 1062)
    p.line('cdtk', 'r_tg', total=True, card_a='N')
    p.line('r_tg', 'nd2', card='1')

    p.rel('r_gvp', 'gỡ vi phạm', 1838, 665)
    p.line('cdtk', 'r_gvp', card_a='N')
    p.line('r_gvp', 'qtv', card='1')
    for i, (name, x) in enumerate([('reason_code', 1727), ('note', 1841), ('removed_at', 1952)]):
        p.attr(f'gvp_a{i}', name, x, 775)
        p.line(f'gvp_a{i}', 'r_gvp')

    # attributes
    def attrs(owner, items):
        for i, (name, x, y, kind) in enumerate(items):
            p.attr(f'{owner}_a{i}', name, x, y, kind)
            p.line(f'{owner}_a{i}', owner)

    attrs('mlt', [('depart_at', 535, 108, 'normal'), ('travel_mode', 681, 108, 'normal'),
                  ('est_cost', 823, 108, 'normal'), ('day_no', 495, 164, 'partial'),
                  ('seq_no', 616, 164, 'partial'), ('arrive_at', 747, 164, 'normal')])
    attrs('lt', [('itinerary_id', 850, 164, 'key'), ('title', 968, 164, 'normal'),
                 ('start_date', 1079, 164, 'normal'), ('end_date', 1195, 164, 'normal'),
                 ('total_cost', 1310, 164, 'derived'), ('created_at', 1434, 164, 'normal')])
    attrs('pa', [('status', 494, 561, 'normal'), ('feasibility', 608, 561, 'normal'),
                 ('input_snapshot', 750, 561, 'normal')])
    attrs('cdtk', [('description', 1468, 561, 'normal'), ('status', 1582, 561, 'normal'),
                   ('published_at', 1700, 561, 'normal'), ('unpublished_at', 1847, 561, 'normal')])
    attrs('cd', [('trip_id', 1343, 969, 'key'), ('status', 1343, 1015, 'normal'),
                 ('created_at', 1343, 1062, 'normal'), ('started_at', 1343, 1109, 'normal'),
                 ('ended_at', 1343, 1155, 'normal')])
    attrs('dxdc', [('adjustment_id', 559, 1540, 'key'), ('reason', 680, 1540, 'normal'),
                   ('diff_summary', 799, 1540, 'normal'), ('status', 917, 1540, 'normal'),
                   ('created_at', 1028, 1540, 'normal')])

    p.note('note', [
        '• PA.status ∈ {gợi ý, đã giữ}; feasibility ∈ {đạt, mất hiệu lực} theo lần kiểm tra độc lập gần nhất.',
        '• CD.status ∈ {chưa bắt đầu, đang diễn ra, đã kết thúc}; mỗi hội thoại có tối đa một chuyến đi '
        'chưa kết thúc.',
        '• Phương án đang là lịch của một chuyến đi không xóa được.',
        '• CDTK là ảnh chụp lịch trình lúc đăng; status ∈ {công khai, tác giả gỡ, bị gỡ do vi phạm}; '
        'reason_code theo FR-99.',
        '• DXDC.status ∈ {chờ áp dụng, đã áp dụng}.',
        '• NGƯỜI DÙNG được vẽ hai lần trên trang này để tránh đường nối cắt chéo.',
    ], 18, 1226, 467, 235)
    return p
