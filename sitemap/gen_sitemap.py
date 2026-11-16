"""Sinh sitemap HarmoTrek dạng draw.io (sitemap/sitemap.drawio).

Chạy: python3 sitemap/gen_sitemap.py
Bố cục theo template: nút gốc nối xuống các cột bằng thanh ngang (chế độ "h"),
mỗi cột liệt kê trang con thụt lề theo một trục dọc bên trái (chế độ "v").
"""
from xml.sax.saxutils import escape
import pathlib

W, H = 150, 40          # kích thước một ô trang
INDENT = 24             # thụt lề mỗi cấp trong cột
VGAP = 12               # khoảng cách dọc giữa các ô trong cột
HGAP = 22               # khoảng cách giữa các cột
BUS = 56                # khoảng cách từ nút cha tới hàng cột (chế độ h)

# Màu theo quyền truy cập ở mức tài khoản
ROLE = {
    "root": ("#f5f5f5", "#666666"),
    "K":    ("#fff2cc", "#d6b656"),   # Khách (chưa đăng nhập)
    "U":    ("#d5e8d4", "#82b366"),   # Người dùng đã đăng nhập
    "BA":   ("#dae8fc", "#6c8ebf"),   # Business Admin
    "SA":   ("#e1d5e7", "#9673a6"),   # System Admin
}
LEADER_STROKE = "#d79b00"


class N:
    def __init__(self, label, role="U", mode="v", children=(), leader=False, detail=False):
        self.label, self.role, self.mode = label, role, mode
        self.children = list(children)
        self.leader, self.detail = leader, detail
        self.x = self.y = 0
        self.w, self.h = W, H


def measure(n):
    for c in n.children:
        measure(c)
    if not n.children:
        n.tw, n.th = W, H
    elif n.mode == "v":
        n.tw = max(W, INDENT + max(c.tw for c in n.children))
        n.th = H + sum(VGAP + c.th for c in n.children)
    else:
        cw = sum(c.tw for c in n.children) + HGAP * (len(n.children) - 1)
        n.tw = max(W, cw)
        n.th = H + BUS + max(c.th for c in n.children)


def place(n, x, y):
    if n.mode == "h" and n.children:
        cw = sum(c.tw for c in n.children) + HGAP * (len(n.children) - 1)
        cx = x + (n.tw - cw) / 2
        n.x, n.y = x + (n.tw - W) / 2, y
        for c in n.children:
            place(c, cx, y + H + BUS)
            cx += c.tw + HGAP
    else:
        n.x, n.y = x, y
        cy = y + H + VGAP
        for c in n.children:
            place(c, x + INDENT, cy)
            cy += c.th + VGAP


def walk(n):
    yield n
    for c in n.children:
        yield from walk(c)


def build(root, legend_items, legend_anchor, page_name):
    measure(root)
    place(root, 20, 20)
    cells, ids = [], {}
    for i, n in enumerate(walk(root)):
        ids[id(n)] = f"n{i}"
        fill, stroke = ROLE[n.role]
        style = f"rounded=0;whiteSpace=wrap;html=1;fillColor={fill};strokeColor={stroke};fontSize=12;fontFamily=Helvetica;"
        if n.leader:
            style += f"strokeColor={LEADER_STROKE};strokeWidth=3;"
        if n.detail:
            style += "dashed=1;strokeWidth=2;"
        if n.role == "root":
            style += "fontStyle=1;"
        cells.append(
            f'<mxCell id="n{i}" value="{escape(n.label, {chr(34): "&quot;"})}" style="{style}" vertex="1" parent="1">'
            f'<mxGeometry x="{n.x:.0f}" y="{n.y:.0f}" width="{W}" height="{H}" as="geometry"/></mxCell>'
        )
    e = 0
    for n in walk(root):
        for c in n.children:
            if n.mode == "h":
                bus = n.y + H + BUS / 2
                pts = [(n.x + W / 2, bus), (c.x + W / 2, bus)]
                st = "exitX=0.5;exitY=1;entryX=0.5;entryY=0;"
            else:
                sx = n.x + 12
                pts = [(sx, c.y + H / 2)]
                st = f"exitX={12 / W:.4f};exitY=1;entryX=0;entryY=0.5;"
            pts_xml = "".join(f'<mxPoint x="{px:.0f}" y="{py:.0f}"/>' for px, py in pts)
            cells.append(
                f'<mxCell id="e{e}" style="edgeStyle=orthogonalEdgeStyle;rounded=0;html=1;endArrow=block;endFill=1;endSize=5;'
                f'strokeColor=#000000;{st}exitDx=0;exitDy=0;entryDx=0;entryDy=0;" edge="1" parent="1" '
                f'source="{ids[id(n)]}" target="{ids[id(c)]}"><mxGeometry relative="1" as="geometry">'
                f'<Array as="points">{pts_xml}</Array></mxGeometry></mxCell>'
            )
            e += 1

    # Khung chú thích, đặt dưới các cột được chỉ định
    cols, ncol = legend_anchor
    lx = min(c.x for c in cols) + 10
    ly = max(c.y + c.th for c in cols) + 36
    lw, lh, pad, gap = 150, 40, 18, 14
    rows = (len(legend_items) + ncol - 1) // ncol
    bw = pad * 2 + ncol * lw + (ncol - 1) * gap
    bh = 26 + pad + rows * lh + (rows - 1) * gap
    cells.append(
        f'<mxCell id="lg" value="Chú thích" style="rounded=1;arcSize=8;whiteSpace=wrap;html=1;fillColor=none;strokeColor=#666666;'
        f'verticalAlign=top;fontSize=12;fontStyle=1;spacingTop=4;" vertex="1" parent="1">'
        f'<mxGeometry x="{lx:.0f}" y="{ly:.0f}" width="{bw}" height="{bh}" as="geometry"/></mxCell>'
    )
    for k, (label, role, extra) in enumerate(legend_items):
        r, cl = divmod(k, ncol)
        fill, stroke = ROLE[role] if role else ("#ffffff", "#000000")
        st = f"rounded=0;whiteSpace=wrap;html=1;fillColor={fill};strokeColor={stroke};fontSize=11;{extra}"
        cells.append(
            f'<mxCell id="lg{k}" value="{escape(label)}" style="{st}" vertex="1" parent="1">'
            f'<mxGeometry x="{lx + pad + cl * (lw + gap):.0f}" y="{ly + 26 + r * (lh + gap):.0f}" width="{lw}" height="{lh}" as="geometry"/></mxCell>'
        )
    # Khung trong suốt bao toàn sơ đồ để ảnh xuất ra có lề, không cắt nét viền ở mép
    fw = max(root.tw + 40, lx + bw + 20)
    fh = max(root.th + 40, ly + bh + 20)
    cells.insert(0, f'<mxCell id="frame" value="" style="rounded=0;html=1;fillColor=none;strokeColor=none;" vertex="1" parent="1">'
                    f'<mxGeometry x="0" y="0" width="{fw:.0f}" height="{fh:.0f}" as="geometry"/></mxCell>')
    model = (
        '<mxGraphModel dx="1600" dy="900" grid="0" gridSize="10" guides="1" tooltips="1" connect="1" arrows="1" '
        'fold="1" page="0" pageScale="1" pageWidth="1600" pageHeight="900" math="0" shadow="0"><root>'
        '<mxCell id="0"/><mxCell id="1" parent="0"/>' + "".join(cells) + "</root></mxGraphModel>"
    )
    return f'<diagram name="{escape(page_name)}" id="{page_name.replace(" ", "-")}">{model}</diagram>'


LEADER = ("Chỉ Trưởng nhóm thao tác", None, f"strokeColor={LEADER_STROKE};strokeWidth=3;")


def overview():
    trip = N("Màn hình chuyến đi", detail=True)
    cols = [
        N("Trang giới thiệu", "K", children=[
            N("Đăng ký", "K", children=[
                N("Xác minh email", "K", children=[N("Thiết lập sở thích lần đầu")])]),
            N("Đăng nhập", "K", children=[
                N("Quên mật khẩu", "K", children=[N("Đặt mật khẩu mới", "K")])]),
            N("Liên kết mời", "K"),
        ]),
        N("Chuyến đi (Trang của tôi)", children=[
            N("Tạo chuyến đi"), N("Lời mời đã nhận"), trip]),
        N("Nhóm", children=[N("Tạo nhóm"), N("Mời thành viên")]),
        N("Khám phá", children=[N("Chi tiết địa điểm")]),
        N("Cộng đồng", children=[
            N("Chi tiết chuyến đi tham khảo"),
            N("Đăng chuyến đi tham khảo", leader=True),
            N("Đề xuất địa điểm mới")]),
        N("Thông báo"),
        N("Hồ sơ", children=[
            N("Sở thích du lịch"), N("Thông tin cá nhân"), N("Đăng nhập và bảo mật"),
            N("Tài khoản nhận tiền"), N("Đăng xuất")]),
        N("Admin", "root", children=[
            N("Business Admin", "BA", children=[
                N("Duyệt đề xuất địa điểm", "BA"),
                N("Dữ liệu địa điểm", "BA", children=[N("Cập nhật dữ liệu địa điểm", "BA")]),
                N("Chuyến đi tham khảo bị báo cáo", "BA", children=[N("Gỡ chuyến đi vi phạm", "BA")])]),
            N("System Admin", "SA", children=[
                N("Theo dõi lỗi", "SA"), N("Log, số đo và trace", "SA"),
                N("Tài khoản và vai trò", "SA", children=[
                    N("Cấp và thu hồi vai trò", "SA"), N("Khóa tài khoản", "SA")])])]),
    ]
    root = N("HarmoTrek", "root", mode="h", children=cols)
    legend = [
        ("Khách (chưa đăng nhập)", "K", ""),
        ("Người dùng đã đăng nhập", "U", ""),
        ("Business Admin", "BA", ""),
        ("System Admin", "SA", ""),
        LEADER,
        ("Nhánh có hình chi tiết riêng", None, "dashed=1;strokeWidth=2;"),
    ]
    return build(root, legend, ([cols[3], cols[4], cols[5]], 2), "Sitemap tổng quan")


def trip_detail():
    cols = [
        N("Hội thoại", children=[N("Thông tin chuyến đi"), N("Thành viên chuyến đi")]),
        N("Lịch trình", children=[
            N("Gợi ý phương án", children=[N("Kết quả gợi ý")]),
            N("Chi tiết phương án", children=[N("So sánh hai phương án")])]),
        N("Bản đồ"),
        N("Khai báo", children=[N("Xem lại và chọn mục chia sẻ")]),
        N("Chi tiêu", children=[
            N("Sổ chi tiêu", children=[
                N("Ghi khoản chi"), N("Chi tiết khoản chi"), N("Góp tiền vào quỹ nhóm"),
                N("Quyết toán", leader=True), N("Trả nợ bằng VietQR")])]),
        N("Chuyến đi đang diễn ra", children=[
            N("Báo trễ, đổi kế hoạch", children=[N("Phương án thay thế")]),
            N("Cài đặt theo dõi", children=[N("Xuất và chia sẻ lịch trình")]),
            N("Xem lại chuyến đi đã kết thúc")]),
    ]
    root = N("Màn hình chuyến đi", "U", mode="h", children=cols)
    legend = [("Người dùng đã đăng nhập", "U", ""), LEADER]
    return build(root, legend, ([cols[2], cols[3]], 1), "Sitemap màn hình chuyến đi")


if __name__ == "__main__":
    out = pathlib.Path(__file__).with_name("sitemap.drawio")
    out.write_text(
        '<mxfile host="drawio-mcp">' + overview() + trip_detail() + "</mxfile>\n", encoding="utf-8")
    print("wrote", out)
