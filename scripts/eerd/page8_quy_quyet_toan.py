from eerd_lib import Page

EW, EH = 200, 66  # entity size as drawn in the source image


def build():
    p = Page('eerd-8', '8. Quỹ và quyết toán', 2160, 1740)
    p.title('8. Quỹ nhóm, quyết toán và xác nhận chuyển tiền')

    # entities
    p.entity('sct', 'SỔ CHI TIÊU', 1035, 124, EW, EH, ghost=True)
    p.entity('qn', 'QUỸ NHÓM', 326, 656, EW, EH)
    p.entity('nd', 'NGƯỜI DÙNG', 1035, 656, EW, EH, ghost=True)
    p.entity('kn', 'KHOẢN NỢ', 1744, 656, EW, EH)
    p.entity('kch', 'KHOẢN CHUYỂN', 1035, 1129, EW, EH)
    p.entity('gq', 'GÓP QUỸ', 634, 1400, EW, EH)
    p.entity('bgq', 'BÀN GIAO QUỸ', 563, 1683, EW, EH)
    p.entity('tn', 'TRẢ NỢ', 1449, 1600, EW, EH)

    # relationships
    p.rel('r_co', 'có', 681, 390, 140, 76)
    p.line('sct', 'r_co', card_a='1')
    p.line('r_co', 'qn', total=True, card='1')
    p.rel('r_sr', 'sinh ra', 1390, 390, 140, 76)
    p.line('sct', 'r_sr', card_a='1')
    p.line('r_sr', 'kn', total=True, card='N')
    p.rel('r_gq', 'giữ quỹ', 681, 562, 140, 76)
    p.line('qn', 'r_gq', total=True, card_a='N')
    p.line('r_gq', 'nd', card='1')
    p.rel('r_mgr', 'mức góp riêng', 681, 762, 140, 76)
    p.line('qn', 'r_mgr', card_a='N')
    p.line('r_mgr', 'nd', card='M')
    p.attr('mgr_a0', 'amount', 681, 873)
    p.line('mgr_a0', 'r_mgr')
    p.rel('r_no', 'nợ', 1390, 562, 140, 76)
    p.line('nd', 'r_no', card_a='1')
    p.line('r_no', 'kn', total=True, card='N')
    p.rel('r_dn', 'được nhận', 1390, 762, 140, 76)
    p.line('nd', 'r_dn', card_a='1')
    p.line('r_dn', 'kn', total=True, card='N')
    p.rel('r_ch', 'chuyển', 917, 880, 140, 76)
    p.line('nd', 'r_ch', card_a='1')
    p.line('r_ch', 'kch', total=True, card='N')
    p.rel('r_nh', 'nhận', 1153, 880, 140, 76)
    p.line('nd', 'r_nh', card_a='1')
    p.line('r_nh', 'kch', total=True, card='N')
    p.rel('r_tc', 'trả cho', 1744, 1188, 140, 76)
    p.line('kn', 'r_tc', card_a='1')
    p.line('r_tc', 'tn', total=True, card='N')
    p.rel('r_gv', 'góp vào', 361, 1093, 140, 76)
    p.line('qn', 'r_gv', card_a='1')
    p.line('r_gv', 'gq', total=True, card='N')
    p.rel('r_bg', 'bàn giao', 173, 1365, 140, 76)
    p.line('qn', 'r_bg', card_a='1')
    p.line('r_bg', 'bgq', total=True, card='N')

    # specialization: KHOẢN CHUYỂN -> d -> {GÓP QUỸ, BÀN GIAO QUỸ, TRẢ NỢ}
    p.spec('s_d', 'd', 1035, 1400, 40)
    p.line('kch', 's_d', total=True)
    p.line('gq', 's_d', subset=True)
    p.line('bgq', 's_d', subset=True)
    p.line('tn', 's_d', subset=True)

    # attributes
    def attrs(owner, x, items):
        for i, (name, y, kind) in enumerate(items):
            p.attr(f'{owner}_a{i}', name, x, y, kind)
            p.line(f'{owner}_a{i}', owner)

    attrs('qn', 96, [('fund_id', 562, 'key'), ('suggested_amount', 609, 'normal'),
                     ('due_date', 656, 'normal'), ('balance', 703, 'derived'),
                     ('created_at', 750, 'normal')])
    attrs('kn', 1955, [('debt_id', 562, 'key'), ('amount', 609, 'normal'),
                       ('paid_amount', 656, 'derived'), ('status', 703, 'normal'),
                       ('created_at', 750, 'normal')])
    attrs('kch', 1263, [('transfer_id', 963, 'key'), ('amount', 1010, 'normal'),
                        ('received_amount', 1057, 'normal'), ('reference_code', 1105, 'normal'),
                        ('method', 1152, 'normal'), ('status', 1199, 'normal'),
                        ('marked_at', 1247, 'normal'), ('confirmed_at', 1294, 'normal')])

    p.note('note', [
        '• HarmoTrek chỉ ghi sổ, không giữ hay chuyển tiền.',
        '• balance = tổng GÓP QUỸ đã nhận − tổng chi từ quỹ ± BÀN GIAO QUỸ.',
        '• KN sinh ra khi Trưởng nhóm quyết toán (tối đa n−1 khoản); paid_amount = '
        'tổng TRẢ NỢ đã nhận.',
        '• KCH.status ∈ {chưa thanh toán, chờ xác nhận, đã nhận}; method ∈ {chuyển '
        'khoản, tiền mặt}; chỉ người nhận xác nhận.',
    ], 1627, 1425, 508, 182)
    return p
