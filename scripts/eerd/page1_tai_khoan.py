from eerd_lib import Page


def build():
    p = Page('eerd-1', '1. Tài khoản', 2300, 1630)
    p.title('1. Tài khoản, xác thực và quản trị nền tảng')

    # entities
    p.entity('nd', 'NGƯỜI DÙNG', 904, 582)
    p.entity('hsst', 'HỒ SƠ SỞ THÍCH', 339, 582, weak=True)
    p.entity('dtg', 'DANH TÍNH GOOGLE', 1470, 582)
    p.entity('tknt', 'TÀI KHOẢN NHẬN TIỀN', 339, 845, weak=True)
    p.entity('pdn', 'PHIÊN ĐĂNG NHẬP', 1470, 845)
    p.entity('qtv', 'QUẢN TRỊ VIÊN', 662, 1047)
    p.entity('qtht', 'QUẢN TRỊ HỆ THỐNG', 1147, 1047)
    p.entity('sqtv', 'SIÊU QUẢN TRỊ VIÊN', 662, 1290)
    p.entity('nkqt', 'NHẬT KÝ QUẢN TRỊ', 1147, 1492)

    # relationships
    p.rel('r_co', 'có', 621, 582, ident=True)
    p.line('hsst', 'r_co', total=True, card_a='1')
    p.line('r_co', 'nd', card='1')
    p.rel('r_lk', 'liên kết', 1187, 582)
    p.line('nd', 'r_lk', card_a='1')
    p.line('r_lk', 'dtg', total=True, card='1')
    p.rel('r_khai', 'khai', 621, 765, ident=True)
    p.line('nd', 'r_khai', card_a='1')
    p.line('r_khai', 'tknt', total=True, card='1')
    p.rel('r_mo', 'mở', 1187, 765)
    p.line('nd', 'r_mo', card_a='1')
    p.line('r_mo', 'pdn', total=True, card='N')
    p.rel('r_th', 'thực hiện', 904, 1391)
    p.line('sqtv', 'r_th', card_a='1')
    p.line('r_th', 'nkqt', total=True, card='N')
    p.rel('r_adc', 'áp dụng cho', 1470, 1189)
    p.line('nd', 'r_adc', card_a='1')
    p.line('r_adc', 'nkqt', total=True, card='N')

    # specialization: NGƯỜI DÙNG -> o -> {QTV, QTHT}; QTV ⊃ SQTV
    p.spec('s_o', 'o', 904, 886)
    p.line('nd', 's_o')
    p.line('qtv', 's_o', subset=True)
    p.line('qtht', 's_o', subset=True)
    p.line('sqtv', 'qtv', subset=True)

    # attributes
    for i, (name, x, y, kind) in enumerate([
        ('user_id', 599, 492, 'key'), ('email', 705, 492, 'normal'), ('username', 815, 492, 'normal'),
        ('display_name', 941, 492, 'normal'), ('phone', 1064, 492, 'normal'),
        ('password_hash', 1190, 492, 'normal'), ('avatar_url', 652, 444, 'normal'),
        ('email_verified_at', 803, 444, 'normal'), ('is_locked', 950, 444, 'normal'),
        ('created_at', 1074, 444, 'normal'),
    ]):
        p.attr(f'nd_a{i}', name, x, y, kind)
        p.line(f'nd_a{i}', 'nd')
    p.attr('nd_ts', 'tracking_settings', 1224, 444)
    p.line('nd_ts', 'nd')
    for i, (name, x) in enumerate([('gps_enabled', 1054), ('show_hints', 1160),
                                   ('remind_before_min', 1286), ('radius_m', 1405)]):
        p.attr(f'nd_ts{i}', name, x, 397)
        p.line(f'nd_ts{i}', 'nd_ts')

    def attrs(owner, x, items):
        for i, (name, y, kind) in enumerate(items):
            p.attr(f'{owner}_a{i}', name, x, y, kind)
            p.line(f'{owner}_a{i}', owner)

    attrs('hsst', 144, [('place_types', 502, 'multi'), ('activities', 542, 'multi'),
                        ('avoid_list', 583, 'multi'), ('personal_limits', 623, 'normal'),
                        ('updated_at', 664, 'normal')])
    attrs('tknt', 148, [('bank_bin', 785, 'normal'), ('account_number', 825, 'normal'),
                        ('account_holder', 866, 'normal'), ('updated_at', 906, 'normal')])
    attrs('dtg', 1654, [('google_sub', 543, 'key'), ('google_email', 583, 'normal'),
                        ('linked_at', 623, 'normal')])
    attrs('pdn', 1674, [('session_id', 744, 'key'), ('refresh_token_hash', 785, 'normal'),
                        ('device_info', 825, 'normal'), ('created_at', 866, 'normal'),
                        ('expires_at', 906, 'normal'), ('revoked_at', 946, 'normal')])
    attrs('nkqt', 1331, [('log_id', 1391, 'key'), ('action', 1431, 'normal'),
                         ('role_before', 1472, 'normal'), ('role_after', 1512, 'normal'),
                         ('reason', 1552, 'normal'), ('performed_at', 1593, 'normal')])
    p.attr('qtv_a0', 'granted_at', 484, 1047)
    p.line('qtv_a0', 'qtv')
    p.attr('qtht_a0', 'granted_at', 1324, 1047)
    p.line('qtht_a0', 'qtht')
    p.attr('sqtv_a0', 'seeded_at', 488, 1290)
    p.line('sqtv_a0', 'sqtv')

    p.note('note', [
        '• email và username là duy nhất; password_hash có thể rỗng khi tài khoản chỉ đăng nhập bằng Google.',
        '• Vai trò quản trị gắn với tài khoản (chồng lấp: một tài khoản có thể vừa là Quản trị viên vừa là '
        'Quản trị hệ thống).',
        '• Siêu quản trị viên là lớp con của Quản trị viên, được seed khi khởi tạo, không cấp/thu hồi/khóa '
        'qua giao diện.',
        '• NK.action ∈ {cấp vai trò, thu hồi vai trò, khóa, mở khóa}.',
        '• phone và account_number được mã hóa khi lưu (NFR-02).',
    ], 16, 1432, 444, 175)
    p.legend(1815, 80)
    return p
