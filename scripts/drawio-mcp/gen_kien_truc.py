#!/usr/bin/env python3
"""Generate the architecture overview diagram (kien-truc-tong-quan) as a .drawio file.

Every shape and every edge point is absolute and defined here, so the layout is
reproducible and edges can be edited by changing a number instead of dragging.

Usage:
    gen_kien_truc.py --out docs/UML/diagrams/kien-truc-tong-quan.drawio
"""
import argparse
import base64
from pathlib import Path
from xml.sax.saxutils import escape, quoteattr

ICON_DIR = Path(__file__).resolve().parents[2] / "docs" / "UML" / "diagrams" / "icons"

ABS = {}          # id -> (x, y, w, h) absolute
CELLS = []        # xml fragments, in z-order

BASE = "html=1;whiteSpace=wrap;fontSize=12;"
BOX = BASE + "rounded=1;arcSize=8;strokeColor=#1a1a1a;fillColor=#ffffff;strokeWidth=1.5;"
BLUE = BASE + "rounded=1;arcSize=8;strokeColor=#1a1a1a;fillColor=#dae8fc;strokeWidth=1.5;"
EXT = BASE + "rounded=0;dashed=1;dashPattern=8 4;strokeColor=#2b2b5e;fillColor=#ffffff;strokeWidth=1.5;"


def uri(name):
    """Inline an icon as a data URI (draw.io styles drop the ';base64' part)."""
    for ext, mime in (("svg", "svg+xml"), ("png", "png")):
        f = ICON_DIR / f"{name}.{ext}"
        if f.exists():
            return f"data:image/{mime}," + base64.b64encode(f.read_bytes()).decode()
    raise FileNotFoundError(name)


def icon_style(base, name, size=30):
    return (base + f"shape=label;image={uri(name)};imageAlign=left;imageVerticalAlign=middle;"
            f"imageWidth={size};imageHeight={size};imageAspect=1;spacingLeft={size + 16};")


def icon(iid, name, x, y, size=26, parent="1"):
    px, py = (ABS[parent][0], ABS[parent][1]) if parent != "1" else (0, 0)
    CELLS.append(f'<mxCell id="{iid}" value="" style="shape=image;html=1;imageAspect=1;aspect=fixed;'
                 f'image={uri(name)};" vertex="1" parent="{parent}"><mxGeometry x="{x - px}" y="{y - py}" '
                 f'width="{size}" height="{size}" as="geometry"/></mxCell>')


def container(cid, title, x, y, w, h, style=None):
    ABS[cid] = (x, y, w, h)
    st = style or ("swimlane;html=1;whiteSpace=wrap;fontSize=13;fontStyle=1;startSize=28;"
                   "rounded=0;strokeColor=#1f3b73;fillColor=none;strokeWidth=1.5;swimlaneFillColor=none;")
    CELLS.append(f'<mxCell id="{cid}" value={quoteattr(title)} style="{st}" vertex="1" parent="1">'
                 f'<mxGeometry x="{x}" y="{y}" width="{w}" height="{h}" as="geometry"/></mxCell>')


def node(nid, label, x, y, w, h, style=BOX, parent=None):
    ABS[nid] = (x, y, w, h)
    px, py = (ABS[parent][0], ABS[parent][1]) if parent else (0, 0)
    CELLS.append(f'<mxCell id="{nid}" value={quoteattr(label)} style="{style}" vertex="1" '
                 f'parent="{parent or "1"}"><mxGeometry x="{x - px}" y="{y - py}" width="{w}" '
                 f'height="{h}" as="geometry"/></mxCell>')


def frac(nid, pt):
    x, y, w, h = ABS[nid]
    return (round((pt[0] - x) / w, 4), round((pt[1] - y) / h, 4))


def edge(eid, src, a, tgt, b, label="", pts=(), both=False, kind="solid"):
    ex, ey = frac(src, a)
    nx, ny = frac(tgt, b)
    color = {"solid": "#1a1a1a", "err": "#4b3a8c", "met": "#6b6b6b"}[kind]
    dash = "dashed=1;dashPattern=6 4;" if kind in ("err", "met") else ""
    st = (f"html=1;rounded=0;jumpStyle=arc;jumpSize=8;endArrow=classic;endFill=1;endSize=6;"
          f"{'startArrow=classic;startFill=1;startSize=6;' if both else ''}"
          f"strokeWidth=1.5;strokeColor={color};{dash}fontSize=11;fontColor={color};"
          f"labelBackgroundColor=#ffffff;exitX={ex};exitY={ey};exitPerimeter=0;"
          f"entryX={nx};entryY={ny};entryPerimeter=0;")
    pl = "".join(f'<mxPoint x="{px}" y="{py}"/>' for px, py in pts)
    arr = f'<Array as="points">{pl}</Array>' if pts else ""
    CELLS.append(f'<mxCell id="{eid}" value={quoteattr(label)} style="{st}" edge="1" source="{src}" '
                 f'target="{tgt}" parent="1"><mxGeometry relative="1" as="geometry">{arr}</mxGeometry></mxCell>')


def build():
    # ---- boundary and groups -------------------------------------------------
    CELLS.append('<mxCell id="boundary" value="" style="rounded=1;arcSize=1;html=1;dashed=1;dashPattern=2 3;'
                 'strokeColor=#1e88e5;strokeWidth=2;fillColor=none;" vertex="1" parent="1">'
                 '<mxGeometry x="430" y="30" width="1380" height="1100" as="geometry"/></mxCell>')
    CELLS.append('<mxCell id="boundary_lbl" value="Docker Compose (một máy chủ)" style="text;html=1;fontSize=13;'
                 'fontStyle=1;fontColor=#1e88e5;align=left;spacingLeft=34;" vertex="1" parent="1">'
                 '<mxGeometry x="450" y="1097" width="320" height="26" as="geometry"/></mxCell>')

    container("client", "Client", 40, 120, 340, 440)
    for i, (lab, x) in enumerate([("Người<br>dùng", 70), ("Quản trị<br>viên", 150),
                                  ("Quản trị<br>hệ thống", 230), ("Siêu quản<br>trị viên", 310)]):
        node(f"actor{i}", lab, x, 155, 30, 50,
             "shape=umlActor;verticalLabelPosition=bottom;verticalAlign=top;html=1;fontSize=11;"
             "strokeColor=#1a1a1a;fillColor=#ffffff;", parent="client")
    node("web", "<b>Next.js (web)</b><br>Trang người dùng và trang quản trị (RBAC)<br>Tailwind CSS, shadcn/ui",
         60, 260, 300, 90, icon_style(BOX, "nextdotjs", 34), parent="client")
    node("rn", "<b>React Native (mobile)</b>", 60, 370, 300, 60, icon_style(BOX, "react", 34), parent="client")
    node("matrix", "<b>Matrix client SDK</b><br>Client-Server API", 60, 450, 300, 70, icon_style(BOX, "matrix", 34), parent="client")

    node("google", "<b>Google</b><br>OpenID Connect (ID token)", 40, 650, 340, 70, icon_style(EXT, "google", 30))
    node("uptime", "<b>Uptime check</b> (dịch vụ ngoài)<br>ping /api/health định kỳ<br>"
                   "cảnh báo tới Quản trị hệ thống", 40, 830, 340, 110, EXT)

    node("nginx", "<b>Nginx</b><br>reverse proxy,<br>TLS", 490, 250, 110, 720,
         BASE + "rounded=1;arcSize=6;strokeColor=#2e7d32;fillColor=#d5e8d4;strokeWidth=2;shape=label;"
         f"image={uri('nginx')};imageAlign=center;imageVerticalAlign=top;imageWidth=52;imageHeight=52;"
         "imageAspect=1;verticalAlign=top;spacingTop=62;")
    node("nextsrv", "<b>Next.js server</b><br>next start", 460, 60, 180, 60, icon_style(BOX, "nextdotjs", 28))

    container("sandbox", "OpenShell sandbox (NVIDIA OpenShell v0.1.5)", 800, 50, 530, 140,
              "swimlane;html=1;whiteSpace=wrap;fontSize=13;fontStyle=1;startSize=28;rounded=0;"
              "dashed=1;dashPattern=8 4;strokeColor=#2e9e2e;fillColor=none;strokeWidth=1.5;swimlaneFillColor=none;")
    node("harness", "<b>Harness (Pi, TypeScript)</b>", 830, 90, 340, 60, icon_style(BOX, "pi", 32), parent="sandbox")
    node("gateway", "<b>OpenShell gateway</b>", 1400, 135, 170, 50, icon_style(BOX, "nvidia", 26))

    container("llm", "LLM provider", 1880, 45, 300, 130,
              "swimlane;html=1;whiteSpace=wrap;fontSize=13;fontStyle=1;startSize=28;rounded=0;"
              "dashed=1;dashPattern=8 4;strokeColor=#2b2b5e;fillColor=none;strokeWidth=1.5;swimlaneFillColor=none;")
    node("openrouter", "<b>OpenRouter API</b>", 1910, 75, 240, 60, icon_style(BOX, "openrouter", 32), parent="llm")

    container("app", "Application server", 800, 260, 530, 250)
    node("gin", "<b>Gin API (Go, Gin)</b><br>REST API, cấp và kiểm tra JWT, RBAC, SSE<br>"
                "POST /api/admin/monitoring-session<br>GET /api/internal/grafana-auth (nội bộ)",
         830, 300, 470, 180, icon_style(BLUE, "go", 54), parent="app")

    container("data", "Data storage", 1440, 260, 330, 260)
    node("pg", "<b>PostgreSQL</b>", 1470, 300, 270, 50, icon_style(BOX, "postgresql", 32), parent="data")
    node("sw", "<b>SeaweedFS</b><br>lưu tệp (S3 API)", 1470, 365, 270, 60, icon_style(BOX, "seaweedfs", 36), parent="data")
    node("rd", "<b>Redis</b><br>hàng đợi, pub/sub, cache", 1470, 440, 270, 60, icon_style(BOX, "redis", 36), parent="data")

    container("chat", "Real-time chat", 800, 560, 530, 130)
    node("syn", "<b>Synapse</b><br>Matrix homeserver", 830, 605, 200, 60, icon_style(BOX, "matrix", 32), parent="chat")
    node("hdb", "<b>Homeserver DB</b><br>PostgreSQL", 1100, 605, 200, 60, icon_style(BOX, "postgresql", 32), parent="chat")

    container("compute", "Compute", 1440, 600, 330, 100)
    node("rust", "<b>Rust worker</b><br>bộ giải, bộ kiểm tra", 1530, 640, 210, 50, icon_style(BLUE, "rust", 32), parent="compute")

    container("mon", "Monitoring", 800, 800, 970, 260)
    node("graf", "<b>Grafana</b><br>dashboard, cảnh báo", 830, 900, 180, 70, icon_style(BOX, "grafana", 34), parent="mon")
    node("loki", "<b>Loki</b><br>log", 1080, 850, 170, 55, icon_style(BOX, "loki", 32), parent="mon")
    node("prom", "<b>Prometheus</b><br>metrics", 1080, 950, 170, 55, icon_style(BOX, "prometheus", 32), parent="mon")
    node("alloy", "<b>Alloy</b><br>log mọi container, metrics", 1320, 880, 250, 90, icon_style(BOX, "alloy", 36), parent="mon")

    container("sentryc", "Error tracking (SaaS)", 1880, 470, 300, 130,
              "swimlane;html=1;whiteSpace=wrap;fontSize=13;fontStyle=1;startSize=28;rounded=0;"
              "dashed=1;dashPattern=8 4;strokeColor=#2b2b5e;fillColor=none;strokeWidth=1.5;swimlaneFillColor=none;")
    node("sentry", "<b>Sentry</b><br>sentry.io", 1910, 505, 240, 70,
         icon_style(BASE + "rounded=1;arcSize=8;strokeColor=#2b2b5e;fillColor=#ffffff;strokeWidth=2;", "sentry", 34), parent="sentryc")

    icon("ic_ts", "typescript", 1128, 100, 30)
    icon("ic_nv", "nvidia", 1290, 56, 24)
    icon("ic_docker", "docker", 450, 1097, 26)

    CELLS.append('<mxCell id="legend" value="&lt;b&gt;Chú thích&lt;/b&gt;&lt;br&gt;'
                 '&lt;font color=&quot;#1a1a1a&quot;&gt;━━▶&lt;/font&gt; luồng yêu cầu / dữ liệu&lt;br&gt;'
                 '&lt;font color=&quot;#4b3a8c&quot;&gt;╍╍▶&lt;/font&gt; lỗi và dữ liệu Sentry&lt;br&gt;'
                 '&lt;font color=&quot;#6b6b6b&quot;&gt;╍╍▶&lt;/font&gt; log, metrics" '
                 'style="text;html=1;whiteSpace=wrap;fontSize=12;align=left;verticalAlign=top;'
                 'strokeColor=#9e9e9e;fillColor=#ffffff;spacingLeft=8;spacingTop=4;" vertex="1" parent="1">'
                 '<mxGeometry x="1880" y="700" width="300" height="100" as="geometry"/></mxCell>')

    # ---- edges: request flow -------------------------------------------------
    edge("e_https", "client", (380, 305), "nginx", (490, 305), "HTTPS", both=True)
    edge("e_slash", "nextsrv", (550, 120), "nginx", (550, 250), "/", both=True)
    edge("e_http", "nextsrv", (640, 90), "gin", (830, 330), "HTTP", [(720, 90), (720, 330)])
    edge("e_api", "nginx", (600, 372), "gin", (830, 372), "/api", both=True)
    edge("e_authreq", "nginx", (600, 410), "gin", (830, 410), "auth_request (cookie)")
    edge("e_authres", "gin", (830, 440), "nginx", (600, 440), "200 + X-WEBAUTH-USER")
    edge("e_graf", "nginx", (600, 935), "graf", (830, 935), "/grafana + X-WEBAUTH-USER")
    edge("e_matrix", "nginx", (600, 635), "syn", (830, 635), "/_matrix", both=True)
    edge("e_uptime", "uptime", (380, 880), "nginx", (490, 880), "/api/health")
    edge("e_oidc", "client", (210, 560), "google", (210, 650), "OpenID Connect", both=True)

    edge("e_h_req", "gin", (880, 300), "harness", (880, 150), "HTTP (request)")
    edge("e_h_sse", "harness", (1000, 150), "gin", (1000, 300), "SSE (AG-UI events)")
    edge("e_h_tool", "harness", (1120, 150), "gin", (1120, 300), "tool call (scoped token)")
    edge("e_llm", "harness", (1170, 105), "openrouter", (1910, 105), "Provider API", both=True)
    edge("e_gw", "gateway", (1400, 160), "sandbox", (1330, 160), "tạo sandbox")

    edge("e_sql", "gin", (1300, 325), "pg", (1470, 325), "SQL", both=True)
    edge("e_obj", "gin", (1300, 395), "sw", (1470, 395), "object", both=True)
    edge("e_enq", "gin", (1300, 465), "rd", (1470, 465), "enqueue job", both=True)
    edge("e_deq", "rd", (1650, 500), "rust", (1650, 640), "dequeue job, write result", both=True)
    edge("e_admin", "gin", (950, 480), "syn", (950, 605), "Admin API")
    edge("e_syndb", "syn", (1030, 635), "hdb", (1100, 635), "", both=True)

    # ---- edges: errors and Sentry -------------------------------------------
    edge("s_next", "nextsrv", (550, 60), "sentry", (2150, 540), "lỗi (SDK)",
         [(550, 15), (2215, 15), (2215, 540)], kind="err")
    edge("s_gin", "gin", (1250, 300), "sentry", (1910, 525), "lỗi (SDK)",
         [(1250, 225), (1840, 225), (1840, 525)], kind="err")
    edge("s_rust", "rust", (1740, 665), "sentry", (1910, 555), "lỗi (SDK)",
         [(1860, 665), (1860, 555)], kind="err")
    edge("s_web", "web", (60, 305), "sentry", (2110, 575), "lỗi (SDK, trình duyệt)",
         [(12, 305), (12, 1165), (2110, 1165)], kind="err")
    edge("s_graf", "graf", (920, 970), "sentry", (2030, 575), "Sentry data source (HTTPS, token chỉ đọc)",
         [(920, 1095), (2030, 1095)], kind="err")

    # ---- edges: monitoring ---------------------------------------------------
    edge("m_syn", "syn", (900, 665), "alloy", (1350, 880), "metrics", [(900, 760), (1350, 760)], kind="met")
    edge("m_gin", "gin", (1075, 480), "alloy", (1400, 880), "metrics", [(1075, 740), (1400, 740)], kind="met")
    edge("m_data", "data", (1480, 520), "alloy", (1480, 880), "metrics (exporter)", kind="met")
    edge("m_rust", "rust", (1550, 690), "alloy", (1550, 880), "metrics", kind="met")
    edge("a_loki", "alloy", (1320, 900), "loki", (1250, 877), "log", [(1290, 900), (1290, 877)], kind="met")
    edge("a_prom", "alloy", (1320, 955), "prom", (1250, 977), "remote_write",
         [(1270, 955), (1270, 977)], kind="met")
    edge("g_loki", "graf", (1010, 915), "loki", (1080, 877), "query", [(1045, 915), (1045, 877)])
    edge("g_prom", "graf", (1010, 955), "prom", (1080, 977), "query", [(1030, 955), (1030, 977)])


def main():
    ap = argparse.ArgumentParser()
    ap.add_argument("--out", required=True)
    args = ap.parse_args()
    build()
    body = "\n".join(CELLS)
    xml = ('<mxfile host="app.diagrams.net"><diagram id="kien-truc-tong-quan" name="Kiến trúc tổng quan">'
           '<mxGraphModel dx="1400" dy="900" grid="0" gridSize="10" guides="1" tooltips="1" connect="1" '
           'arrows="1" fold="1" page="1" pageScale="1" pageWidth="2260" pageHeight="1200" math="0" shadow="0">'
           f'<root><mxCell id="0"/><mxCell id="1" parent="0"/>\n{body}\n</root></mxGraphModel></diagram></mxfile>')
    with open(args.out, "w", encoding="utf-8") as f:
        f.write(xml)
    print("wrote", args.out)


if __name__ == "__main__":
    main()
