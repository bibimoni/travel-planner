from eerd_lib import Page


def build():
    p = Page('eerd-5', '5. Địa điểm', 2180, 1720)
    p.title('5. Địa điểm, nguồn dữ liệu và đề xuất địa điểm', x=20, y=14)

    # entities
    p.entity('ndl', 'NGUỒN DỮ LIỆU', 446, 674, weak=True)
    p.entity('dd', 'ĐỊA ĐIỂM', 1148, 674)
    p.entity('ttdg', 'TÓM TẮT ĐÁNH GIÁ', 1851, 674, weak=True)
    p.entity('pbdd', 'PHIÊN BẢN ĐỊA ĐIỂM', 847, 1151, weak=True)
    p.entity('dxdd', 'ĐỀ XUẤT ĐỊA ĐIỂM', 1650, 1151)
    p.entity('qtv', 'QUẢN TRỊ VIÊN', 1148, 1527, ghost=True)
    p.entity('nd', 'NGƯỜI DÙNG', 1650, 1652, ghost=True)

    # relationships
    p.rel('r_cn', 'có nguồn', 797, 674, ident=True)
    p.line('ndl', 'r_cn', total=True, card_a='N')
    p.line('r_cn', 'dd', total=True, card='1')
    p.rel('r_co', 'có', 1499, 674, ident=True)
    p.line('dd', 'r_co', card_a='1')
    p.line('r_co', 'ttdg', total=True, card='1')
    p.rel('r_cpb', 'có phiên bản', 972, 925, ident=True)
    p.line('dd', 'r_cpb', card_a='1')
    p.line('r_cpb', 'pbdd', total=True, card='N')
    p.rel('r_tt', 'tạo thành', 1449, 925)
    p.line('dd', 'r_tt', card_a='1')
    p.line('r_tt', 'dxdd', card='1')
    p.rel('r_sua', 'sửa', 972, 1352)
    p.line('pbdd', 'r_sua', card_a='N')
    p.line('r_sua', 'qtv', card='1')
    p.rel('r_duyet', 'duyệt', 1399, 1352)
    p.line('dxdd', 'r_duyet', card_a='N')
    p.line('r_duyet', 'qtv', card='1')
    p.rel('r_dx', 'đề xuất', 1650, 1427)
    p.line('dxdd', 'r_dx', total=True, card_a='N')
    p.line('r_dx', 'nd', card='1')

    # attributes
    def attrs(owner, items):
        for i, (name, x, y, kind) in enumerate(items):
            p.attr(f'{owner}_a{i}', name, x, y, kind)
            p.line(f'{owner}_a{i}', owner)

    attrs('ndl', [('source_name', 217, 549, 'partial'), ('external_id', 217, 599, 'normal'),
                  ('rating', 217, 649, 'normal'), ('rating_scale', 217, 699, 'normal'),
                  ('rating_count', 217, 749, 'normal'), ('fetched_at', 217, 799, 'normal')])
    attrs('dd', [('place_id', 857, 561, 'key'), ('name', 992, 561, 'normal'),
                 ('category', 1128, 561, 'normal'), ('opening_hours', 1289, 561, 'multi'),
                 ('cost', 1446, 561, 'normal'), ('visit_duration_min', 918, 501, 'normal'),
                 ('osm_tags', 1100, 501, 'normal'), ('contact', 1237, 501, 'normal'),
                 ('website', 1370, 501, 'normal'), ('trust_level', 1520, 501, 'normal'),
                 ('verification_status', 895, 441, 'normal'),
                 ('operating_status', 1115, 441, 'normal'), ('updated_at', 1297, 441, 'normal')])
    p.attr('dd_loc', 'location', 1446, 441)
    p.line('dd_loc', 'dd')
    p.attr('dd_loc0', 'lat', 1396, 383)
    p.line('dd_loc0', 'dd_loc')
    p.attr('dd_loc1', 'lon', 1497, 383)
    p.line('dd_loc1', 'dd_loc')
    attrs('ttdg', [('highlights', 2080, 549, 'normal'), ('pros_cons', 2080, 599, 'normal'),
                   ('tips', 2080, 649, 'normal'), ('review_count', 2080, 699, 'normal'),
                   ('period', 2080, 749, 'normal'), ('generated_at', 2080, 799, 'normal')])
    attrs('pbdd', [('revision_no', 622, 1051, 'partial'), ('changes', 622, 1101, 'normal'),
                   ('source', 622, 1151, 'normal'), ('reason', 622, 1201, 'normal'),
                   ('edited_at', 622, 1251, 'normal')])
    attrs('dxdd', [('proposal_id', 1883, 900, 'key'), ('name', 1883, 950, 'normal'),
                   ('location', 1883, 1000, 'normal'), ('category', 1883, 1050, 'normal'),
                   ('opening_hours', 1883, 1101, 'normal'), ('cost', 1883, 1151, 'normal'),
                   ('info_source', 1883, 1201, 'normal'), ('status', 1883, 1251, 'normal'),
                   ('reject_reason', 1883, 1301, 'normal'), ('created_at', 1883, 1352, 'normal'),
                   ('reviewed_at', 1883, 1402, 'normal')])

    p.note('note', [
        '• location là tọa độ (PostGIS); osm_tags và opening_hours lưu JSONB.',
        '• verification_status ∈ {đã xác minh, chưa xác minh}; operating_status ∈ '
        '{hoạt động, ngừng hoạt động}.',
        '• NGUỒN: source_name ∈ {OpenStreetMap, Google Places, Tripadvisor, người đề xuất}; '
        'điểm đánh giá luôn đi kèm thang điểm và số lượt.',
        '• DXDD.status ∈ {chờ duyệt, đã chấp nhận, đã từ chối}.',
    ], 20, 97, 540, 194)
    return p
