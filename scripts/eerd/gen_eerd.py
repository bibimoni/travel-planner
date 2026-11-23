"""Generate the HarmoTrek EERD (draw.io XML, one page per subject area).

Notation follows Elmasri & Navathe: rectangles are entities (double border =
weak entity), diamonds are relationships (double border = identifying),
ovals are attributes (underlined = key, dashed underline = partial key,
double oval = multivalued, dashed oval = derived), a double line is total
participation, a circle with d/o is a disjoint/overlapping specialization and
a circle with U is a category (union type). Grey rectangles repeat an entity
whose attributes are drawn on another page.

Usage: python scripts/eerd/gen_eerd.py   (writes docs/UML/diagrams/eerd-harmotrek.drawio)
"""
import math
import re
from pathlib import Path
from xml.sax.saxutils import escape, quoteattr

ROOT = Path(__file__).resolve().parents[2]
OUT = ROOT / "docs" / "UML" / "diagrams" / "eerd-harmotrek.drawio"

# --------------------------------------------------------------------------
# Model
# --------------------------------------------------------------------------
# Attribute marks: "x*" key, "x~" partial key, "{x}" multivalued, "/x" derived,
# ("x", [parts]) composite.
E = {
    "ND": ("NGƯỜI DÙNG", False, ["user_id*", "email", "username", "display_name", "phone",
                                  "password_hash", "avatar_url", "email_verified_at", "is_locked",
                                  "created_at",
                                  ("tracking_settings", ["gps_enabled", "show_hints",
                                                         "remind_before_min", "radius_m"])]),
    "GG": ("DANH TÍNH GOOGLE", False, ["google_sub*", "google_email", "linked_at"]),
    "HS": ("HỒ SƠ SỞ THÍCH", True, ["{place_types}", "{activities}", "{avoid_list}",
                                     "personal_limits", "updated_at"]),
    "TKN": ("TÀI KHOẢN NHẬN TIỀN", True, ["bank_bin", "account_number", "account_holder",
                                          "updated_at"]),
    "PH": ("PHIÊN ĐĂNG NHẬP", False, ["session_id*", "refresh_token_hash", "device_info",
                                      "created_at", "expires_at", "revoked_at"]),
    "QTV": ("QUẢN TRỊ VIÊN", False, ["granted_at"]),
    "QTHT": ("QUẢN TRỊ HỆ THỐNG", False, ["granted_at"]),
    "SQTV": ("SIÊU QUẢN TRỊ VIÊN", False, ["seeded_at"]),
    "NK": ("NHẬT KÝ QUẢN TRỊ", False, ["log_id*", "action", "role_before", "role_after",
                                       "reason", "performed_at"]),

    "NH": ("NHÓM", False, ["group_id*", "name", "description", "status", "created_at",
                           "archived_at"]),
    "HT": ("HỘI THOẠI", False, ["conversation_id*", "name", "description", "status",
                                "matrix_room_id", "created_at", "archived_at"]),
    "LM": ("LỜI MỜI", False, ["invite_id*", "status", "created_at", "expires_at"]),
    "LMC": ("LỜI MỜI CÁ NHÂN", False, ["channel", "responded_at"]),
    "LKM": ("LIÊN KẾT MỜI", False, ["token", "/qr_code"]),

    "TN": ("TIN NHẮN", False, ["message_id*", "matrix_event_id", "body", "sent_at",
                               "edited_at", "deleted_at"]),
    "TNTV": ("TIN NHẮN THÀNH VIÊN", False, []),
    "TNHT": ("TIN NHẮN HỆ THỐNG", False, ["event_type"]),
    "TEP": ("TỆP ĐÍNH KÈM", True, ["file_no~", "object_key", "file_name", "mime_type",
                                   "size_bytes"]),
    "DTTC": ("ĐỐI TƯỢNG THAM CHIẾU", False, ["ref_id*"]),
    "YCHT": ("YÊU CẦU HỆ THỐNG", False, ["request_id*", "kind", "body", "status", "stage",
                                         "job_id", "trace_id", "created_at", "finished_at"]),
    "YCCN": ("YÊU CẦU CÁ NHÂN", True, ["budget_max", "energy_limit", "constraints",
                                        "{shared_fields}", "status", "confirmed_at",
                                        ("date_range", ["start_date", "end_date"])]),
    "BC": ("BÌNH CHỌN", False, ["poll_id*", "question", "status", "close_at", "closed_at",
                                "created_at"]),
    "LC": ("LỰA CHỌN", True, ["option_no~", "label"]),
    "TB": ("THÔNG BÁO", False, ["notification_id*", "type", "title", "body", "channel",
                                "link", "read_at", "created_at"]),

    "DD": ("ĐỊA ĐIỂM", False, ["place_id*", "name", "category", "{opening_hours}", "cost",
                               "visit_duration_min", "osm_tags", "contact", "website",
                               "trust_level", "verification_status", "operating_status",
                               "updated_at", ("location", ["lat", "lon"])]),
    "NGUON": ("NGUỒN DỮ LIỆU", True, ["source_name~", "external_id", "rating", "rating_scale",
                                      "rating_count", "fetched_at"]),
    "LSDD": ("PHIÊN BẢN ĐỊA ĐIỂM", True, ["revision_no~", "changes", "source", "reason",
                                          "edited_at"]),
    "TTDG": ("TÓM TẮT ĐÁNH GIÁ", True, ["highlights", "pros_cons", "tips", "review_count",
                                         "period", "generated_at"]),
    "DXDD": ("ĐỀ XUẤT ĐỊA ĐIỂM", False, ["proposal_id*", "name", "location", "category",
                                         "opening_hours", "cost", "info_source", "status",
                                         "reject_reason", "created_at", "reviewed_at"]),
    "LT": ("LỊCH TRÌNH", False, ["itinerary_id*", "title", "start_date", "end_date",
                                 "/total_cost", "created_at"]),
    "PA": ("PHƯƠNG ÁN LỊCH TRÌNH", False, ["status", "feasibility", "input_snapshot"]),
    "CDTK": ("CHUYẾN ĐI THAM KHẢO", False, ["description", "status", "published_at",
                                            "unpublished_at"]),
    "MLT": ("MỤC LỊCH TRÌNH", True, ["day_no~", "seq_no~", "arrive_at", "depart_at",
                                     "travel_mode", "est_cost"]),
    "CD": ("CHUYẾN ĐI", False, ["trip_id*", "status", "created_at", "started_at", "ended_at"]),
    "DXDC": ("ĐỀ XUẤT ĐIỀU CHỈNH", False, ["adjustment_id*", "reason", "diff_summary",
                                           "status", "created_at"]),

    "SCT": ("SỔ CHI TIÊU", False, ["ledger_id*", "status", "settled_at"]),
    "QN": ("QUỸ NHÓM", False, ["fund_id*", "suggested_amount", "due_date", "/balance",
                               "created_at"]),
    "KC": ("KHOẢN CHI", False, ["expense_id*", "amount", "description", "category",
                                "spent_at", "split_method", "free_place_name", "created_at",
                                "deleted_at"]),
    "KCM": ("KHOẢN CHI THEO MÓN", False, ["tax", "service_fee", "discount"]),
    "MON": ("MÓN", True, ["item_no~", "name", "unit_price", "quantity"]),
    "AHD": ("ẢNH HÓA ĐƠN", True, ["photo_no~", "object_key", "ocr_suggestion", "uploaded_at"]),
    "LSKC": ("LỊCH SỬ KHOẢN CHI", True, ["version_no~", "action", "snapshot", "changed_at"]),
    "KN": ("KHOẢN NỢ", False, ["debt_id*", "amount", "/paid_amount", "status", "created_at"]),
    "KCH": ("KHOẢN CHUYỂN", False, ["transfer_id*", "amount", "received_amount",
                                    "reference_code", "method", "status", "marked_at",
                                    "confirmed_at"]),
    "GQ": ("GÓP QUỸ", False, []),
    "TRN": ("TRẢ NỢ", False, []),
    "BGQ": ("BÀN GIAO QUỸ", False, []),
}

# Relationship ends: (entity, cardinality, total participation, role label).
def end(ent, card, total=False, role=None):
    return (ent, card, total, role)

R = {
    "r_gg": ("liên kết", False, [end("ND", "1"), end("GG", "1", True)], []),
    "r_hs": ("có", True, [end("ND", "1"), end("HS", "1", True)], []),
    "r_tkn": ("khai", True, [end("ND", "1"), end("TKN", "1", True)], []),
    "r_ph": ("mở", False, [end("ND", "1"), end("PH", "N", True)], []),
    "r_nk_th": ("thực hiện", False, [end("SQTV", "1"), end("NK", "N", True)], []),
    "r_nk_dt": ("áp dụng cho", False, [end("ND", "1"), end("NK", "N", True)], []),

    "r_tv": ("là thành viên", False, [end("ND", "M"), end("NH", "N", True)],
             ["role", "joined_at"]),
    "r_htnh": ("có nhóm riêng", False, [end("HT", "1", True), end("NH", "1")], []),
    "r_tutu": ("tạo từ", False, [end("HT", "N"), end("NH", "1")], []),
    "r_httk": ("bắt đầu từ", False, [end("HT", "N"), end("CDTK", "1")], []),
    "r_lm_nh": ("mời vào", False, [end("LM", "N", True), end("NH", "1")], []),
    "r_lm_gui": ("gửi", False, [end("ND", "1"), end("LM", "N", True)], []),
    "r_lmc_nhan": ("được mời", False, [end("ND", "1"), end("LMC", "N", True)], []),
    "r_lkm_dung": ("tham gia qua", False, [end("ND", "M"), end("LKM", "N")], ["joined_at"]),

    "r_tn_ht": ("chứa", False, [end("HT", "1"), end("TN", "N", True)], []),
    "r_tntv_tg": ("viết", False, [end("ND", "1"), end("TNTV", "N", True)], []),
    "r_tn_tl": ("trả lời", False, [end("TNTV", "1", False, "gốc"),
                                    end("TNTV", "N", False, "trả lời")], []),
    "r_tep": ("đính kèm", True, [end("TNTV", "1"), end("TEP", "N", True)], []),
    "r_tc": ("tham chiếu", False, [end("TN", "M"), end("DTTC", "N")], ["kind (@ ! #)"]),

    "r_yc_gui": ("gửi", False, [end("ND", "1"), end("YCHT", "N", True)], []),
    "r_yc_ht": ("trong", False, [end("HT", "1"), end("YCHT", "N", True)], []),
    "r_yc_retry": ("thử lại", False, [end("YCHT", "1", False, "bản gốc"),
                                       end("YCHT", "N", False, "lần thử lại")], []),
    "r_yc_kq": ("đăng kết quả", False, [end("YCHT", "1"), end("TNHT", "1")], []),
    "r_yc_pa": ("tạo ra", False, [end("YCHT", "1"), end("PA", "N")], []),
    "r_yccn_nd": ("khai", True, [end("ND", "1"), end("YCCN", "N", True)], []),
    "r_yccn_ht": ("cho", True, [end("HT", "1"), end("YCCN", "N", True)], []),
    "r_yccn_dd": ("chọn", False, [end("YCCN", "M"), end("DD", "N")], ["level", "chosen_at"]),
    "r_bc_ht": ("có", False, [end("HT", "1"), end("BC", "N", True)], []),
    "r_bc_tao": ("tạo", False, [end("ND", "1"), end("BC", "N", True)], []),
    "r_bc_lc": ("gồm", True, [end("BC", "1", True), end("LC", "N", True)], []),
    "r_vote": ("bỏ phiếu", False, [end("ND", "M"), end("LC", "N")], ["voted_at"]),
    "r_bc_tc": ("gắn", False, [end("BC", "N"), end("DTTC", "1")], []),
    "r_tb": ("nhận", False, [end("ND", "1"), end("TB", "N", True)], []),

    "r_nguon": ("có nguồn", True, [end("DD", "1", True), end("NGUON", "N", True)], []),
    "r_lsdd": ("có phiên bản", True, [end("DD", "1"), end("LSDD", "N", True)], []),
    "r_lsdd_qtv": ("sửa", False, [end("QTV", "1"), end("LSDD", "N")], []),
    "r_ttdg": ("có", True, [end("DD", "1"), end("TTDG", "1", True)], []),
    "r_dx_nd": ("đề xuất", False, [end("ND", "1"), end("DXDD", "N", True)], []),
    "r_dx_qtv": ("duyệt", False, [end("QTV", "1"), end("DXDD", "N")], []),
    "r_dx_dd": ("tạo thành", False, [end("DXDD", "1"), end("DD", "1")], []),

    "r_mlt": ("gồm", True, [end("LT", "1", True), end("MLT", "N", True)], []),
    "r_mlt_dd": ("tại", False, [end("MLT", "N", True), end("DD", "1")], []),
    "r_pa_ht": ("thuộc", False, [end("HT", "1"), end("PA", "N", True)], []),
    "r_pa_giu": ("giữ", False, [end("ND", "1"), end("PA", "N")], ["kept_at"]),
    "r_cd_ht": ("có", False, [end("HT", "1"), end("CD", "N", True)], []),
    "r_cd_pa": ("theo lịch", False, [end("CD", "N", True), end("PA", "1")], []),
    "r_dc_cd": ("cho", False, [end("CD", "1"), end("DXDC", "N", True)], []),
    "r_dc_gui": ("gửi", False, [end("ND", "1"), end("DXDC", "N", True)], []),
    "r_dc_pa": ("đề xuất", False, [end("DXDC", "1", True), end("PA", "1")], []),
    "r_dc_ad": ("áp dụng", False, [end("ND", "1"), end("DXDC", "N")], ["applied_at"]),
    "r_tk_cd": ("đăng thành", False, [end("CD", "1"), end("CDTK", "N", True)], []),
    "r_tk_tg": ("là tác giả", False, [end("ND", "1"), end("CDTK", "N", True)], []),
    "r_tk_go": ("gỡ vi phạm", False, [end("QTV", "1"), end("CDTK", "N")],
                ["reason_code", "note", "removed_at"]),

    "r_sct": ("có", False, [end("HT", "1"), end("SCT", "1", True)], []),
    "r_qn": ("có", False, [end("SCT", "1"), end("QN", "1", True)], []),
    "r_qn_giu": ("giữ quỹ", False, [end("ND", "1"), end("QN", "N", True)], []),
    "r_qn_muc": ("mức góp riêng", False, [end("ND", "M"), end("QN", "N")], ["amount"]),
    "r_kc_sct": ("gồm", False, [end("SCT", "1"), end("KC", "N", True)], []),
    "r_kc_ghi": ("ghi", False, [end("ND", "1"), end("KC", "N", True)], []),
    "r_kc_tra": ("trả", False, [end("ND", "M"), end("KC", "N")], ["paid_amount"]),
    "r_kc_quy": ("chi từ quỹ", False, [end("QN", "1"), end("KC", "N")], ["fund_amount"]),
    "r_kc_chia": ("chịu phần", False, [end("ND", "M"), end("KC", "N", True)],
                  ["share_amount", "shares"]),
    "r_kc_dd": ("gắn", False, [end("KC", "N"), end("DD", "1")], []),
    "r_mon": ("gồm", True, [end("KCM", "1", True), end("MON", "N", True)], []),
    "r_mon_nd": ("gán cho", False, [end("MON", "M", True), end("ND", "N")], ["shares"]),
    "r_ahd": ("đính kèm", True, [end("KC", "1"), end("AHD", "N", True)], []),
    "r_lskc": ("có lịch sử", True, [end("KC", "1"), end("LSKC", "N", True)], []),
    "r_lskc_nd": ("thực hiện", False, [end("ND", "1"), end("LSKC", "N", True)], []),
    "r_kn_sct": ("sinh ra", False, [end("SCT", "1"), end("KN", "N", True)], []),
    "r_kn_no": ("nợ", False, [end("ND", "1"), end("KN", "N", True)], []),
    "r_kn_nhan": ("được nhận", False, [end("ND", "1"), end("KN", "N", True)], []),
    "r_kch_chuyen": ("chuyển", False, [end("ND", "1"), end("KCH", "N", True)], []),
    "r_kch_nhan": ("nhận", False, [end("ND", "1"), end("KCH", "N", True)], []),
    "r_gq_qn": ("góp vào", False, [end("GQ", "N", True), end("QN", "1")], []),
    "r_trn_kn": ("trả cho", False, [end("TRN", "N", True), end("KN", "1")], []),
    "r_bgq_qn": ("bàn giao", False, [end("BGQ", "N", True), end("QN", "1")], []),
}

# Specializations: (superclass, subclasses, "d"/"o"/None, total, defining attribute, values)
S = {
    "s_admin": ("ND", ["QTV", "QTHT"], "o", False, None, None),
    "s_sqtv": ("QTV", ["SQTV"], None, False, None, None),
    "s_lm": ("LM", ["LMC", "LKM"], "d", True, None, None),
    "s_tn": ("TN", ["TNTV", "TNHT"], "d", True, None, None),
    "s_lt": ("LT", ["PA", "CDTK"], "d", True, None, None),
    "s_kc": ("KC", ["KCM"], "d", False, "split_method", ["theo món"]),
    "s_kch": ("KCH", ["GQ", "TRN", "BGQ"], "d", True, None, None),
}
# Categories (union types): (superclasses, category, total)
C = {"c_tc": (["ND", "PA", "DD"], "DTTC", False)}

# --------------------------------------------------------------------------
# Styles
# --------------------------------------------------------------------------
FONT = "fontFamily=Arial;"
ENT = (FONT + "whiteSpace=wrap;html=1;fontSize=13;fontStyle=1;fillColor=#ffe6cc;"
       "strokeColor=#d79b00;")
WEAK = "shape=ext;margin=4;double=1;" + ENT
REF = (FONT + "whiteSpace=wrap;html=1;fontSize=13;fontStyle=1;fillColor=#f5f5f5;"
       "strokeColor=#999999;fontColor=#555555;dashed=1;")
REL = (FONT + "shape=rhombus;perimeter=rhombusPerimeter;whiteSpace=wrap;html=1;fontSize=12;"
       "fillColor=#d5e8d4;strokeColor=#82b366;")
IDREL = "double=1;" + REL
ATTR = (FONT + "ellipse;whiteSpace=wrap;html=1;fontSize=11;fillColor=#dae8fc;"
        "strokeColor=#6c8ebf;")
MULTI = ATTR + "shape=doubleEllipse;margin=3;"   # after ATTR so it overrides "ellipse"
DERIVED = "dashed=1;" + ATTR
CIRCLE = (FONT + "ellipse;whiteSpace=wrap;html=1;fontSize=14;fontStyle=1;fillColor=#ffffff;"
          "strokeColor=#000000;aspect=fixed;")
LINE = "endArrow=none;startArrow=none;html=1;rounded=0;strokeColor=#333333;" + FONT
DOUBLE = "shape=link;" + LINE
LABEL = ("edgeLabel;html=1;align=center;verticalAlign=middle;resizable=0;points=[];"
         "fontSize=13;fontStyle=1;labelBackgroundColor=#ffffff;" + FONT)
ROLE = ("edgeLabel;html=1;align=center;verticalAlign=middle;resizable=0;points=[];"
        "fontSize=11;fontStyle=2;labelBackgroundColor=#ffffff;" + FONT)
SUBSET = ("text;html=1;align=center;verticalAlign=middle;fontSize=18;fontStyle=0;"
          "strokeColor=none;fillColor=none;" + FONT)
NOTE = (FONT + "shape=note;size=14;whiteSpace=wrap;html=1;fontSize=12;align=left;"
        "verticalAlign=top;spacing=8;fillColor=#fff2cc;strokeColor=#d6b656;")
TITLE = (FONT + "text;html=1;align=left;verticalAlign=middle;fontSize=22;fontStyle=1;"
         "strokeColor=none;fillColor=none;")

EW, EH = 170, 56       # entity
RW, RH = 120, 64       # relationship
AH = 30                # attribute height
CR = 34                # specialization circle


def attr_w(name):
    return max(70, int(len(name) * 6.6) + 26)


def parse_attr(a):
    """Return (label html, style, plain name, children)."""
    if isinstance(a, tuple):
        return escape(a[0]), ATTR, a[0], a[1]
    if a.endswith("*"):
        return f"<u>{escape(a[:-1])}</u>", ATTR, a[:-1], []
    if a.endswith("~"):
        n = a[:-1]
        return (f'<span style="border-bottom:1px dashed #000">{escape(n)}</span>',
                ATTR, n, [])
    if a.startswith("{") and a.endswith("}"):
        return escape(a[1:-1]), MULTI, a[1:-1], []
    if a.startswith("/"):
        return escape(a[1:]), DERIVED, a[1:], []
    return escape(a), ATTR, a, []


class Page:
    def __init__(self, pid, name, title):
        self.pid, self.name, self.title = pid, name, title
        self.cells = []
        self.pos = {}        # entity key -> (cx, cy)
        self.cid = {}        # entity key -> cell id
        self.geo = {}        # cell id -> (cx, cy, w, h)
        self.bars = set()    # hub entities drawn as long bars
        self.n = 0

    # -- low level ---------------------------------------------------------
    def nid(self, p="c"):
        self.n += 1
        return f"{self.pid}-{p}{self.n}"

    def vertex(self, value, style, cx, cy, w, h, cid=None, rot=0):
        cid = cid or self.nid()
        self.geo[cid] = (cx, cy, w, h)
        st = style + (f"rotation={rot:.1f};" if rot else "")
        self.cells.append(
            f'<mxCell id="{cid}" value={quoteattr(value)} style="{st}" vertex="1" parent="1">'
            f'<mxGeometry x="{cx - w / 2:.1f}" y="{cy - h / 2:.1f}" width="{w}" height="{h}" '
            f'as="geometry"/></mxCell>')
        return cid

    def add_text(self, value, x, y, w, h, style):
        return self.vertex(value, style, x + w / 2, y + h / 2, w, h)

    def _bar_port(self, bar, ox, oy):
        """Point on a bar closest to (ox, oy), as relative coordinates, so the
        line meets the bar straight on instead of aiming at its centre."""
        bx, by, w, h = self.geo[bar]
        rx = min(max((ox - (bx - w / 2)) / w, 0), 1)
        ry = min(max((oy - (by - h / 2)) / h, 0), 1)
        if 0 < rx < 1:
            ry = 0 if oy < by else 1
        elif 0 < ry < 1:
            rx = 0 if ox < bx else 1
        return rx, ry

    def edge(self, src, dst, style, labels=(), points=(), extra=""):
        if not extra and (src in self.bars or dst in self.bars):
            if src in self.bars:
                ox, oy = points[0] if points else self.geo[dst][:2]
                rx, ry = self._bar_port(src, ox, oy)
                extra += f"exitX={rx:.4f};exitY={ry:.4f};exitPerimeter=0;"
            if dst in self.bars:
                ox, oy = points[-1] if points else self.geo[src][:2]
                rx, ry = self._bar_port(dst, ox, oy)
                extra += f"entryX={rx:.4f};entryY={ry:.4f};entryPerimeter=0;"
        eid = self.nid("e")
        pts = ""
        if points:
            pts = "<Array as=\"points\">" + "".join(
                f'<mxPoint x="{x}" y="{y}"/>' for x, y in points) + "</Array>"
        self.cells.append(
            f'<mxCell id="{eid}" style="{style}{extra}" edge="1" parent="1" source="{src}" '
            f'target="{dst}"><mxGeometry relative="1" as="geometry">{pts}</mxGeometry></mxCell>')
        for text, pos, st, off in labels:
            self.cells.append(
                f'<mxCell id="{self.nid("l")}" value={quoteattr(text)} style="{st}" vertex="1" '
                f'connectable="0" parent="{eid}"><mxGeometry x="{pos}" relative="1" '
                f'as="geometry"><mxPoint x="{off[0]}" y="{off[1]}" as="offset"/></mxGeometry>'
                f'</mxCell>')
        return eid

    # -- attributes --------------------------------------------------------
    def place_attrs(self, owner_id, cx, cy, ow, oh, attrs, spec):
        """spec like 'top:6,right:5' assigns attributes in order to sides.
        A side may carry a row/column width: 'top:8/4' = 8 attrs, 4 per row,
        and a shift along the side: 'top:3^-120' moves the row 120 px left."""
        i = 0
        for part in spec.split(","):
            if not part:
                continue
            side, cnt = part.split(":")
            shift = 0
            if "^" in cnt:
                cnt, shift = cnt.split("^")
                shift = int(shift)
            if side in ("top", "bottom"):
                sx, sy = cx + shift, cy
            else:
                sx, sy = cx, cy + shift
            per = None
            if "/" in cnt:
                cnt, per = cnt.split("/")
                per = int(per)
            cnt = int(cnt)
            chunk = attrs[i:i + cnt]
            i += cnt
            self._side(owner_id, sx, sy, ow, oh, chunk, side, per)
        assert i == len(attrs), f"{owner_id}: {i} of {len(attrs)} attributes placed"

    def _side(self, owner_id, cx, cy, ow, oh, chunk, side, per):
        if side in ("top", "bottom"):
            per = per or 6
            rows = [chunk[k:k + per] for k in range(0, len(chunk), per)]
            sgn = -1 if side == "top" else 1
            for r, row in enumerate(rows):
                ws = [attr_w(parse_attr(a)[2]) for a in row]
                # Rows further out are shifted half a slot so their lines pass
                # between the ovals of the nearer row.
                gap = 14 if len(rows) == 1 else 34
                total = sum(ws) + gap * (len(row) - 1)
                x = cx - total / 2 + (r % 2) * 45
                y = cy + sgn * (oh / 2 + 62 + r * 48)
                for a, w in zip(row, ws):
                    self._attr(owner_id, a, x + w / 2, y, w, side)
                    x += w + gap
        else:
            per = per or 9
            cols = [chunk[k:k + per] for k in range(0, len(chunk), per)]
            sgn = -1 if side == "left" else 1
            for c, col in enumerate(cols):
                h = len(col) * 40
                y = cy - h / 2 + 20
                ws = [attr_w(parse_attr(a)[2]) for a in col]
                wmax = max(ws)
                xc = cx + sgn * (ow / 2 + 45 + wmax / 2 + c * (wmax + 30))
                for a, w in zip(col, ws):
                    self._attr(owner_id, a, xc, y, w, side)
                    y += 40

    def _attr(self, owner_id, a, x, y, w, side):
        label, style, name, kids = parse_attr(a)
        aid = self.vertex(label, style, x, y, w, AH)
        self.edge(aid, owner_id, LINE)
        if kids:
            ws = [attr_w(k) for k in kids]
            if side in ("top", "bottom"):
                sgn = -1 if side == "top" else 1
                total = sum(ws) + 10 * (len(kids) - 1)
                kx = x - total / 2
                for k, kw in zip(kids, ws):
                    kid = self.vertex(escape(k), ATTR, kx + kw / 2, y + sgn * 46, kw, AH)
                    self.edge(kid, aid, LINE)
                    kx += kw + 10
            else:
                sgn = -1 if side == "left" else 1
                ky = y - (len(kids) - 1) * 18
                for k, kw in zip(kids, ws):
                    kid = self.vertex(escape(k), ATTR, x + sgn * (w / 2 + 30 + kw / 2), ky,
                                      kw, AH)
                    self.edge(kid, aid, LINE)
                    ky += 36

    # -- model elements ----------------------------------------------------
    def ent(self, key, cx, cy, attrs="", ref=False, w=EW, alias=None, bare=False, h=EH):
        """alias names a second grey copy of an entity already on the page;
        bare draws the entity without its attributes; a w or h far above the
        default makes the entity a hub bar."""
        label, weak, alist = E[key]
        style = REF if ref else (WEAK if weak else ENT)
        name = alias or key
        cid = self.vertex(escape(label), style, cx, cy, w, h, cid=f"{self.pid}-{name}")
        self.pos[name], self.cid[name] = (cx, cy), cid
        if w > 3 * EW or h > 3 * EH:
            self.bars.add(cid)
        if not ref and not bare and alist:
            self.place_attrs(cid, cx, cy, w, EH, alist, attrs or f"top:{len(alist)}")

    def rel(self, key, cx=None, cy=None, attrs="", ports=None, card_pos=0.72, pts=None,
            use=None, rec=None, bare=False):
        """use maps an entity key to an alias; rec draws a recursive relationship
        as two parallel lines with the diamond 'left', 'right', 'below' or 'above'."""
        label, ident, ends, ralist = R[key]
        use = use or {}
        names = [use.get(e[0], e[0]) for e in ends]
        if cx is None:
            a, b = self.pos[names[0]], self.pos[names[1]]
            cx, cy = (a[0] + b[0]) / 2, (a[1] + b[1]) / 2
        if rec:
            ports = self._rec_ports(names[0], cx, cy, rec)
        rid = self.vertex(escape(label), IDREL if ident else REL, cx, cy, RW, RH)
        for k, (ent, card, total, role) in enumerate(ends):
            extra = ""
            if ports:
                (ex, ey), (nx, ny) = ports[k]
                extra = (f"exitX={ex};exitY={ey};exitPerimeter=0;"
                         f"entryX={nx:.3f};entryY={ny:.3f};entryPerimeter=0;")
            off = (0, -12) if not rec or rec in ("left", "right") else (12, 0)
            labels = [(card, card_pos, LABEL, off)]
            if role:
                roff = (0, -12 if k == 0 else 12) if rec in ("left", "right") else \
                       (-28 if k == 0 else 28, 0)
                labels = [(f"{role} ({card})", 0.45, ROLE, roff)]
            p = pts[k] if pts else ()
            self.edge(rid, self.cid[names[k]], DOUBLE if total else LINE, labels, p, extra)
        if ralist and not bare:
            self.place_attrs(rid, cx, cy, RW, RH, ralist, attrs or f"top:{len(ralist)}")
        return rid

    def _rec_ports(self, name, dx, dy, side):
        ex, ey = self.pos[name]
        x0, y0 = ex - EW / 2, ey - EH / 2
        if side in ("left", "right"):
            px = 0.75 if side == "left" else 0.25
            nx = 0 if side == "left" else 1
            return [((px, 0.25), (nx, (dy - 16 - y0) / EH)),
                    ((px, 0.75), (nx, (dy + 16 - y0) / EH))]
        py = 0.25 if side == "below" else 0.75
        ny = 1 if side == "below" else 0
        return [((0.25, py), ((dx - 30 - x0) / EW, ny)),
                ((0.75, py), ((dx + 30 - x0) / EW, ny))]

    def spec(self, key, cx, cy):
        sup, subs, kind, total, dattr, values = S[key]
        if kind is None:   # single subclass drawn without a circle
            self._subset_line(self.cid[sup], self.pos[sup], self.cid[subs[0]], self.pos[subs[0]],
                              total)
            return
        circ = self.vertex(kind, CIRCLE, cx, cy, CR, CR)
        labels = [(dattr, 0.5, ROLE, (0, 0))] if dattr else []
        self.edge(self.cid[sup], circ, DOUBLE if total else LINE, labels)
        for k, sub in enumerate(subs):
            vlab = [(values[k], -0.45, ROLE, (0, -14))] if values else []
            self._subset_line(circ, (cx, cy), self.cid[sub], self.pos[sub], False, vlab)

    def category(self, key, cx, cy):
        sups, cat, total = C[key]
        circ = self.vertex("U", CIRCLE, cx, cy, CR, CR)
        for s in sups:
            self.edge(self.cid[s], circ, LINE)
        self._subset_line(circ, (cx, cy), self.cid[cat], self.pos[cat], total)

    def _subset_line(self, top_id, top_pos, sub_id, sub_pos, total, labels=()):
        self.edge(top_id, sub_id, DOUBLE if total else LINE, list(labels))
        dx, dy = top_pos[0] - sub_pos[0], top_pos[1] - sub_pos[1]
        rot = math.degrees(math.atan2(dx, -dy))
        mx, my = (top_pos[0] + sub_pos[0]) / 2, (top_pos[1] + sub_pos[1]) / 2
        self.vertex("∪", SUBSET, mx, my, 22, 22, rot=rot)

    def note(self, html, x, y, w=430, h=None):
        if h is None:   # rough wrap estimate: ~6.3 px per character at 12 px Arial
            per = (w - 16) / 6.3
            plain = [re.sub(r"<[^>]+>", "", s) for s in html.split("<br>")]
            h = 26 + 16 * sum(max(1, math.ceil(len(s) / per)) for s in plain)
        self.add_text(html, x, y, w, h, NOTE)

    def xml(self):
        geo = [tuple(map(float, m.groups())) for m in re.finditer(
            r'<mxGeometry x="([-\d.]+)" y="([-\d.]+)"', "".join(self.cells))]
        self.add_text(self.title, min(g[0] for g in geo), min(g[1] for g in geo) - 70,
                      1400, 40, TITLE)
        body = "".join(self.cells)
        return (f'<diagram id="{self.pid}" name={quoteattr(self.name)}>'
                f'<mxGraphModel dx="1600" dy="1000" grid="0" gridSize="10" guides="1" '
                f'tooltips="1" connect="1" arrows="1" fold="1" page="0" pageScale="1" '
                f'background="#ffffff" math="0" shadow="0"><root><mxCell id="0"/>'
                f'<mxCell id="1" parent="0"/>{body}</root></mxGraphModel></diagram>')


def legend(p, x, y):
    """Notation key drawn on the first page."""
    p.add_text("<b>Ký hiệu</b>", x, y, 200, 24, TITLE.replace("fontSize=22", "fontSize=15"))
    y += 34
    rows = [
        (ENT, "THỰC THỂ", EW, 40, "Thực thể mạnh"),
        (WEAK, "THỰC THỂ YẾU", EW, 40, "Thực thể yếu"),
        (REF, "THỰC THỂ", EW, 40, "Thực thể có thuộc tính vẽ ở trang khác (bản sao)"),
        (REL, "quan hệ", RW, 50, "Mối quan hệ"),
        (IDREL, "quan hệ", RW, 50, "Mối quan hệ xác định (của thực thể yếu)"),
        (ATTR, "<u>khóa</u>", 110, AH, "Thuộc tính khóa"),
        (ATTR, '<span style="border-bottom:1px dashed #000">khóa_riêng</span>', 110, AH,
         "Khóa riêng phần của thực thể yếu"),
        (MULTI, "đa trị", 110, AH, "Thuộc tính đa trị"),
        (DERIVED, "dẫn xuất", 110, AH, "Thuộc tính dẫn xuất"),
        (CIRCLE, "d", CR, CR, "Chuyên biệt hóa rời nhau (disjoint)"),
        (CIRCLE, "o", CR, CR, "Chuyên biệt hóa chồng lấp (overlapping)"),
        (CIRCLE, "U", CR, CR, "Kiểu hợp (category)"),
    ]
    txt = FONT + "text;html=1;align=left;verticalAlign=middle;fontSize=12;"
    for st, val, w, h, desc in rows:
        p.vertex(val, st, x + 95, y + 25, w, h)
        p.add_text(desc, x + 200, y + 10, 320, 30, txt)
        y += 60
    # line samples
    a = p.vertex("", "text;strokeColor=none;fillColor=none;", x + 20, y + 20, 2, 2)
    b = p.vertex("", "text;strokeColor=none;fillColor=none;", x + 170, y + 20, 2, 2)
    p.edge(a, b, LINE)
    p.add_text("Tham gia một phần (partial)", x + 200, y + 5, 320, 30, txt)
    y += 45
    a = p.vertex("", "text;strokeColor=none;fillColor=none;", x + 20, y + 20, 2, 2)
    b = p.vertex("", "text;strokeColor=none;fillColor=none;", x + 170, y + 20, 2, 2)
    p.edge(a, b, DOUBLE)
    p.add_text("Tham gia toàn phần (total)", x + 200, y + 5, 320, 30, txt)
    y += 45
    p.vertex("∪", SUBSET, x + 95, y + 20, 22, 22)
    p.add_text("Hướng lớp con ⊂ lớp cha (miệng mở về lớp cha)", x + 200, y + 5, 330, 30, txt)
    y += 45
    p.add_text("1, N, M: lượng số (cardinality) ghi sát thực thể tương ứng", x, y + 5, 520, 30,
               txt)


# --------------------------------------------------------------------------
# Pages
# --------------------------------------------------------------------------
def page_tai_khoan():
    p = Page("p1", "1. Tài khoản & quản trị", "1. Tài khoản, xác thực và quản trị nền tảng")
    p.ent("ND", 1000, 600, "top:11/6")
    p.ent("HS", 440, 600, "left:5")
    p.rel("r_hs", 720, 600)
    p.ent("TKN", 440, 860, "left:4")
    p.rel("r_tkn", 720, 780)
    p.ent("GG", 1560, 600, "right:3")
    p.rel("r_gg", 1280, 600)
    p.ent("PH", 1560, 860, "right:6")
    p.rel("r_ph", 1280, 780)
    p.ent("QTV", 760, 1060, "left:1")
    p.ent("QTHT", 1240, 1060, "right:1")
    p.spec("s_admin", 1000, 900)
    p.ent("SQTV", 760, 1300, "left:1")
    p.spec("s_sqtv", 0, 0)
    p.ent("NK", 1240, 1500, "right:6")
    p.rel("r_nk_th", 1000, 1400)
    p.rel("r_nk_dt", 1560, 1200)
    p.note("<b>Ràng buộc</b><br>• email và username là duy nhất; password_hash có thể rỗng "
           "khi tài khoản chỉ đăng nhập bằng Google.<br>• Vai trò quản trị gắn với tài khoản "
           "(chồng lấp: một tài khoản có thể vừa là Quản trị viên vừa là Quản trị hệ thống).<br>"
           "• Siêu quản trị viên là lớp con của Quản trị viên, được seed khi khởi tạo, không cấp/"
           "thu hồi/khóa qua giao diện.<br>• NK.action ∈ {cấp vai trò, thu hồi vai trò, khóa, "
           "mở khóa}.<br>• phone và account_number được mã hóa khi lưu (NFR-02).",
           120, 1440, 440)
    legend(p, 1900, 100)
    return p


def page_nhom():
    p = Page("p2", "2. Nhóm, hội thoại & lời mời", "2. Nhóm, hội thoại và lời mời")
    p.ent("ND", 260, 820, ref=True)
    p.ent("NH", 760, 440, "top:6")
    p.ent("HT", 1460, 440, "top:7/4")
    p.rel("r_htnh", 1110, 440)
    p.rel("r_tutu", 1110, 600)
    p.rel("r_tv", 470, 600, "left:2")
    p.ent("CDTK", 1460, 800, ref=True)
    p.rel("r_httk", 1460, 620)
    p.ent("LM", 960, 820, "right:4")
    p.rel("r_lm_nh", 860, 630)
    p.rel("r_lm_gui", 610, 820)
    p.ent("LMC", 760, 1160, "bottom:2")
    p.ent("LKM", 1160, 1160, "bottom:2")
    p.spec("s_lm", 960, 990)
    p.rel("r_lmc_nhan", 520, 990)
    p.rel("r_lkm_dung", 700, 1360, "bottom:1")
    p.note("<b>Ràng buộc</b><br>• Mỗi hội thoại có đúng một nhóm riêng; rời hội thoại không "
           "làm rời nhóm nguồn (tạo từ).<br>• role ∈ {Trưởng nhóm, Phó nhóm, Khách du lịch}; "
           "mỗi nhóm có đúng một Trưởng nhóm.<br>• NH.status, HT.status ∈ {hoạt động, lưu trữ}.<br>"
           "• LM.status ∈ {đang chờ, đã chấp nhận, đã từ chối, đã thu hồi, hết hạn}; không có "
           "hai lời mời đang chờ cho cùng người, cùng nhóm.<br>• Lời mời vào hội thoại là lời "
           "mời vào nhóm riêng của hội thoại đó.",
           1260, 1100)
    return p


def page_tin_nhan():
    p = Page("p3", "3. Tin nhắn & tham chiếu", "3. Tin nhắn, tệp đính kèm và tham chiếu")
    p.ent("HT", 260, 360, ref=True)
    p.ent("TN", 820, 360, "top:6")
    p.rel("r_tn_ht", 540, 360)
    p.ent("TNHT", 600, 680, "left:1")
    p.ent("TNTV", 1040, 680)
    p.spec("s_tn", 820, 530)
    p.rel("r_tn_tl", 990, 900, rec="below")
    p.ent("TEP", 1300, 1120, "bottom:5")
    p.rel("r_tep", 1230, 920)
    p.ent("DTTC", 1700, 360, "top:1")
    p.rel("r_tc", 1260, 360, "top:1")
    p.ent("ND", 1460, 860, ref=True)
    p.ent("PA", 1720, 860, ref=True)
    p.ent("DD", 1980, 860, ref=True)
    p.category("c_tc", 1700, 600)
    p.rel("r_tntv_tg")
    p.note("<b>Ràng buộc</b><br>• Nội dung tin nhắn nằm trong phòng Matrix (Synapse); "
           "HarmoTrek giữ matrix_event_id để liên kết.<br>• Chỉ tác giả sửa/xóa tin nhắn thành "
           "viên; xóa giữ dòng thay thế (deleted_at).<br>• Không trả lời tin nhắn đã xóa.<br>"
           "• Tham chiếu: @ người dùng, ! phương án, # địa điểm; người được tham chiếu chỉ "
           "nhận thông báo, không thêm quyền.",
           100, 900)
    return p


def page_yeu_cau():
    p = Page("p4", "4. Yêu cầu, bình chọn & thông báo",
             "4. Yêu cầu hệ thống, yêu cầu cá nhân, bình chọn và thông báo")
    p.ent("ND", 360, 760, ref=True)
    p.ent("HT", 1640, 760, ref=True)
    p.ent("TB", 330, 330, "left:8")
    p.rel("r_tb", 345, 545)
    p.ent("YCHT", 1000, 380, "top:9/5")
    p.rel("r_yc_retry", 720, 380, rec="left")
    p.rel("r_yc_gui", 660, 600)
    p.rel("r_yc_ht", 1320, 600)
    p.ent("PA", 1720, 300, ref=True)
    p.rel("r_yc_pa", 1420, 300)
    p.ent("TNHT", 1720, 450, ref=True)
    p.rel("r_yc_kq", 1420, 450)
    p.ent("YCCN", 1000, 760, "top:7/4")
    p.rel("r_yccn_nd", 680, 760)
    p.rel("r_yccn_ht", 1320, 760)
    p.ent("DD", 1000, 1120, ref=True)
    p.rel("r_yccn_dd", 1000, 950, "right:2")
    p.ent("BC", 1000, 1400, "top:6/3")
    p.rel("r_bc_tao", 700, 1400)
    p.rel("r_bc_ht", 1320, 1400)
    p.ent("LC", 680, 1700, "bottom:2")
    p.rel("r_bc_lc", 840, 1550)
    p.rel("r_vote", 360, 1400, "left:1")
    p.ent("DTTC", 1640, 1700, ref=True)
    p.rel("r_bc_tc", 1320, 1550)
    p.note("<b>Ràng buộc</b><br>• YCHT chỉ người gửi thấy; kind ∈ {khai báo yêu cầu, "
           "tạo bình chọn, gợi ý phương án, đề xuất điều chỉnh, …}; status ∈ {đang xử lý, "
           "chờ làm rõ, hoàn tất, đã hủy, lỗi}.<br>• YCCN định danh bởi (người dùng, hội thoại); "
           "shared_fields mặc định rỗng (riêng tư).<br>• level ∈ {ưu tiên, bắt buộc}.<br>"
           "• BC.status ∈ {nháp, đang mở, đã đóng}; mỗi người tối đa một phiếu trong một "
           "bình chọn.<br>• Kết quả đóng bình chọn, giữ phương án, bắt đầu chuyến đi… là "
           "TIN NHẮN HỆ THỐNG với event_type tương ứng.",
           1400, 1820, 460)
    return p


def page_dia_diem():
    p = Page("p5", "5. Địa điểm", "5. Địa điểm, nguồn dữ liệu và đề xuất địa điểm")
    p.ent("DD", 1000, 620, "top:14/5")
    p.ent("NGUON", 440, 620, "left:6")
    p.rel("r_nguon", 720, 620)
    p.ent("TTDG", 1560, 620, "right:6")
    p.rel("r_ttdg", 1280, 620)
    p.ent("LSDD", 760, 1000, "left:5")
    p.rel("r_lsdd", 860, 820)
    p.ent("QTV", 1000, 1300, ref=True)
    p.rel("r_lsdd_qtv", 860, 1160)
    p.ent("DXDD", 1400, 1000, "right:11/11")
    p.rel("r_dx_dd", 1240, 820)
    p.rel("r_dx_qtv", 1200, 1160)
    p.ent("ND", 1400, 1400, ref=True)
    p.rel("r_dx_nd", 1400, 1220)
    p.note("<b>Ràng buộc</b><br>• location là tọa độ (PostGIS); osm_tags và opening_hours "
           "lưu JSONB.<br>• verification_status ∈ {đã xác minh, chưa xác minh}; "
           "operating_status ∈ {hoạt động, ngừng hoạt động}.<br>• NGUỒN: source_name ∈ "
           "{OpenStreetMap, Google Places, Tripadvisor, người đề xuất}; điểm đánh giá luôn đi "
           "kèm thang điểm và số lượt.<br>• DXDD.status ∈ {chờ duyệt, đã chấp nhận, đã từ chối}.",
           100, 160)
    return p


def page_lich_trinh():
    p = Page("p6", "6. Lịch trình & chuyến đi", "6. Phương án lịch trình, chuyến đi và cộng đồng")
    p.ent("DD", 140, 380, ref=True)
    p.ent("MLT", 560, 380, "top:6/3")
    p.rel("r_mlt_dd", 335, 380)
    p.ent("LT", 1000, 380, "top:6")
    p.rel("r_mlt", 780, 380)
    p.ent("PA", 700, 720, "top:3^-130")
    p.ent("CDTK", 1300, 720, "top:4^150")
    p.spec("s_lt", 1000, 540)
    p.ent("ND", 250, 720, ref=True, alias="ND2")
    p.rel("r_pa_giu", 470, 720, "bottom:1", use={"ND": "ND2"})
    p.ent("QTV", 1820, 720, ref=True)
    p.rel("r_tk_go", 1600, 720, "bottom:3")
    p.ent("HT", 250, 1000, ref=True)
    p.rel("r_pa_ht", 500, 900)
    p.ent("CD", 1000, 1060, "right:5")
    p.rel("r_cd_ht", 620, 1030)
    p.rel("r_cd_pa", 860, 880)
    p.rel("r_tk_cd", 1150, 880)
    p.ent("DXDC", 700, 1380, "bottom:5")
    p.rel("r_dc_cd", 860, 1230)
    p.rel("r_dc_pa", 700, 1200)
    p.ent("ND", 1380, 1380, ref=True)
    p.rel("r_dc_gui", 1040, 1380)
    p.rel("r_dc_ad", 1040, 1520, "right:1")
    p.rel("r_tk_tg", 1380, 1060)
    p.note("<b>Ràng buộc</b><br>• PA.status ∈ {gợi ý, đã giữ}; feasibility ∈ {đạt, mất "
           "hiệu lực} theo lần kiểm tra độc lập gần nhất.<br>• CD.status ∈ {chưa bắt đầu, đang "
           "diễn ra, đã kết thúc}; mỗi hội thoại có tối đa một chuyến đi chưa kết thúc.<br>"
           "• Phương án đang là lịch của một chuyến đi không xóa được.<br>• CDTK là ảnh chụp "
           "lịch trình lúc đăng; status ∈ {công khai, tác giả gỡ, bị gỡ do vi phạm}; "
           "reason_code theo FR-99.<br>• DXDC.status ∈ {chờ áp dụng, đã áp dụng}.<br>"
           "• NGƯỜI DÙNG được vẽ hai lần trên trang này để tránh đường nối cắt chéo.",
           40, 1200, 400)
    return p


def page_khoan_chi():
    p = Page("p7", "7. Khoản chi", "7. Sổ chi tiêu và khoản chi")
    p.ent("KC", 1100, 700, "top:9/5")
    p.ent("KCM", 620, 700, "top:3")
    p.spec("s_kc", 850, 700)
    p.ent("MON", 260, 700, attrs="top:4/2")
    p.rel("r_mon", 440, 700)
    p.ent("SCT", 1700, 700, "right:3")
    p.rel("r_kc_sct", 1400, 700)
    p.ent("HT", 1700, 420, ref=True)
    p.rel("r_sct", 1700, 560)
    p.ent("QN", 1700, 1000, ref=True)
    p.rel("r_kc_quy", 1400, 850, "right:1")
    p.ent("DD", 1700, 1300, ref=True)
    p.rel("r_kc_dd", 1390, 1010)
    p.ent("AHD", 1350, 1300, "bottom:4")
    p.rel("r_ahd", 1225, 1000)
    p.ent("LSKC", 1000, 1350, "bottom:4")
    p.rel("r_lskc", 1050, 1050)
    p.ent("ND", 500, 1250, ref=True)
    p.rel("r_kc_tra", 691, 857, "left:1")
    p.rel("r_kc_ghi", 800, 975)
    p.rel("r_kc_chia", 909, 1093, "bottom:2")
    p.rel("r_lskc_nd", 750, 1300)
    p.rel("r_mon_nd", 380, 975, "left:1")
    p.note("<b>Ràng buộc</b><br>• Mọi số tiền là số nguyên VND.<br>• Tổng paid_amount "
           "và fund_amount bằng amount; tổng share_amount bằng amount (FR-75).<br>"
           "• split_method ∈ {đều, theo số tiền, theo số phần, theo món}.<br>• Chỉ người ghi và "
           "Trưởng nhóm sửa/xóa khi sổ chưa quyết toán; mỗi lần sửa, xóa, khôi phục tạo một "
           "LỊCH SỬ KHOẢN CHI.<br>• SCT.status ∈ {đang mở, đã quyết toán}.",
           60, 240)
    return p


def page_quy():
    p = Page("p8", "8. Quỹ, quyết toán & chuyển tiền",
             "8. Quỹ nhóm, quyết toán và xác nhận chuyển tiền")
    p.ent("SCT", 900, 200, ref=True)
    p.ent("QN", 300, 650, "left:5")
    p.ent("KN", 1500, 650, "right:5")
    p.rel("r_qn", 600, 425)
    p.rel("r_kn_sct", 1200, 425)
    p.ent("ND", 900, 650, ref=True)
    p.rel("r_qn_giu", 600, 570)
    p.rel("r_qn_muc", 600, 740, "bottom:1")
    p.rel("r_kn_no", 1200, 570)
    p.rel("r_kn_nhan", 1200, 740)
    p.ent("KCH", 900, 1050, "right:8")
    p.rel("r_kch_chuyen", 800, 840)
    p.rel("r_kch_nhan", 1000, 840)
    p.ent("GQ", 560, 1280)
    p.ent("BGQ", 500, 1520)
    p.ent("TRN", 1250, 1450)
    p.spec("s_kch", 900, 1280)
    p.rel("r_gq_qn", 330, 1020)
    p.rel("r_bgq_qn", 170, 1250)
    p.rel("r_trn_kn", 1500, 1100)
    p.note("<b>Ràng buộc</b><br>• HarmoTrek chỉ ghi sổ, không giữ hay chuyển tiền.<br>"
           "• balance = tổng GÓP QUỸ đã nhận − tổng chi từ quỹ ± BÀN GIAO QUỸ.<br>"
           "• KN sinh ra khi Trưởng nhóm quyết toán (tối đa n−1 khoản); paid_amount = tổng "
           "TRẢ NỢ đã nhận.<br>• KCH.status ∈ {chưa thanh toán, chờ xác nhận, đã nhận}; "
           "method ∈ {chuyển khoản, tiền mặt}; chỉ người nhận xác nhận.",
           1400, 1300)
    return p


# --------------------------------------------------------------------------
# Overview: every entity, relationship and specialization on one page, without
# attributes. HỘI THOẠI and NGƯỜI DÙNG take part in most relationships, so they
# are drawn as long bars (top and middle) and their relationships meet them
# with short vertical lines; the subject areas sit in columns between the bars,
# and the account and money areas sit below the NGƯỜI DÙNG bar.
# --------------------------------------------------------------------------
BAR_L, BAR_R = 200, 5880               # x extent of both hub bars
HT_Y, ND_Y = 200, 1720                 # bar centres
UP, DOWN, BELOW = 340, 1590, 1850      # rows of hub relationship diamonds

OV_ENT = {
    # groups and invitations
    "NH": (280, 760), "LM": (640, 760), "LMC": (800, 1180), "LKM": (1040, 1180),
    # messages
    "TN": (1280, 560), "TNTV": (1280, 820), "TNHT": (1530, 820), "TEP": (1530, 1100),
    "DTTC": (1780, 560),
    # requests, personal requirements, polls
    "YCHT": (2080, 560), "YCCN": (2380, 980), "BC": (2680, 760), "LC": (3010, 760),
    # itineraries and trips
    "LT": (3630, 520), "MLT": (3630, 380), "PA": (3330, 760), "CDTK": (3930, 760),
    "CD": (4180, 1200), "DXDC": (4180, 1420),
    # places
    "DD": (4430, 980), "DXDD": (4430, 1420), "TTDG": (4780, 820), "NGUON": (4780, 980),
    "LSDD": (4780, 1140),
    # platform administration
    "QTV": (5130, 1160), "QTHT": (5430, 1160), "SQTV": (5430, 900), "NK": (5780, 900),
    # account (below the NGƯỜI DÙNG bar)
    "HS": (330, 2030), "TKN": (580, 2030), "GG": (830, 2030), "PH": (1080, 2030),
    "TB": (1330, 2030),
    # group expenses (below the NGƯỜI DÙNG bar)
    "MON": (1650, 2050), "KC": (2150, 2050), "LSKC": (2600, 2050), "QN": (3050, 2050),
    "KCH": (3550, 2050), "KN": (4100, 2050), "KCM": (1900, 2400), "AHD": (2350, 2450),
    "SCT": (2600, 2550), "GQ": (3300, 2400), "BGQ": (3550, 2420), "TRN": (3850, 2400),
}

# Relationship diamond positions; None = midpoint of the two entities.
# A third item gives waypoints for each end (source = diamond).
OV_REL = {
    "r_htnh": (220, UP), "r_tutu": (350, UP), "r_tv": (280, DOWN), "r_lm_nh": None,
    "r_lm_gui": (640, DOWN), "r_lmc_nhan": (800, DOWN), "r_lkm_dung": (1040, DOWN),
    "r_tn_ht": (1280, UP), "r_tntv_tg": (1280, DOWN), "r_tep": (1405, 960), "r_tc": None,
    "r_yc_ht": (2080, UP), "r_yc_gui": (2080, DOWN), "r_yc_kq": (1910, 720),
    "r_yc_pa": (2500, 627),
    "r_yccn_ht": (2380, UP), "r_yccn_nd": (2380, DOWN), "r_yccn_dd": (3170, 980),
    "r_bc_ht": (2680, UP), "r_bc_tao": (2680, DOWN), "r_bc_lc": None,
    "r_vote": (3010, DOWN), "r_bc_tc": (2230, 660),
    "r_pa_ht": (3330, UP), "r_pa_giu": (3330, DOWN), "r_mlt": (3630, 450),
    "r_mlt_dd": (3830, 530), "r_httk": (3930, UP), "r_tk_tg": (3930, DOWN),
    "r_cd_ht": (4180, UP), "r_cd_pa": (3780, 1200), "r_tk_cd": (4090, 900),
    "r_dc_cd": (4180, 1310), "r_dc_pa": None, "r_dc_gui": (4080, DOWN),
    "r_dc_ad": (4280, DOWN),
    "r_dx_dd": (4430, 1200), "r_dx_nd": (4430, DOWN), "r_ttdg": (4620, 880),
    "r_nguon": (4620, 980), "r_lsdd": (4620, 1080), "r_lsdd_qtv": (4955, 1160),
    "r_dx_qtv": (4780, 1420),
    "r_tk_go": (4780, 600, [[(5130, 600)], [(4060, 600), (4060, 760)]]),
    "r_nk_th": (5605, 900), "r_nk_dt": (5780, DOWN),
    "r_hs": (330, BELOW), "r_tkn": (580, BELOW), "r_gg": (830, BELOW),
    "r_ph": (1080, BELOW), "r_tb": (1330, BELOW),
    "r_mon_nd": (1650, BELOW), "r_kc_ghi": (2010, BELOW), "r_kc_tra": (2150, BELOW),
    "r_kc_chia": (2290, BELOW), "r_lskc_nd": (2600, BELOW), "r_qn_giu": (2980, BELOW),
    "r_qn_muc": (3120, BELOW), "r_kch_chuyen": (3480, BELOW), "r_kch_nhan": (3620, BELOW),
    "r_kn_no": (4030, BELOW), "r_kn_nhan": (4170, BELOW),
    "r_lskc": (2375, 2050), "r_kc_quy": (2600, 2250), "r_mon": None, "r_ahd": None,
    "r_kc_sct": None, "r_qn": None, "r_gq_qn": (3175, 2225), "r_bgq_qn": (3330, 2240),
    "r_trn_kn": None,
    "r_kn_sct": (3450, 2700, [[(2600, 2700)], [(4300, 2700), (4300, 2050)]]),
    # around the left end of the NGƯỜI DÙNG bar
    "r_sct": (80, ND_Y, [[(80, HT_Y)], [(80, 2550)]]),
    # around the right end of the NGƯỜI DÙNG bar
    "r_kc_dd": (5950, ND_Y, [[(5950, 2960), (2186, 2960)], [(5950, 560), (4430, 560)]],
                [((0.5, 1), (0.71, 1)), ((0.5, 0), (0.5, 0))]),
}
OV_SPEC = {"s_admin": (5280, 1450), "s_lm": (820, 920), "s_tn": (1280, 690),
           "s_lt": (3630, 640), "s_kc": (2150, 2230), "s_kch": (3550, 2230),
           "s_sqtv": (0, 0)}


def page_tong_quan():
    p = Page("p0", "0. Tổng quan", "EERD tổng thể hệ thống HarmoTrek")
    mid = (BAR_L + BAR_R) / 2
    p.ent("HT", mid, HT_Y, w=BAR_R - BAR_L, h=60, bare=True)
    p.ent("ND", mid, ND_Y, w=BAR_R - BAR_L, h=60, bare=True)
    # Repeat the hub names near both ends so a reader never has to scan the bar.
    bar_text = (FONT + "text;html=1;align=center;verticalAlign=middle;fontSize=13;"
                "fontStyle=1;strokeColor=none;fillColor=none;")
    for key, y in (("HT", HT_Y), ("ND", ND_Y)):
        for x in (BAR_L + 700, BAR_R - 700):
            p.vertex(escape(E[key][0]), bar_text, x, y, 200, 30)
    for k, (x, y) in OV_ENT.items():
        p.ent(k, x, y, bare=True)
    assert set(OV_ENT) | {"HT", "ND"} == set(E), set(E) - set(OV_ENT) - {"HT", "ND"}
    assert set(OV_REL) | {"r_tn_tl", "r_yc_retry"} == set(R), \
        set(R) - set(OV_REL) - {"r_tn_tl", "r_yc_retry"}
    for k, spec in OV_REL.items():
        if spec is None:
            p.rel(k, bare=True)
        elif len(spec) >= 3:
            p.rel(k, spec[0], spec[1], bare=True, pts=spec[2],
                  ports=spec[3] if len(spec) > 3 else None)
        else:
            p.rel(k, *spec, bare=True)
    p.rel("r_tn_tl", 1060, 820, rec="left", bare=True)
    p.rel("r_yc_retry", 1880, 400, bare=True,
          ports=[((1, 0.5), (0.2, 0)), ((0.5, 1), (0, 0.3))])
    for k, xy in OV_SPEC.items():
        p.spec(k, *xy)
    # Category: PA and DD reach the U circle along a corridor below the
    # request area instead of cutting across it.
    sups, cat, total = C["c_tc"]
    cx, cy = 1780, 1300
    circ = p.vertex("U", CIRCLE, cx, cy, CR, CR)
    p.edge(p.cid["ND"], circ, LINE)
    p.edge(p.cid["PA"], circ, LINE, points=[(3287, 1300)], extra="exitX=0.25;exitY=1;")
    p.edge(p.cid["DD"], circ, LINE, points=[(4330, 1253), (1800, 1253)])
    p._subset_line(circ, (cx, cy), p.cid[cat], p.pos[cat], total)
    legend(p, 4700, 1930)
    p.note("<b>Cách đọc</b><br>• Trang này gồm mọi thực thể, mối quan hệ, chuyên biệt hóa "
           "và kiểu hợp của hệ thống; thuộc tính nằm ở các trang 1–8.<br>• HỘI THOẠI và "
           "NGƯỜI DÙNG là hai thực thể trung tâm, vẽ thành hai thanh dài; mỗi đường thẳng "
           "đứng chạm thanh là một mối quan hệ với thực thể đó.<br>• Phía trên thanh NGƯỜI "
           "DÙNG: nhóm, tin nhắn, yêu cầu, bình chọn, lịch trình, địa điểm, quản trị. Phía "
           "dưới: tài khoản và chi tiêu nhóm.<br>• Nội dung tin nhắn lưu ở Synapse (Matrix); "
           "các thực thể còn lại lưu ở PostgreSQL.",
           5330, 1930, 520)
    return p


def build():
    pages = [page_tong_quan(), page_tai_khoan(), page_nhom(), page_tin_nhan(), page_yeu_cau(),
             page_dia_diem(), page_lich_trinh(), page_khoan_chi(), page_quy()]
    xml = ('<mxfile host="gen_eerd.py" type="device">' + "".join(p.xml() for p in pages)
           + "</mxfile>")
    OUT.write_text(xml, encoding="utf-8")
    return pages


if __name__ == "__main__":
    ps = build()
    print(f"wrote {OUT.relative_to(ROOT)} ({len(ps)} pages)")
