from eerd_lib import Page

EW, EH = 232, 76     # entity size as drawn in eerd/eerd-2-nhom-hoi-thoai.png
RW, RH = 164, 88     # relationship size


def build():
    p = Page('eerd-2', '2. Nhóm, hội thoại', 2140, 1760)
    p.title('2. Nhóm, hội thoại và lời mời')

    # entities
    p.entity('nh', 'NHÓM', 819, 308, EW, EH)
    p.entity('ht', 'HỘI THOẠI', 1775, 308, EW, EH)
    p.entity('nd', 'NGƯỜI DÙNG', 137, 827, EW, EH, ghost=True)
    p.entity('lm', 'LỜI MỜI', 1092, 827, EW, EH)
    p.entity('cdtk', 'CHUYẾN ĐI THAM KHẢO', 1775, 800, EW, EH, ghost=True)
    p.entity('lmcn', 'LỜI MỜI CÁ NHÂN', 819, 1291, EW, EH)
    p.entity('lkm', 'LIÊN KẾT MỜI', 1365, 1291, EW, EH)

    # relationships
    p.rel('r_cnr', 'có nhóm riêng', 1297, 309, RW, RH)
    p.line('nh', 'r_cnr', card_a='1')
    p.line('r_cnr', 'ht', total=True, card='1')

    p.rel('r_ltv', 'là thành viên', 423, 527, RW, RH)
    p.line('nh', 'r_ltv', total=True, card_a='N')
    p.line('r_ltv', 'nd', card='M')

    p.rel('r_mv', 'mời vào', 956, 568, RW, RH)
    p.line('nh', 'r_mv', card_a='1')
    p.line('r_mv', 'lm', total=True, card='N')

    p.rel('r_tt', 'tạo từ', 1297, 527, RW, RH)
    p.line('nh', 'r_tt', card_a='1')
    p.line('r_tt', 'ht', card='N')

    p.rel('r_bdt', 'bắt đầu từ', 1775, 555, RW, RH)
    p.line('ht', 'r_bdt', card_a='N')
    p.line('r_bdt', 'cdtk', card='1')

    p.rel('r_gui', 'gửi', 614, 827, RW, RH)
    p.line('nd', 'r_gui', card_a='1')
    p.line('r_gui', 'lm', total=True, card='N')

    p.rel('r_dm', 'được mời', 491, 1059, RW, RH)
    p.line('nd', 'r_dm', card_a='1')
    p.line('r_dm', 'lmcn', total=True, card='N')

    p.rel('r_tgq', 'tham gia qua', 737, 1564, RW, RH)
    p.line('nd', 'r_tgq', card_a='M')
    p.line('r_tgq', 'lkm', card='N')

    # specialization: LỜI MỜI =d=> {LỜI MỜI CÁ NHÂN, LIÊN KẾT MỜI}
    p.spec('s_d', 'd', 1092, 1059, 46)
    p.line('lm', 's_d', total=True)
    p.line('lmcn', 's_d', subset=True)
    p.line('lkm', 's_d', subset=True)

    # attributes
    def attrs(owner, items):
        for i, (name, x, y, kind) in enumerate(items):
            p.attr(f'{owner}_a{i}', name, x, y, kind)
            p.line(f'{owner}_a{i}', owner)

    attrs('nh', [('group_id', 479, 186, 'key'), ('name', 599, 186, 'normal'),
                 ('description', 733, 186, 'normal'), ('status', 867, 186, 'normal'),
                 ('created_at', 997, 186, 'normal'), ('archived_at', 1146, 186, 'normal')])
    attrs('ht', [('matrix_room_id', 1660, 120, 'normal'), ('created_at', 1850, 120, 'normal'),
                 ('archived_at', 2026, 120, 'normal'), ('conversation_id', 1543, 186, 'key'),
                 ('name', 1722, 186, 'normal'), ('description', 1883, 186, 'normal'),
                 ('status', 2045, 186, 'normal')])
    attrs('r_ltv', [('role', 222, 500, 'normal'), ('joined_at', 222, 554, 'normal')])
    attrs('lm', [('invite_id', 1332, 745, 'key'), ('status', 1332, 800, 'normal'),
                 ('created_at', 1332, 854, 'normal'), ('expires_at', 1332, 909, 'normal')])
    attrs('lmcn', [('channel', 738, 1414, 'normal'), ('responded_at', 878, 1414, 'normal')])
    attrs('lkm', [('token', 1306, 1414, 'normal'), ('qr_code', 1422, 1414, 'derived')])
    attrs('r_tgq', [('joined_at', 737, 1692, 'normal')])

    p.note('note', [
        '• Mỗi hội thoại có đúng một nhóm riêng; rời hội thoại không làm rời nhóm nguồn (tạo từ).',
        '• role ∈ {Trưởng nhóm, Phó nhóm, Khách du lịch}; mỗi nhóm có đúng một Trưởng nhóm.',
        '• NH.status, HT.status ∈ {hoạt động, lưu trữ}.',
        '• LM.status ∈ {đang chờ, đã chấp nhận, đã từ chối, đã thu hồi, hết hạn}; '
        'không có hai lời mời đang chờ cho cùng người, cùng nhóm.',
        '• Lời mời vào hội thoại là lời mời vào nhóm riêng của hội thoại đó.',
    ], 1502, 1210, 588, 254, size=15)
    return p
