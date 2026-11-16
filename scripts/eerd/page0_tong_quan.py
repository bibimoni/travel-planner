"""0. Tổng quan — whole-system EERD (no attributes), from eerd/eerd-0-tong-quan.png.

Coordinates below are written in ORIGINAL image pixels and scaled by S on the way in, so
entities/relationships keep the library's default sizes (the overview PNG was rendered at ~1.43x).

Small page-local workarounds (the shared lib has no API for these):
  * _style(eid, extra)   append to an edge's style (exit/entry anchors, so lines touching the two
                         long bars stay vertical and parallel line pairs stay horizontal)
  * _pos(eid, i, pos)    move an edge label (cardinality) along a long routed edge
  * _bar(...)            long bar entity whose name is repeated 3 times (html table label)
"""
from eerd_lib import Page

S = 0.7  # original px -> draw.io units


def build():
    p = Page('eerd-0', '0. Tổng quan', 6340, 3040)
    p.title('EERD tổng thể hệ thống HarmoTrek', size=24)

    def sc(v):
        return round(v * S)

    def pt(pts):
        return [(sc(x), sc(y)) for x, y in pts] if pts else None

    def ent(cid, label, x, y, weak=False):
        p.entity(cid, label, sc(x), sc(y), weak=weak)

    def rel(cid, label, x, y, ident=False):
        p.rel(cid, label, sc(x), sc(y), ident=ident)

    def spec(cid, kind, x, y):
        p.spec(cid, kind, sc(x), sc(y))

    def cell(eid):
        for attrs, geo, children in p.cells:
            if attrs['id'] == eid:
                return attrs, geo, children
        raise KeyError(eid)

    def _style(eid, extra):
        cell(eid)[0]['style'] += extra

    def _pos(eid, i, pos):
        ch = cell(eid)[2]
        lid, val, _, size = ch[i]
        ch[i] = (lid, val, pos, size)

    def line(a, b, points=None, **kw):
        return p.line(a, b, points=pt(points), **kw)

    # ------------------------------------------------------------ the two bars
    BAR_L, BAR_R = 300, 8821
    BAR_W = BAR_R - BAR_L

    def _bar(cid, name, cy):
        cx = (BAR_L + BAR_R) / 2
        p.entity(cid, '', sc(cx), sc(cy), w=sc(BAR_W), h=sc(90))
        w3 = sc(BAR_W) // 3 - 4
        td = f'<td style="width:{w3}px;text-align:center;"><b>{name}</b></td>'
        cell(cid)[0]['value'] = (f'<table style="width:{sc(BAR_W) - 12}px;border-collapse:collapse;">'
                                 f'<tr>{td * 3}</tr></table>')

    _bar('ht', 'HỘI THOẠI', 169)
    _bar('nd', 'NGƯỜI DÙNG', 2449)

    def anchor(eid, end, bar, x, top):
        """Pin the bar end of edge `eid` at original x on the bar's top (top=True) or bottom."""
        fx = (x - BAR_L) / BAR_W
        k = 'exit' if end == 'src' else 'entry'
        _style(eid, f'{k}X={fx:.5f};{k}Y={0 if top else 1};{k}Dx=0;{k}Dy=0;')

    def to_ht(r, x, card, total=False):
        e = line(r, 'ht', card=card, total=total)
        anchor(e, 'tgt', 'ht', x, top=False)
        return e

    def to_nd(r, x, card, above=True, total=False):
        e = line(r, 'nd', card=card, total=total)
        anchor(e, 'tgt', 'nd', x, top=above)
        return e

    # ------------------------------------------------------------ entities
    ents = [
        ('nhom', 'NHÓM', 420, 1008), ('loimoi', 'LỜI MỜI', 960, 1008),
        ('lmcn', 'LỜI MỜI CÁ NHÂN', 1200, 1638), ('lkm', 'LIÊN KẾT MỜI', 1560, 1638),
        ('tn', 'TIN NHẮN', 1919, 708), ('tntv', 'TIN NHẮN THÀNH VIÊN', 1919, 1098),
        ('tnht', 'TIN NHẮN HỆ THỐNG', 2295, 1099), ('dttc', 'ĐỐI TƯỢNG THAM CHIẾU', 2670, 708),
        ('ycht', 'YÊU CẦU HỆ THỐNG', 3120, 708), ('bc', 'BÌNH CHỌN', 4020, 1008),
        ('palt', 'PHƯƠNG ÁN LỊCH TRÌNH', 4995, 1008), ('lt', 'LỊCH TRÌNH', 5445, 648),
        ('cdtk', 'CHUYẾN ĐI THAM KHẢO', 5895, 1008), ('dd', 'ĐỊA ĐIỂM', 6645, 1338),
        ('cd', 'CHUYẾN ĐI', 6270, 1668), ('dxdc', 'ĐỀ XUẤT ĐIỀU CHỈNH', 6270, 1998),
        ('dxdd', 'ĐỀ XUẤT ĐỊA ĐIỂM', 6645, 1998), ('qtv', 'QUẢN TRỊ VIÊN', 7695, 1608),
        ('qtht', 'QUẢN TRỊ HỆ THỐNG', 8145, 1608), ('sqtv', 'SIÊU QUẢN TRỊ VIÊN', 8145, 1218),
        ('nkqt', 'NHẬT KÝ QUẢN TRỊ', 8670, 1218),
        # below NGƯỜI DÙNG
        ('dtg', 'DANH TÍNH GOOGLE', 1245, 2912), ('pdn', 'PHIÊN ĐĂNG NHẬP', 1620, 2912),
        ('tb', 'THÔNG BÁO', 1995, 2912), ('kc', 'KHOẢN CHI', 3224, 2943),
        ('kctm', 'KHOẢN CHI THEO MÓN', 2849, 3469), ('sct', 'SỔ CHI TIÊU', 3899, 3693),
        ('qn', 'QUỸ NHÓM', 4575, 2943), ('kch', 'KHOẢN CHUYỂN', 5325, 2943),
        ('gq', 'GÓP QUỸ', 4950, 3469), ('bgq', 'BÀN GIAO QUỸ', 5325, 3499),
        ('trano', 'TRẢ NỢ', 5775, 3469), ('kn', 'KHOẢN NỢ', 6150, 2943),
    ]
    weak = [
        ('tdk', 'TỆP ĐÍNH KÈM', 2295, 1517), ('ycan', 'YÊU CẦU CÁ NHÂN', 3570, 1338),
        ('lc', 'LỰA CHỌN', 4515, 1008), ('mlt', 'MỤC LỊCH TRÌNH', 5445, 438),
        ('ttdg', 'TÓM TẮT ĐÁNH GIÁ', 7170, 1098), ('ndl', 'NGUỒN DỮ LIỆU', 7170, 1338),
        ('pbdd', 'PHIÊN BẢN ĐỊA ĐIỂM', 7170, 1578),
        ('hsst', 'HỒ SƠ SỞ THÍCH', 495, 2912), ('tknt', 'TÀI KHOẢN NHẬN TIỀN', 870, 2912),
        ('mon', 'MÓN', 2474, 2943), ('lskc', 'LỊCH SỬ KHOẢN CHI', 3899, 2943),
        ('ahd', 'ẢNH HÓA ĐƠN', 3524, 3543),
    ]
    for cid, label, x, y in ents:
        ent(cid, label, x, y)
    for cid, label, x, y in weak:
        ent(cid, label, x, y, weak=True)

    # ------------------------------------------------- relationships on HỘI THOẠI
    TOP = 378
    rel('r_cnr', 'có nhóm riêng', 329, TOP)
    to_ht('r_cnr', 329, '1', total=True)
    line('r_cnr', 'nhom', card='1')
    rel('r_taotu', 'tạo từ', 524, TOP)
    to_ht('r_taotu', 524, 'N')
    line('r_taotu', 'nhom', card='1')
    rel('r_chua', 'chứa', 1919, TOP)
    to_ht('r_chua', 1919, '1')
    line('r_chua', 'tn', card='N', total=True)
    rel('r_trong', 'trong', 3120, TOP)
    to_ht('r_trong', 3120, '1')
    line('r_trong', 'ycht', card='N', total=True)
    rel('r_cho_yc', 'cho', 3570, TOP, ident=True)
    to_ht('r_cho_yc', 3570, '1')
    line('r_cho_yc', 'ycan', card='N', total=True)
    rel('r_co_bc', 'có', 4020, TOP)
    to_ht('r_co_bc', 4020, '1')
    line('r_co_bc', 'bc', card='N', total=True)
    rel('r_thuoc', 'thuộc', 4995, TOP)
    to_ht('r_thuoc', 4995, '1')
    line('r_thuoc', 'palt', card='N', total=True)
    rel('r_bdt', 'bắt đầu từ', 5895, TOP)
    to_ht('r_bdt', 5895, 'N')
    line('r_bdt', 'cdtk', card='1')
    rel('r_co_cd', 'có', 6270, TOP)
    to_ht('r_co_cd', 6270, '1')
    e = line('r_co_cd', 'cd', card='N', total=True)
    _pos(e, 0, 0.9)
    # far left: HỘI THOẠI 1 — có — 1 SỔ CHI TIÊU (routed down the left margin)
    rel('r_co_sct', 'có', 120, 2448)
    e = line('ht', 'r_co_sct', card_a='1', points=[(120, 169)])
    _style(e, 'exitX=0;exitY=0.5;exitDx=0;exitDy=0;')
    _pos(e, 0, -0.75)
    e = line('r_co_sct', 'sct', card='1', total=True, points=[(120, 3693)])
    _pos(e, 0, 0.88)

    # ------------------------------------------------- upper area (between the bars)
    rel('r_moivao', 'mời vào', 689, 1008)
    line('nhom', 'r_moivao', card_a='1')
    line('r_moivao', 'loimoi', card='N', total=True)
    spec('s_lm', 'd', 1229, 1248)
    line('loimoi', 's_lm', total=True)
    line('lmcn', 's_lm', subset=True)
    line('lkm', 's_lm', subset=True)

    rel('r_thamchieu', 'tham chiếu', 2295, 708)
    line('tn', 'r_thamchieu', card_a='M')
    line('r_thamchieu', 'dttc', card='N')
    spec('s_tn', 'd', 1919, 903)
    line('tn', 's_tn', total=True)
    line('tntv', 's_tn', subset=True)
    line('tnht', 's_tn', subset=True)
    rel('r_traloi', 'trả lời', 1589, 1098)
    e = line('r_traloi', 'tntv', label='gốc (1)', label_pos=0.55, size=11)
    _style(e, 'exitX=0.75;exitY=0.25;exitDx=0;exitDy=0;entryX=0;entryY=0.25;entryDx=0;entryDy=0;')
    e = line('r_traloi', 'tntv', label='trả lời (N)', label_pos=0.55, size=11)
    _style(e, 'exitX=0.75;exitY=0.75;exitDx=0;exitDy=0;entryX=0;entryY=0.75;entryDx=0;entryDy=0;')
    rel('r_dinhkem_tn', 'đính kèm', 2107, 1307, ident=True)
    line('tntv', 'r_dinhkem_tn', card_a='1')
    line('r_dinhkem_tn', 'tdk', card='N', total=True)

    rel('r_thulai', 'thử lại', 2820, 468)
    e = line('r_thulai', 'ycht', label='bản gốc (1)', label_pos=0.6, size=11)
    _style(e, 'exitX=1;exitY=0.5;exitDx=0;exitDy=0;entryX=0.2;entryY=0;entryDx=0;entryDy=0;')
    e = line('r_thulai', 'ycht', label='lần thử lại (N)', label_pos=0.6, size=11)
    _style(e, 'exitX=0.5;exitY=1;exitDx=0;exitDy=0;entryX=0;entryY=0.3;entryDx=0;entryDy=0;')
    rel('r_dkq', 'đăng kết quả', 2865, 948)
    line('ycht', 'r_dkq', card_a='1')
    line('r_dkq', 'tnht', card='1')
    rel('r_gan_bc', 'gắn', 3345, 858)
    line('dttc', 'r_gan_bc', card_a='1')
    line('r_gan_bc', 'bc', card='N')
    rel('r_taora', 'tạo ra', 3750, 808)
    line('ycht', 'r_taora', card_a='1')
    line('r_taora', 'palt', card='N')
    rel('r_gom_bc', 'gồm', 4267, 1008, ident=True)
    line('bc', 'r_gom_bc', card_a='1', total=True)
    line('r_gom_bc', 'lc', card='N', total=True)
    rel('r_chon', 'chọn', 4755, 1338)
    line('ycan', 'r_chon', card_a='M')
    e = line('r_chon', 'dd', card='N')
    _pos(e, 0, 0.92)

    # category: ĐỐI TƯỢNG THAM CHIẾU = NGƯỜI DÙNG ∪ PHƯƠNG ÁN LỊCH TRÌNH ∪ ĐỊA ĐIỂM
    spec('s_u', 'U', 2669, 1818)
    line('dttc', 's_u', subset=True)
    e = line('s_u', 'nd')
    anchor(e, 'tgt', 'nd', 2669, top=True)
    e = line('s_u', 'palt', points=[(4932, 1818)])
    _style(e, f'entryX={0.5 - (4995 - 4932) * S / 180:.4f};entryY=1;entryDx=0;entryDy=0;')
    line('s_u', 'dd', points=[(2700, 1748), (6495, 1748)])

    # lịch trình
    rel('r_gom_lt', 'gồm', 5445, 543, ident=True)
    line('mlt', 'r_gom_lt', card_a='N', total=True)
    line('r_gom_lt', 'lt', card='1', total=True)
    rel('r_tai', 'tại', 5745, 663)
    line('mlt', 'r_tai', card_a='N', total=True)
    line('r_tai', 'dd', card='1')
    spec('s_lt', 'd', 5445, 828)
    line('lt', 's_lt', total=True)
    line('palt', 's_lt', subset=True)
    line('cdtk', 's_lt', subset=True)
    rel('r_dexuat_dc', 'đề xuất', 5633, 1502)
    line('palt', 'r_dexuat_dc', card_a='1')
    line('r_dexuat_dc', 'dxdc', card='1', total=True)
    rel('r_theolich', 'theo lịch', 5670, 1668)
    line('palt', 'r_theolich', card_a='1')
    line('r_theolich', 'cd', card='N', total=True)
    rel('r_dangthanh', 'đăng thành', 6135, 1218)
    line('cdtk', 'r_dangthanh', card_a='N', total=True)
    line('r_dangthanh', 'cd', card='1')
    rel('r_cho_cd', 'cho', 6270, 1833)
    line('cd', 'r_cho_cd', card_a='1')
    line('r_cho_cd', 'dxdc', card='N', total=True)
    # gỡ vi phạm: CHUYẾN ĐI THAM KHẢO N — 1 QUẢN TRỊ VIÊN (routed above)
    rel('r_gvp', 'gỡ vi phạm', 7170, 768)
    e = line('cdtk', 'r_gvp', card_a='N', points=[(6090, 1008), (6090, 768)])
    _style(e, 'exitX=1;exitY=0.5;exitDx=0;exitDy=0;')
    e = line('r_gvp', 'qtv', card='1', points=[(7695, 768)])
    _pos(e, 0, 0.85)

    # địa điểm
    rel('r_co_ttdg', 'có', 6930, 1188, ident=True)
    line('dd', 'r_co_ttdg', card_a='1')
    line('r_co_ttdg', 'ttdg', card='1', total=True)
    rel('r_conguon', 'có nguồn', 6930, 1338, ident=True)
    line('dd', 'r_conguon', card_a='1', total=True)
    line('r_conguon', 'ndl', card='N', total=True)
    rel('r_copb', 'có phiên bản', 6930, 1487, ident=True)
    line('dd', 'r_copb', card_a='1')
    line('r_copb', 'pbdd', card='N', total=True)
    rel('r_sua', 'sửa', 7433, 1608)
    line('pbdd', 'r_sua', card_a='N')
    line('r_sua', 'qtv', card='1')
    rel('r_taothanh', 'tạo thành', 6645, 1668)
    line('dd', 'r_taothanh', card_a='1')
    line('r_taothanh', 'dxdd', card='1')
    rel('r_duyet', 'duyệt', 7170, 1998)
    line('dxdd', 'r_duyet', card_a='N')
    line('r_duyet', 'qtv', card='1')
    # gắn: ĐỊA ĐIỂM 1 — N KHOẢN CHI (routed around the right edge and the bottom)
    rel('r_gan_kc', 'gắn', 8925, 2448)
    e = line('dd', 'r_gan_kc', card_a='1', points=[(6645, 708), (8925, 708)])
    _style(e, 'exitX=0.5;exitY=0;exitDx=0;exitDy=0;')
    _pos(e, 0, -0.85)
    e = line('r_gan_kc', 'kc', card='N', points=[(8925, 4309), (3279, 4309)])
    _style(e, f'entryX={0.5 + (3279 - 3224) * S / 180:.4f};entryY=1;entryDx=0;entryDy=0;')
    _pos(e, 0, 0.93)

    # quản trị
    rel('r_thuchien_qt', 'thực hiện', 8408, 1218)
    line('sqtv', 'r_thuchien_qt', card_a='1')
    line('r_thuchien_qt', 'nkqt', card='N', total=True)
    line('sqtv', 'qtv', subset=True)
    spec('s_o', 'o', 7920, 2045)
    e = line('s_o', 'nd')
    anchor(e, 'tgt', 'nd', 7920, top=True)
    line('qtv', 's_o', subset=True)
    line('qtht', 's_o', subset=True)

    # ------------------------------------------------- relationships on top of NGƯỜI DÙNG
    UP = 2252
    for cid, label, x, other, ocard, ndcard, total, ident in [
        ('r_ltv', 'là thành viên', 420, 'nhom', 'N', 'M', True, False),
        ('r_gui_lm', 'gửi', 960, 'loimoi', 'N', '1', True, False),
        ('r_duocmoi', 'được mời', 1200, 'lmcn', 'N', '1', True, False),
        ('r_tgq', 'tham gia qua', 1560, 'lkm', 'N', 'M', False, False),
        ('r_viet', 'viết', 1919, 'tntv', 'N', '1', True, False),
        ('r_gui_yc', 'gửi', 3120, 'ycht', 'N', '1', True, False),
        ('r_khai_yc', 'khai', 3570, 'ycan', 'N', '1', True, True),
        ('r_tao_bc', 'tạo', 4019, 'bc', 'N', '1', True, False),
        ('r_bophieu', 'bỏ phiếu', 4514, 'lc', 'N', 'M', False, False),
        ('r_giu', 'giữ', 4995, 'palt', 'N', '1', False, False),
        ('r_latacgia', 'là tác giả', 5895, 'cdtk', 'N', '1', True, False),
        ('r_gui_dc', 'gửi', 6120, 'dxdc', 'N', '1', True, False),
        ('r_apdung', 'áp dụng', 6420, 'dxdc', 'N', '1', False, False),
        ('r_dexuat_dd', 'đề xuất', 6645, 'dxdd', 'N', '1', True, False),
        ('r_adc', 'áp dụng cho', 8670, 'nkqt', 'N', '1', True, False),
    ]:
        rel(cid, label, x, UP, ident=ident)
        line(cid, other, card=ocard, total=total)
        to_nd(cid, x, ndcard, above=True)

    # ------------------------------------------------- relationships below NGƯỜI DÙNG
    DN = 2643
    for cid, label, x, other, ocard, ndcard, total, ident in [
        ('r_co_hs', 'có', 495, 'hsst', '1', '1', True, True),
        ('r_khai_tk', 'khai', 870, 'tknt', '1', '1', True, True),
        ('r_lienket', 'liên kết', 1245, 'dtg', '1', '1', True, False),
        ('r_mo', 'mở', 1620, 'pdn', 'N', '1', True, False),
        ('r_nhan_tb', 'nhận', 1995, 'tb', 'N', '1', True, False),
        ('r_gancho', 'gán cho', 2474, 'mon', 'M', 'N', True, False),
        ('r_ghi', 'ghi', 3014, 'kc', 'N', '1', True, False),
        ('r_tra', 'trả', 3224, 'kc', 'N', 'M', False, False),
        ('r_chiuphan', 'chịu phần', 3434, 'kc', 'N', 'M', True, False),
        ('r_thuchien_kc', 'thực hiện', 3899, 'lskc', 'N', '1', True, False),
        ('r_giuquy', 'giữ quỹ', 4469, 'qn', 'N', '1', True, False),
        ('r_mgr', 'mức góp riêng', 4680, 'qn', 'N', 'M', False, False),
        ('r_chuyen', 'chuyển', 5220, 'kch', 'N', '1', True, False),
        ('r_nhan_kc', 'nhận', 5430, 'kch', 'N', '1', True, False),
        ('r_no', 'nợ', 6045, 'kn', 'N', '1', True, False),
        ('r_duocnhan', 'được nhận', 6255, 'kn', 'N', '1', True, False),
    ]:
        rel(cid, label, x, DN, ident=ident)
        line(cid, other, card=ocard, total=total)
        to_nd(cid, x, ndcard, above=False)

    # ------------------------------------------------- chi tiêu nhóm
    rel('r_colichsu', 'có lịch sử', 3562, 2943, ident=True)
    line('kc', 'r_colichsu', card_a='1')
    line('r_colichsu', 'lskc', card='N', total=True)
    rel('r_gom_mon', 'gồm', 2662, 3206, ident=True)
    line('mon', 'r_gom_mon', card_a='N', total=True)
    line('r_gom_mon', 'kctm', card='1', total=True)
    spec('s_kc', 'd', 3224, 3214)
    line('kc', 's_kc', label='split_method', label_pos=0.1, size=11)
    line('kctm', 's_kc', subset=True, label='theo món', label_pos=0.55, size=11)
    rel('r_dinhkem_kc', 'đính kèm', 3374, 3243, ident=True)
    line('kc', 'r_dinhkem_kc', card_a='1')
    line('r_dinhkem_kc', 'ahd', card='N', total=True)
    rel('r_gom_sct', 'gồm', 3562, 3318)
    line('kc', 'r_gom_sct', card_a='N', total=True)
    line('r_gom_sct', 'sct', card='1')
    rel('r_chituquy', 'chi từ quỹ', 3899, 3243)
    line('kc', 'r_chituquy', card_a='N')
    line('r_chituquy', 'qn', card='1')
    rel('r_co_qn', 'có', 4237, 3318)
    line('qn', 'r_co_qn', card_a='1', total=True)
    line('r_co_qn', 'sct', card='1')
    rel('r_gopvao', 'góp vào', 4763, 3206)
    line('qn', 'r_gopvao', card_a='1')
    line('r_gopvao', 'gq', card='N', total=True)
    rel('r_bangiao', 'bàn giao', 4995, 3228)
    line('qn', 'r_bangiao', card_a='1')
    line('r_bangiao', 'bgq', card='N', total=True)
    spec('s_kch', 'd', 5325, 3214)
    line('kch', 's_kch', total=True)
    line('gq', 's_kch', subset=True)
    line('bgq', 's_kch', subset=True)
    line('trano', 's_kch', subset=True)
    rel('r_tracho', 'trả cho', 5963, 3206)
    line('kn', 'r_tracho', card_a='1')
    line('r_tracho', 'trano', card='N', total=True)
    # sinh ra: KHOẢN NỢ N — 1 SỔ CHI TIÊU (routed right and below)
    rel('r_sinhra', 'sinh ra', 5175, 3919)
    e = line('kn', 'r_sinhra', card_a='N', total=True, points=[(6450, 2943), (6450, 3919)])
    _style(e, 'exitX=1;exitY=0.5;exitDx=0;exitDy=0;')
    _pos(e, 0, -0.6)
    e = line('r_sinhra', 'sct', card='1', points=[(3899, 3919)])
    _pos(e, 0, 0.9)

    # ------------------------------------------------- legend + note
    p.legend(sc(7054), sc(2770))
    p.note('note', [
        '• Trang này gồm mọi thực thể, mối quan hệ, chuyên biệt hóa và kiểu hợp của hệ thống; '
        'thuộc tính nằm ở các trang 1–8.',
        '• HỘI THOẠI và NGƯỜI DÙNG là hai thực thể trung tâm, vẽ thành hai thanh dài; mỗi đường '
        'thẳng đứng chạm thanh là một mối quan hệ với thực thể đó.',
        '• Phía trên thanh NGƯỜI DÙNG: nhóm, tin nhắn, yêu cầu, bình chọn, lịch trình, địa điểm, '
        'quản trị. Phía dưới: tài khoản và chi tiêu nhóm.',
        '• Nội dung tin nhắn lưu ở Synapse (Matrix); các thực thể còn lại lưu ở PostgreSQL.',
    ], sc(7996), sc(2764), sc(780), sc(256) + 10, title='Cách đọc')
    return p
