"""Sinh data model mapping (lược đồ quan hệ) từ EERD, mỗi nhóm EERD một trang.

Format theo file mẫu Mapping.drawio: tên quan hệ in đậm bên trái, mỗi thuộc tính
là một ô 120x40, khóa chính gạch chân (khóa ghép: một đường kẻ chạy dưới các ô),
khóa ngoại là mũi tên từ ô FK tới ô khóa được tham chiếu.

Một model toàn cục: mỗi bảng khai báo một lần, gắn với nhóm sở hữu. Trên trang
nhóm N, bảng của nhóm N vẽ đầy đủ; bảng của nhóm khác vẽ dạng stub (viền đứt)
chỉ gồm khóa chính và các cột FK sinh ra từ mối liên kết thuộc nhóm N.

Chạy: python3 gen_mapping.py <out_dir>
"""
import html
import sys
from pathlib import Path

PAGES = {
    1: "1. Tài khoản, xác thực và quản trị nền tảng",
    2: "2. Nhóm, hội thoại và lời mời",
    3: "3. Tin nhắn, tệp đính kèm và tham chiếu",
    4: "4. Yêu cầu hệ thống, yêu cầu cá nhân, bình chọn và thông báo",
    5: "5. Địa điểm, nguồn dữ liệu và đề xuất địa điểm",
    6: "6. Phương án lịch trình, chuyến đi và cộng đồng",
    7: "7. Sổ chi tiêu và khoản chi",
    8: "8. Quỹ nhóm, quyết toán và xác nhận chuyển tiền",
}
SHORT = {1: "1. Tài khoản", 2: "2. Nhóm, hội thoại", 3: "3. Tin nhắn", 4: "4. Yêu cầu",
         5: "5. Địa điểm", 6: "6. Lịch trình", 7: "7. Khoản chi", 8: "8. Quỹ và quyết toán"}
PAGE_FILE = {
    1: "mapping-1-tai-khoan", 2: "mapping-2-nhom-hoi-thoai", 3: "mapping-3-tin-nhan",
    4: "mapping-4-yeu-cau", 5: "mapping-5-dia-diem", 6: "mapping-6-lich-trinh",
    7: "mapping-7-khoan-chi", 8: "mapping-8-quy-quyet-toan",
}

TABLES = {}   # key -> dict(label, page, cols=[...])
ORDER = []


def T(key, label, page, *cols):
    """cols: (name, opts) với opts: pk=True, fk=(table, col), rel=[pages]."""
    cs = []
    for c in cols:
        if isinstance(c, str):
            c = (c, {})
        name, o = c
        cs.append(dict(name=name, pk=o.get("pk", False), fk=o.get("fk"),
                       rel=o.get("rel", [page] if o.get("fk") else [])))
    TABLES[key] = dict(key=key, label=label, page=page, cols=cs)
    ORDER.append(key)


def pk(name, fk=None, rel=None):
    o = {"pk": True}
    if fk:
        o["fk"] = fk
    if rel:
        o["rel"] = rel
    return (name, o)


def fk(name, target, rel=None):
    o = {"fk": target}
    if rel:
        o["rel"] = rel
    return (name, o)


# ---------------------------------------------------------------- 1. Tài khoản
T("nd", "Người dùng", 1, pk("user_id"), "email", "username", "password_hash", "type",
  "is_locked", "created_at")
T("kdl", "Khách du lịch", 1, pk("user_id", ("nd", "user_id")), "display_name", "phone",
  "avatar_url", "email_verified_at", "google_linked_at", "terms_accepted_at",
  "terms_accepted_version", "gps_enabled", "show_hints", "remind_before_min", "radius_m",
  "bank_bin", "account_number", "account_holder", "bank_updated_at",
  fk("ref_id", ("dttc", "ref_id"), rel=[1, 3]))
T("hsst", "Hồ sơ sở thích", 1, pk("user_id", ("kdl", "user_id")), "travel_pace",
  "personal_limits", "is_onboarded", "updated_at")
T("hs_pt", "HỒ SƠ SỞ THÍCH_PLACE_TYPE\n(Loại địa điểm ưa thích)", 1, pk("user_id", ("hsst", "user_id")), pk("place_type"))
T("hs_ac", "HỒ SƠ SỞ THÍCH_ACTIVITY\n(Hoạt động ưa thích)", 1, pk("user_id", ("hsst", "user_id")), pk("activity"))
T("hs_av", "HỒ SƠ SỞ THÍCH_AVOID_LIST\n(Danh sách tránh)", 1, pk("user_id", ("hsst", "user_id")), pk("avoid_item"))
T("pdn", "Phiên đăng nhập", 1, pk("session_id"), "refresh_token_hash", "device_info",
  "created_at", "expires_at", "revoked_at", fk("user_id", ("nd", "user_id")))
T("adm", "Admin", 1, pk("user_id", ("nd", "user_id")), "role")
T("badm", "Business admin", 1, pk("user_id", ("adm", "user_id")), "granted_at",
  fk("created_by", ("sadm", "user_id")))
T("sadm", "System admin", 1, pk("user_id", ("adm", "user_id")), "seeded_at")
T("alog", "Audit log", 1, pk("log_id"), "action", "event_type", "category", "target_type",
  "target_id", "summary", "reason", "detail", "ip_address", "user_agent", "result",
  "occurred_at", fk("user_id", ("nd", "user_id")))

# ------------------------------------------------------- 2. Nhóm, hội thoại
T("nhom", "Nhóm", 2, pk("group_id"), "name", "description", "status", "created_at",
  "archived_at")
T("ht", "Hội thoại", 2, pk("conversation_id"), "matrix_room_id", "created_at",
  fk("group_id", ("nhom", "group_id")))
T("tvn", "Là thành viên", 2, pk("group_id", ("nhom", "group_id")),
  pk("user_id", ("kdl", "user_id")), "role", "joined_at", "left_at")
T("lm", "Lời mời", 2, pk("invite_id"), "type", "token", "status", "created_at", "expires_at",
  fk("group_id", ("nhom", "group_id")), fk("sender_id", ("kdl", "user_id")))
T("nlm", "Nhận", 2, pk("invite_id", ("lm", "invite_id")),
  pk("user_id", ("kdl", "user_id")), "channel", "responded_at", "is_accepted")

# ------------------------------------------------------------ 3. Tin nhắn
T("tn", "Tin nhắn", 3, pk("matrix_event_id"), "type", "body", "sent_at",
  fk("conversation_id", ("ht", "conversation_id")),
  fk("reply_to_id", ("tn", "matrix_event_id")))
T("tnht", "Tin nhắn hệ thống", 3, pk("matrix_event_id", ("tn", "matrix_event_id")),
  "event_type")
T("tntv", "Tin nhắn thành viên", 3, pk("matrix_event_id", ("tn", "matrix_event_id")),
  "edited_at", "deleted_at", fk("author_id", ("kdl", "user_id")))
T("tdk", "Tệp đính kèm", 3, pk("matrix_event_id", ("tntv", "matrix_event_id")), pk("file_no"),
  "object_key", "file_name", "mime_type", "size_bytes")
T("dttc", "Đối tượng tham chiếu", 3, pk("ref_id"))
T("thc", "Tham chiếu", 3, pk("matrix_event_id", ("tn", "matrix_event_id")),
  pk("ref_id", ("dttc", "ref_id")))

# ------------------------------------------------------------- 4. Yêu cầu
T("tb", "Thông báo", 4, pk("notification_id"), "type", "title", "body", "channel", "link",
  "read_at", "created_at", fk("user_id", ("nd", "user_id")))
T("ycht", "Yêu cầu hệ thống", 4, pk("request_id"), "kind", "body", "status", "stage",
  "visibility", "result", "job_id", "trace_id", "created_at", "finished_at",
  fk("user_id", ("kdl", "user_id")), fk("conversation_id", ("ht", "conversation_id")),
  fk("retry_of_id", ("ycht", "request_id")),
  fk("source_event_id", ("tntv", "matrix_event_id")),
  fk("result_event_id", ("tnht", "matrix_event_id")))
T("yccn", "Yêu cầu cá nhân", 4, pk("user_id", ("kdl", "user_id")),
  pk("trip_id", ("cd", "trip_id")), "budget_max", "energy_limit", "constraints", "status",
  "confirmed_at")
T("yc_dr", "YÊU CẦU CÁ NHÂN_DATE_RANGE\n(Khoảng ngày)", 4, pk("user_id", ("yccn", "user_id")),
  pk("trip_id", ("yccn", "trip_id")), pk("start_date"), pk("end_date"))
T("yc_sf", "YÊU CẦU CÁ NHÂN_SHARED_FIELD\n(Trường chia sẻ)", 4, pk("user_id", ("yccn", "user_id")),
  pk("trip_id", ("yccn", "trip_id")), pk("field_name"))
T("chon", "Chọn", 4, pk("user_id", ("yccn", "user_id")),
  pk("trip_id", ("yccn", "trip_id")), pk("place_id", ("dd", "place_id")), "level",
  "chosen_at")
T("bc", "Bình chọn", 4, pk("poll_id"), "question", "status", "allow_multiple", "close_at",
  "closed_at", "created_at", fk("creator_id", ("kdl", "user_id")),
  fk("conversation_id", ("ht", "conversation_id")), fk("ref_id", ("dttc", "ref_id")))
T("lc", "Lựa chọn", 4, pk("poll_id", ("bc", "poll_id")), pk("option_no"), "label",
  fk("ref_id", ("dttc", "ref_id")), fk("added_by", ("kdl", "user_id")), "added_at")
T("bp", "Bỏ phiếu", 4, pk("user_id", ("kdl", "user_id")), pk("poll_id", ("lc", "poll_id")),
  pk("option_no", ("lc", "option_no")), "voted_at")

# ------------------------------------------------------------ 5. Địa điểm
T("dd", "Địa điểm", 5, pk("place_id"), "name", "description", "address", "category", "cost",
  "visit_duration_min", "lat", "lon", "osm_tags", "contact", "website",
  "verification_status", "operating_status", "cover_object_key", "cover_name",
  "cover_mime_type", "cover_size_bytes", "updated_at",
  fk("ref_id", ("dttc", "ref_id"), rel=[3, 5]))
T("dd_oh", "ĐỊA ĐIỂM_OPENING_HOURS\n(Giờ mở cửa địa điểm)", 5, pk("place_id", ("dd", "place_id")), pk("opening_hours"))
T("ndl", "Nguồn dữ liệu", 5, pk("place_id", ("dd", "place_id")), pk("source_name"),
  "external_id", "rating", "rating_scale", "rating_count", "fetched_at")
T("ttdg", "Tóm tắt đánh giá", 5, pk("place_id", ("dd", "place_id")), "highlights",
  "pros_cons", "tips", "review_count", "period", "generated_at")
T("pbdd", "Phiên bản địa điểm", 5, pk("place_id", ("dd", "place_id")), pk("revision_no"),
  "changes", "source", "reason", "edited_at", fk("editor_id", ("badm", "user_id")))
T("dxdd", "Đề xuất địa điểm", 5, pk("proposal_id"), "name", "description", "address",
  "category", "cost", "lat", "lon", "info_source", "cover_object_key", "cover_name",
  "cover_mime_type", "cover_size_bytes", "status", "reason", "created_at", "reviewed_at",
  fk("proposer_id", ("kdl", "user_id")), fk("reviewer_id", ("badm", "user_id")),
  fk("place_id", ("dd", "place_id")))
T("dx_oh", "ĐỀ XUẤT ĐỊA ĐIỂM_OPENING_HOURS\n(Giờ mở cửa đề xuất)", 5, pk("proposal_id", ("dxdd", "proposal_id")),
  pk("opening_hours"))

# ------------------------------------------------------------ 6. Lịch trình
T("lt", "Lịch trình", 6, pk("itinerary_id"), "title", "start_date", "end_date", "created_at")
T("mlt", "Mục lịch trình", 6, pk("itinerary_id", ("lt", "itinerary_id")), pk("day_no"),
  pk("seq_no"), "depart_at", "arrive_at", "travel_mode", "est_cost",
  fk("place_id", ("dd", "place_id")))
T("pa", "Phương án lịch trình", 6, pk("itinerary_id", ("lt", "itinerary_id")), "status",
  "feasibility", "input_snapshot", "deleted_at", fk("trip_id", ("cd", "trip_id")),
  fk("request_id", ("ycht", "request_id"), rel=[4, 6]), fk("kept_by", ("kdl", "user_id")),
  "kept_at", fk("ref_id", ("dttc", "ref_id"), rel=[3, 6]))
T("cdtk", "Chuyến đi tham khảo", 6, pk("itinerary_id", ("lt", "itinerary_id")),
  "description", "status", "published_at", "unpublished_at",
  fk("trip_id", ("cd", "trip_id")), fk("author_id", ("kdl", "user_id")),
  fk("removed_by", ("badm", "user_id")), "reason_code", "note", "removed_at")
T("cdtk_tag", "CHUYẾN ĐI THAM KHẢO_TAG\n(Thẻ chuyến đi tham khảo)", 6, pk("itinerary_id", ("cdtk", "itinerary_id")),
  pk("tag"))
T("cd", "Chuyến đi", 6, pk("trip_id"), "status", "created_at", "confirmed_at", "started_at",
  "ended_at", fk("group_id", ("nhom", "group_id"), rel=[2, 6]),
  fk("source_group_id", ("nhom", "group_id"), rel=[2, 6]),
  fk("schedule_id", ("pa", "itinerary_id")), fk("origin_id", ("cdtk", "itinerary_id")))
T("dxdc", "Đề xuất điều chỉnh", 6, pk("adjustment_id"), "reason", "diff_summary", "status",
  "created_at", fk("itinerary_id", ("pa", "itinerary_id")), fk("trip_id", ("cd", "trip_id")),
  fk("sender_id", ("kdl", "user_id")), fk("applied_by", ("kdl", "user_id")), "applied_at")

# ------------------------------------------------------------ 7. Khoản chi
T("sct", "Sổ chi tiêu", 7, pk("ledger_id"), "status", "settled_at",
  fk("trip_id", ("cd", "trip_id")))
T("kc", "Khoản chi", 7, pk("expense_id"), "amount", "description", "category", "spent_at",
  "split_method", "free_place_name", "created_at", "deleted_at",
  fk("ledger_id", ("sct", "ledger_id")), fk("recorder_id", ("kdl", "user_id")),
  fk("place_id", ("dd", "place_id")), fk("fund_id", ("qn", "fund_id")), "fund_amount")
T("kctm", "Khoản chi theo món", 7, pk("expense_id", ("kc", "expense_id")), "tax",
  "service_fee", "discount")
T("mon", "Món", 7, pk("expense_id", ("kctm", "expense_id")), pk("item_no"), "name",
  "unit_price", "quantity")
T("gan", "Gán cho", 7, pk("expense_id", ("mon", "expense_id")),
  pk("item_no", ("mon", "item_no")), pk("user_id", ("kdl", "user_id")), "shares")
T("tra", "Trả", 7, pk("expense_id", ("kc", "expense_id")),
  pk("user_id", ("kdl", "user_id")), "paid_amount")
T("chiu", "Chịu phần", 7, pk("expense_id", ("kc", "expense_id")),
  pk("user_id", ("kdl", "user_id")), "share_amount", "shares")
T("lskc", "Lịch sử khoản chi", 7, pk("expense_id", ("kc", "expense_id")), pk("version_no"),
  "action", "snapshot", "changed_at", fk("actor_id", ("kdl", "user_id")))
T("ahd", "Ảnh hóa đơn", 7, pk("expense_id", ("kc", "expense_id")), pk("photo_no"),
  "object_key", "ocr_suggestion", "uploaded_at")

# ------------------------------------------------------- 8. Quỹ và quyết toán
T("qn", "Quỹ nhóm", 8, pk("fund_id"), "suggested_amount", "due_date", "created_at",
  fk("ledger_id", ("sct", "ledger_id")), fk("holder_id", ("kdl", "user_id")))
T("mgr", "Mức góp riêng", 8, pk("fund_id", ("qn", "fund_id")),
  pk("user_id", ("kdl", "user_id")), "amount")
T("kn", "Khoản nợ", 8, pk("debt_id"), "amount", "status", "created_at",
  fk("ledger_id", ("sct", "ledger_id")), fk("debtor_id", ("kdl", "user_id")),
  fk("creditor_id", ("kdl", "user_id")))
T("kch", "Khoản chuyển", 8, pk("transfer_id"), "amount", "received_amount", "reference_code",
  "method", "status", "marked_at", "confirmed_at", fk("sender_id", ("kdl", "user_id")),
  fk("receiver_id", ("kdl", "user_id")))
T("gq", "Góp quỹ", 8, pk("transfer_id", ("kch", "transfer_id")), fk("fund_id", ("qn", "fund_id")))
T("bgq", "Bàn giao quỹ", 8, pk("transfer_id", ("kch", "transfer_id")),
  fk("fund_id", ("qn", "fund_id")))
T("trn", "Trả nợ", 8, pk("transfer_id", ("kch", "transfer_id")),
  fk("debt_id", ("kn", "debt_id")))

# ------------------------------------------------------------------ layout
BOX_H = 40
X_LABEL = 20
LABEL_W = 220
X_COL0 = 250
LANE_X0 = 6
LANE_STEP = 10
SLOT = 10
GAP_PAD = 16
GAP_MIN = 40
FONT_W = 7.2


def col_w(name):
    return max(120, int(len(name) * FONT_W + 24) // 10 * 10)


def label_html(label):
    """Tên quan hệ giữ đúng như EERD (in đậm); phần dịch tiếng Việt, nếu có, nằm dòng dưới trong ngoặc."""
    name, _, note = label.partition("\n")
    return f"<b>{name}</b>" + (f"<br>{note}" if note else "")


def esc(s):
    return html.escape(s, quote=True)


def page_rows(p):
    """Trả về list (table_key, cols_to_show, is_stub) theo thứ tự hàng."""
    owned = [k for k in ORDER if TABLES[k]["page"] == p]
    show = {}
    for k in owned:
        show[k] = list(TABLES[k]["cols"])
    # bảng ngoài có cột FK do mối liên kết của trang này sinh ra
    for k in ORDER:
        t = TABLES[k]
        if t["page"] == p:
            continue
        extra = [c for c in t["cols"] if c["fk"] and p in c["rel"] and not c["pk"]]
        if extra:
            show[k] = [c for c in t["cols"] if c["pk"]] + extra
    # đóng: mọi đích FK cần vẽ phải có mặt
    changed = True
    while changed:
        changed = False
        for k in list(show):
            for c in show[k]:
                if not edge_wanted(p, k, c):
                    continue
                tk = c["fk"][0]
                if tk not in show:
                    show[tk] = [cc for cc in TABLES[tk]["cols"] if cc["pk"]]
                    changed = True
    stubs = [k for k in ORDER if k in show and TABLES[k]["page"] != p]
    return [(k, show[k], False) for k in owned] + [(k, show[k], True) for k in stubs]


def edge_wanted(p, k, c):
    if not c["fk"]:
        return False
    if TABLES[k]["page"] == p:
        return True
    return p in c["rel"] and not c["pk"]


def build_page(p):
    rows = page_rows(p)
    pid = f"m{p}"
    cells = []
    # vị trí ô
    pos = {}  # (table, col) -> (x, w, row_idx)
    for ri, (k, cols, stub) in enumerate(rows):
        x = X_COL0
        for c in cols:
            w = col_w(c["name"])
            pos[(k, c["name"])] = (x, w, ri)
            x += w
    # cạnh
    edges = []
    for ri, (k, cols, stub) in enumerate(rows):
        for c in cols:
            if edge_wanted(p, k, c):
                edges.append(dict(src=(k, c["name"]), dst=c["fk"], sr=ri,
                                  tr=pos[c["fk"]][2]))
    # số mũi tên vào mỗi ô đích -> entryX
    incoming = {}
    for e in edges:
        incoming.setdefault(e["dst"], []).append(e)
    for dst, es in incoming.items():
        es.sort(key=lambda e: (e["sr"], pos[e["src"]][0]))
        n = len(es)
        for i, e in enumerate(es):
            e["entryX"] = round((i + 1) / (n + 1), 3) if n > 1 else 0.5
    # slot trong khe dưới mỗi hàng: mũi tên đi vào nằm sát hàng (x tăng dần),
    # rồi tới các đường đi ra (x tăng dần) để hạn chế giao cắt
    slots = {}
    for e in edges:
        e["x_in"] = pos[e["dst"]][0] + pos[e["dst"]][1] * e["entryX"]
    for e in sorted((e for e in edges if e["sr"] != e["tr"]), key=lambda e: (e["tr"], e["x_in"])):
        e["t_slot"] = slots.setdefault(e["tr"], 0)
        slots[e["tr"]] += 1
    for e in sorted(edges, key=lambda e: (e["sr"], pos[e["src"]][0])):
        e["s_slot"] = slots.setdefault(e["sr"], 0)
        slots[e["sr"]] += 1
        if e["sr"] == e["tr"]:
            e["t_slot"] = e["s_slot"]
    # y của từng hàng
    y = 90
    row_y = []
    stub_start = next((i for i, r in enumerate(rows) if r[2]), None)
    for ri in range(len(rows)):
        if ri == stub_start:
            y += 60  # chừa chỗ cho dòng tiêu đề phần stub
        row_y.append(y)
        y = row_y[ri] + BOX_H + max(GAP_MIN, GAP_PAD * 2 + SLOT * max(0, slots.get(ri, 0) - 1))
    # lane trái
    cross = [e for e in edges if e["sr"] != e["tr"]]
    cross.sort(key=lambda e: abs(e["sr"] - e["tr"]))
    for i, e in enumerate(cross):
        e["lane"] = LANE_X0 - LANE_STEP * i
    # dời mọi thứ sang phải để không còn tọa độ x âm (export bị lệch khung)
    dx = 20 - min([e["lane"] for e in cross] + [X_LABEL])
    for e in cross:
        e["lane"] += dx
    pos = {k: (x + dx, w, r) for k, (x, w, r) in pos.items()}
    x_label = X_LABEL + dx

    # ---- cells
    title = PAGES[p]
    cells.append(f'<mxCell id="{pid}-title" value="{esc("Data model mapping – " + title)}" '
                 'style="text;html=1;align=left;verticalAlign=middle;fontStyle=1;'
                 'fontFamily=Helvetica;fontSize=22;" vertex="1" parent="1">'
                 f'<mxGeometry x="{x_label}" y="20" width="1200" height="40" as="geometry"/></mxCell>')
    if stub_start is not None:
        sy = row_y[stub_start] - 40
        cells.append(f'<mxCell id="{pid}-stubhdr" value="{esc("<i>Quan hệ thuộc nhóm khác (chỉ hiện khóa chính và cột khóa ngoại sinh ra từ mối liên kết của nhóm này)</i>")}" '
                     'style="text;html=1;align=left;verticalAlign=middle;fontSize=12;" vertex="1" parent="1">'
                     f'<mxGeometry x="{x_label}" y="{sy}" width="900" height="30" as="geometry"/></mxCell>')
    cid = {}
    for ri, (k, cols, stub) in enumerate(rows):
        t = TABLES[k]
        ry = row_y[ri]
        cells.append(f'<mxCell id="{pid}-{k}-lbl" value="{esc(label_html(t["label"]))}" '
                     'style="text;html=1;whiteSpace=wrap;strokeColor=none;fillColor=none;'
                     'align=left;verticalAlign=middle;rounded=0;" vertex="1" parent="1">'
                     f'<mxGeometry x="{x_label}" y="{ry}" width="{LABEL_W}" height="{BOX_H}" as="geometry"/></mxCell>')
        pks = [c for c in cols if c["pk"]]
        for c in cols:
            x, w, _ = pos[(k, c["name"])]
            name = c["name"]
            val = f"<u>{name}</u>" if (c["pk"] and len(pks) == 1) else name
            style = "whiteSpace=wrap;html=1;align=center;"
            if stub:
                style += "dashed=1;"
            i = f"{pid}-{k}-{name}"
            cid[(k, name)] = i
            cells.append(f'<mxCell id="{i}" value="{esc(val)}" style="{style}" vertex="1" parent="1">'
                         f'<mxGeometry x="{x}" y="{ry}" width="{w}" height="{BOX_H}" as="geometry"/></mxCell>')
        if len(pks) > 1:
            x0 = pos[(k, pks[0]["name"])][0] + 16
            xl, wl, _ = pos[(k, pks[-1]["name"])]
            x1 = xl + wl - 16
            uy = ry + 30
            cells.append(f'<mxCell id="{pid}-{k}-pkline" value="" style="endArrow=none;html=1;rounded=0;" edge="1" parent="1">'
                         f'<mxGeometry relative="1" as="geometry"><mxPoint x="{x0}" y="{uy}" as="sourcePoint"/>'
                         f'<mxPoint x="{x1}" y="{uy}" as="targetPoint"/></mxGeometry></mxCell>')
    for n, e in enumerate(edges):
        sx, sw, _ = pos[e["src"]]
        tx, tw, _ = pos[e["dst"]]
        x_out = sx + sw / 2
        x_in = tx + tw * e["entryX"]
        ys = row_y[e["sr"]] + BOX_H + GAP_PAD + SLOT * e["s_slot"]
        yt = row_y[e["tr"]] + BOX_H + GAP_PAD + SLOT * e["t_slot"]
        if e["sr"] == e["tr"]:
            pts = [(x_out, ys), (x_in, ys)]
        else:
            pts = [(x_out, ys), (e["lane"], ys), (e["lane"], yt), (x_in, yt)]
        style = ("edgeStyle=orthogonalEdgeStyle;rounded=0;orthogonalLoop=1;jettySize=auto;html=1;"
                 f"exitX=0.5;exitY=1;exitDx=0;exitDy=0;entryX={e['entryX']};entryY=1;entryDx=0;entryDy=0;")
        arr = "".join(f'<mxPoint x="{px:g}" y="{py:g}"/>' for px, py in pts)
        cells.append(f'<mxCell id="{pid}-e{n}" style="{style}" edge="1" parent="1" '
                     f'source="{cid[e["src"]]}" target="{cid[e["dst"]]}">'
                     f'<mxGeometry relative="1" as="geometry"><Array as="points">{arr}</Array>'
                     '</mxGeometry></mxCell>')
    model = ('<mxGraphModel grid="1" page="0" gridSize="10" guides="1" tooltips="1" connect="1" '
             'arrows="1" fold="1" pageScale="1" pageWidth="2400" pageHeight="1600" math="0" shadow="0">'
             '<root><mxCell id="0"/><mxCell id="1" parent="0"/>' + "".join(cells) +
             '</root></mxGraphModel>')
    return model, rows, edges


def main(out_dir):
    out = Path(out_dir)
    out.mkdir(parents=True, exist_ok=True)
    diagrams = []
    report = []
    for p in PAGES:
        model, rows, edges = build_page(p)
        name = "Mapping " + SHORT[p]
        d = f'<diagram id="mapping-{p}" name="{esc(name)}">{model}</diagram>'
        diagrams.append(d)
        # file XML từng trang chỉ để import qua MCP; ghi vào out/import/
        (out / "import").mkdir(exist_ok=True)
        (out / "import" / f"{PAGE_FILE[p]}.xml").write_text(
            f'<mxfile host="gen_mapping.py">{d}</mxfile>', encoding="utf-8")
        report.append((p, name, len(rows), len(edges)))
    (out / "dacn-mapping.drawio").write_text(
        '<mxfile host="gen_mapping.py">' + "".join(diagrams) + "</mxfile>", encoding="utf-8")
    for r in report:
        print(*r)


if __name__ == "__main__":
    main(sys.argv[1] if len(sys.argv) > 1 else "mapping")
