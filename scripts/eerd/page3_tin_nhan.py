from eerd_lib import Page

EW, EH = 220, 72     # entity size as drawn in eerd/eerd-3-tin-nhan.png
RW, RH = 154, 82     # relationship size


def build():
    p = Page('eerd-3', '3. Tin nhắn', 2600, 1400)
    p.title('3. Tin nhắn, tệp đính kèm và tham chiếu')

    # entities
    p.entity('ht', 'HỘI THOẠI', 226, 240, EW, EH, ghost=True)
    p.entity('tn', 'TIN NHẮN', 949, 240, EW, EH)
    p.entity('dttc', 'ĐỐI TƯỢNG THAM CHIẾU', 2085, 240, EW, EH)
    p.entity('tnht', 'TIN NHẮN HỆ THỐNG', 665, 653, EW, EH)
    p.entity('tntv', 'TIN NHẮN THÀNH VIÊN', 1233, 653, EW, EH)
    p.entity('nd', 'NGƯỜI DÙNG', 1775, 885, EW, EH, ghost=True)
    p.entity('palt', 'PHƯƠNG ÁN LỊCH TRÌNH', 2110, 885, EW, EH, ghost=True)
    p.entity('dd', 'ĐỊA ĐIỂM', 2446, 885, EW, EH, ghost=True)
    p.entity('tdk', 'TỆP ĐÍNH KÈM', 1568, 1220, EW, EH, weak=True)

    # relationships
    p.rel('r_chua', 'chứa', 588, 240, RW, RH)
    p.line('ht', 'r_chua', card_a='1')
    p.line('r_chua', 'tn', total=True, card='N')

    p.rel('r_tc', 'tham chiếu', 1516, 240, RW, RH)
    p.line('tn', 'r_tc', card_a='M')
    p.line('r_tc', 'dttc', card='N')

    p.rel('r_viet', 'viết', 1503, 769, RW, RH)
    p.line('tntv', 'r_viet', total=True, card_a='N')
    p.line('r_viet', 'nd', card='1')

    p.rel('r_dk', 'đính kèm', 1478, 962, RW, RH, ident=True)
    p.line('tntv', 'r_dk', card_a='1')
    p.line('r_dk', 'tdk', total=True, card='N')

    # recursive "trả lời" on TIN NHẮN THÀNH VIÊN (roles: gốc (1), trả lời (N))
    p.rel('r_tl', 'trả lời', 1168, 937, RW, RH)
    p.line('tntv', 'r_tl', points=[(1130, 690), (1130, 915)])
    p.line('tntv', 'r_tl', points=[(1207, 690), (1207, 915)])
    p.text('tl_goc', '<i>gốc (1)</i>', 1068, 740, 60, 24)
    p.text('tl_tl', '<i>trả lời (N)</i>', 1212, 740, 80, 24)

    # specialization: TIN NHẮN =d=> {TIN NHẮN HỆ THỐNG, TIN NHẮN THÀNH VIÊN}
    p.spec('s_d', 'd', 949, 460, 42)
    p.line('tn', 's_d', total=True)
    p.line('tnht', 's_d', subset=True)
    p.line('tntv', 's_d', subset=True)

    # category: ĐỐI TƯỢNG THAM CHIẾU ⊂ U(NGƯỜI DÙNG, PHƯƠNG ÁN LỊCH TRÌNH, ĐỊA ĐIỂM)
    p.spec('s_u', 'U', 2085, 549, 42)
    p.line('dttc', 's_u', subset=True)
    p.line('s_u', 'nd')
    p.line('s_u', 'palt')
    p.line('s_u', 'dd')

    # attributes
    def attrs(owner, items):
        for i, (name, x, y, kind) in enumerate(items):
            p.attr(f'{owner}_a{i}', name, x, y, kind)
            p.line(f'{owner}_a{i}', owner)

    attrs('tn', [('message_id', 617, 124, 'key'), ('matrix_event_id', 775, 124, 'normal'),
                 ('body', 919, 124, 'normal'), ('sent_at', 1029, 124, 'normal'),
                 ('edited_at', 1148, 124, 'normal'), ('deleted_at', 1281, 124, 'normal')])
    attrs('r_tc', [('kind (@ ! #)', 1517, 119, 'normal')])
    attrs('dttc', [('ref_id', 2085, 124, 'key')])
    attrs('tnht', [('event_type', 437, 653, 'normal')])
    attrs('tdk', [('file_no', 1304, 1337, 'partial'), ('object_key', 1427, 1337, 'normal'),
                  ('file_name', 1559, 1337, 'normal'), ('mime_type', 1687, 1337, 'normal'),
                  ('size_bytes', 1820, 1337, 'normal')])

    p.note('note', [
        '• Nội dung tin nhắn nằm trong phòng Matrix (Synapse); HarmoTrek giữ matrix_event_id để liên kết.',
        '• Chỉ tác giả sửa/xóa tin nhắn thành viên; xóa giữ dòng thay thế (deleted_at).',
        '• Không trả lời tin nhắn đã xóa.',
        '• Tham chiếu: @ người dùng, ! phương án, # địa điểm; người được tham chiếu chỉ nhận thông báo, '
        'không thêm quyền.',
    ], 20, 937, 555, 199, size=15)
    return p
