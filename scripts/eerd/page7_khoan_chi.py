from eerd_lib import Page


def build():
    p = Page('eerd-7', '7. Khoản chi', 2320, 1600)
    p.title('7. Sổ chi tiêu và khoản chi')

    # entities
    p.entity('mon', 'MÓN', 263, 655, weak=True, w=200)
    p.entity('kctm', 'KHOẢN CHI THEO MÓN', 702, 655, w=200)
    p.entity('kc', 'KHOẢN CHI', 1288, 655, w=200)
    p.entity('sct', 'SỔ CHI TIÊU', 2020, 655, w=200)
    p.entity('ht', 'HỘI THOẠI', 2020, 313, w=200, ghost=True)
    p.entity('qn', 'QUỸ NHÓM', 2020, 1021, w=200, ghost=True)
    p.entity('dd', 'ĐỊA ĐIỂM', 2020, 1387, w=200, ghost=True)
    p.entity('ahd', 'ẢNH HÓA ĐƠN', 1593, 1387, w=200, weak=True)
    p.entity('lskc', 'LỊCH SỬ KHOẢN CHI', 1166, 1448, w=200, weak=True)
    p.entity('nd', 'NGƯỜI DÙNG', 556, 1326, w=200, ghost=True)

    # specialization: KHOẢN CHI -> d (split_method) -> KHOẢN CHI THEO MÓN
    p.spec('s_d', 'd', 983, 655)
    p.line('kc', 's_d')
    p.line('kctm', 's_d', subset=True)
    # italic line labels (lib labels are bold) -> free text workaround
    p.text('lb_tm', '<i>theo món</i>', 885, 630, 80, 20)
    p.text('lb_sm', '<i>split_method</i>', 1010, 646, 90, 20)

    # relationships
    p.rel('r_gom1', 'gồm', 482, 655, ident=True)
    p.line('mon', 'r_gom1', total=True, card_a='N')
    p.line('r_gom1', 'kctm', total=True, card='1')

    p.rel('r_gom2', 'gồm', 1654, 655)
    p.line('kc', 'r_gom2', total=True, card_a='N')
    p.line('r_gom2', 'sct', card='1')

    p.rel('r_co', 'có', 2020, 485)
    p.line('ht', 'r_co', card_a='1')
    p.line('r_co', 'sct', total=True, card='1')

    p.rel('r_gan', 'gán cho', 409, 991)
    p.line('mon', 'r_gan', total=True, card_a='M')
    p.line('r_gan', 'nd', card='N')
    p.attr('gan_a0', 'shares', 238, 991)
    p.line('gan_a0', 'r_gan')

    p.rel('r_tra', 'trả', 789, 847)
    p.line('kc', 'r_tra', card_a='N')
    p.line('r_tra', 'nd', card='M')
    p.attr('tra_a0', 'paid_amount', 601, 847)
    p.line('tra_a0', 'r_tra')

    p.rel('r_ghi', 'ghi', 922, 991)
    p.line('kc', 'r_ghi', total=True, card_a='N')
    p.line('r_ghi', 'nd', card='1')

    p.rel('r_cp', 'chịu phần', 1055, 1135)
    p.line('kc', 'r_cp', total=True, card_a='N')
    p.line('r_cp', 'nd', card='M')
    p.attr('cp_a0', 'share_amount', 1004, 1250)
    p.line('cp_a0', 'r_cp')
    p.attr('cp_a1', 'shares', 1128, 1250)
    p.line('cp_a1', 'r_cp')

    p.rel('r_cls', 'có lịch sử', 1227, 1083, ident=True)
    p.line('kc', 'r_cls', card_a='1')
    p.line('r_cls', 'lskc', total=True, card='N')

    p.rel('r_dk', 'đính kèm', 1440, 1021, ident=True)
    p.line('kc', 'r_dk', card_a='1')
    p.line('r_dk', 'ahd', total=True, card='N')

    p.rel('r_gn', 'gắn', 1642, 1034)
    p.line('kc', 'r_gn', card_a='N')
    p.line('r_gn', 'dd', card='1')

    p.rel('r_ctq', 'chi từ quỹ', 1654, 839)
    p.line('kc', 'r_ctq', card_a='N')
    p.line('r_ctq', 'qn', card='1')
    p.attr('ctq_a0', 'fund_amount', 1842, 839)
    p.line('r_ctq', 'ctq_a0')

    p.rel('r_th', 'thực hiện', 861, 1388)
    p.line('nd', 'r_th', card_a='1')
    p.line('r_th', 'lskc', total=True, card='N')

    # attributes
    def attrs(owner, items):
        for i, (name, x, y, kind) in enumerate(items):
            p.attr(f'{owner}_a{i}', name, x, y, kind)
            p.line(f'{owner}_a{i}', owner)

    attrs('mon', [('unit_price', 249, 488, 'normal'), ('quantity', 394, 488, 'normal'),
                  ('item_no', 199, 546, 'partial'), ('name', 327, 546, 'normal')])
    attrs('kctm', [('tax', 578, 546, 'normal'), ('service_fee', 697, 546, 'normal'),
                   ('discount', 822, 546, 'normal')])
    attrs('kc', [('split_method', 1092, 488, 'normal'), ('free_place_name', 1274, 488, 'normal'),
                 ('created_at', 1448, 488, 'normal'), ('deleted_at', 1601, 488, 'normal'),
                 ('expense_id', 1007, 546, 'key'), ('amount', 1147, 546, 'normal'),
                 ('description', 1291, 546, 'normal'), ('category', 1440, 546, 'normal'),
                 ('spent_at', 1577, 546, 'normal')])
    attrs('sct', [('ledger_id', 2236, 607, 'key'), ('status', 2236, 655, 'normal'),
                  ('settled_at', 2236, 704, 'normal')])
    attrs('ahd', [('photo_no', 1379, 1498, 'partial'), ('object_key', 1500, 1498, 'normal'),
                  ('ocr_suggestion', 1646, 1498, 'normal'), ('uploaded_at', 1795, 1498, 'normal')])
    attrs('lskc', [('version_no', 994, 1559, 'partial'), ('action', 1110, 1559, 'normal'),
                   ('snapshot', 1218, 1559, 'normal'), ('changed_at', 1338, 1559, 'normal')])

    p.note('note', [
        '• Mọi số tiền là số nguyên VND.',
        '• Tổng paid_amount và fund_amount bằng amount; tổng share_amount bằng amount (FR-75).',
        '• split_method ∈ {đều, theo số tiền, theo số phần, theo món}.',
        '• Chỉ người ghi và Trưởng nhóm sửa/xóa khi sổ chưa quyết toán; mỗi lần sửa, xóa, khôi phục '
        'tạo một LỊCH SỬ KHOẢN CHI.',
        '• SCT.status ∈ {đang mở, đã quyết toán}.',
    ], 18, 94, 525, 188)
    return p
