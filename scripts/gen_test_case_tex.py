"""Generate report LaTeX for test cases from DACN_Testcase.xlsx (via tc.json dump)."""
import json, re, sys

src, out_main, out_app, uc_file = sys.argv[1:5]
d = json.load(open(src))
uc_labels = set(re.findall(r"label\{subsubsec:(uc-[0-9-]+)\}", open(uc_file).read()))


def esc(s):
    s = (s or "").strip()
    s = s.replace("\\", r"\textbackslash{}")
    for a, b in [("&", r"\&"), ("%", r"\%"), ("$", r"\$"), ("#", r"\#"), ("_", r"\_"),
                 ("{", r"\{"), ("}", r"\}"), ("~", r"\textasciitilde{}"), ("^", r"\textasciicircum{}")]:
        s = s.replace(a, b)
    s = s.replace("“", "``").replace("”", "''").replace('"', "''")
    s = re.sub(r"\s*\n\s*", r" \\newline ", s)
    return s


def link_uc(s):
    def rep(m):
        uid = m.group(0)
        lab = uid.lower()
        return rf"\hyperref[subsubsec:{lab}]{{{uid}}}" if lab in uc_labels else uid
    return re.sub(r"UC-\d{2}-\d{4}", rep, s)


# ---------- summary ----------
groups = []  # [(feature, [(id,name,desc,tech)])]
for r in d["Test case summary"][1:]:
    if r[0] and not r[0].startswith("TC-"):
        groups.append((r[0], []))
    elif r[0]:
        groups[-1][1].append(r[:4])

# ---------- details ----------
det = []  # [(feature, [tc dict])]
for r in d["Test case details"][1:]:
    if r[0] and not r[0].startswith("TC-") and not any(r[1:]):
        det.append((r[0], []))
    elif r[0]:
        note = r[7] or ""
        tech, _, ref = note.partition("|")
        det[-1][1].append(dict(id=r[0], name=r[1], desc=r[2], pre=r[3], tech=tech.strip(),
                               ref=ref.strip(), steps=[(r[4], r[5], r[6])]))
    else:
        det[-1][1][-1]["steps"].append((r[4], r[5], r[6]))

uc_of = {}
for feat, tcs in det:
    refs = []
    for t in tcs:
        for u in re.findall(r"UC-\d{2}-\d{4}", t["ref"]):
            if u not in refs and not u.startswith("UC-08"):
                refs.append(u)
    uc_of[feat] = refs

n_total = sum(len(t) for _, t in groups)
tech_count = {}
for _, tcs in groups:
    for t in tcs:
        tech_count[t[3]] = tech_count.get(t[3], 0) + 1

# ---------- main section ----------
M = []
M.append(r"""\subsubsection{Thiết kế test case}
\label{sec:thiet-ke-test-case}

Nhóm thiết kế test case theo hướng kiểm thử hộp đen (black-box testing): mỗi test case được xây dựng từ đặc tả use case ở Phụ lục~\ref{app:use-case} và chỉ quan sát dữ liệu vào, thao tác của người dùng cùng phản hồi của hệ thống, không phụ thuộc vào cấu trúc mã nguồn. Để giữ số lượng kịch bản ở mức kiểm soát được mà vẫn phủ các luồng chính, luồng thay thế và luồng ngoại lệ, nhóm kết hợp ba kỹ thuật sau:

\begin{itemize}
    \item \textbf{Kiểm thử theo use case (Use-case testing).} Test case đi theo luồng cơ bản, luồng thay thế và luồng ngoại lệ của từng use case. Kỹ thuật này kiểm tra các tình huống sử dụng thực tế, kể cả các tình huống nhiều phiên như thành viên bị loại khỏi chuyến đi hoặc chuyến đi kết thúc trong lúc người dùng đang thao tác.
    \item \textbf{Phân vùng tương đương (Equivalence Partitioning -- ECP).} Dữ liệu đầu vào được chia thành các lớp mà hệ thống xử lý giống nhau, chẳng hạn email sai định dạng, email đã tồn tại hoặc địa điểm đã ngừng hoạt động. Mỗi lớp chỉ cần một giá trị đại diện, nhờ đó số test case giảm mà mỗi lớp vẫn được kiểm tra.
    \item \textbf{Phân tích giá trị biên (Boundary Value Analysis -- BVA).} Kỹ thuật này kiểm tra các giá trị nằm ngay tại và ngay dưới ngưỡng của ràng buộc. Ví dụ, mật khẩu được thử với độ dài 7 và 8 ký tự để kiểm tra ngưỡng tối thiểu 8 ký tự trong đặc tả UC-01-0001.
\end{itemize}
""")
feat_desc = ", ".join(
    rf"\textit{{{esc(f)}}} ({', '.join(link_uc(u) for u in uc_of.get(f, []))})" for f, _ in groups)
tech_txt = ", ".join(f"{v} test case {k}" for k, v in tech_count.items())
M.append(rf"""Bộ test case hiện gồm {n_total} test case cho {len(groups)} tính năng: {feat_desc}. Trong đó có {tech_txt}. Mỗi test case được đánh mã theo dạng TC-xx-yyy, trong đó xx là số thứ tự của tính năng và yyy là số thứ tự của test case trong tính năng. Bảng~\ref{{tab:test-case-summary}} liệt kê tên, mục đích và kỹ thuật của từng test case. Tiền điều kiện, các bước thực hiện và kết quả mong đợi của từng bước được trình bày chi tiết ở Phụ lục~\ref{{app:test-case}}.
""")
M.append(r"""{\small\renewcommand{\arraystretch}{1.25}
\begin{xltabular}{\linewidth}{|P{2.3cm}|P{4.6cm}|>{\raggedright\arraybackslash}X|P{1.9cm}|}
    \caption{Danh sách test case}
    \label{tab:test-case-summary} \\
    \hline
    \textbf{Mã test case} & \textbf{Tên test case} & \textbf{Mô tả} & \textbf{Kỹ thuật} \\
    \hline
    \endfirsthead
    \caption[]{Danh sách test case (tiếp theo)} \\
    \hline
    \textbf{Mã test case} & \textbf{Tên test case} & \textbf{Mô tả} & \textbf{Kỹ thuật} \\
    \hline
    \endhead""")
for i, (feat, tcs) in enumerate(groups, 1):
    M.append(rf"    \multicolumn{{4}}{{|l|}}{{\textbf{{{i:02d} -- {esc(feat)}}}}} \\")
    M.append(r"    \hline")
    for tid, name, desc, tech in tcs:
        M.append(rf"    {esc(tid)} & {esc(name)} & {esc(desc)} & {esc(tech)} \\")
        M.append(r"    \hline")
M.append(r"""\end{xltabular}}
""")
open(out_main, "w").write("\n".join(M))

# ---------- appendix ----------
A = []
A.append(r"""\section{Mô tả chi tiết thiết kế test case}
\label{app:test-case}

Phụ lục này trình bày chi tiết các test case đã liệt kê ở Bảng~\ref{tab:test-case-summary} (Mục~\ref{sec:thiet-ke-test-case}), nhóm theo tính năng được kiểm thử. Mỗi test case gồm mã, tên, mục đích, tiền điều kiện, kỹ thuật thiết kế và use case liên quan, sau đó là chuỗi bước thực hiện; mỗi bước nêu thao tác của người kiểm thử và kết quả mong đợi để đối chiếu khi chạy thử.

% Độ rộng cột: bảng rộng \linewidth+3cm như bảng đặc tả use case ở Phụ lục~\ref{app:use-case}.
\newlength{\tcColA}\setlength{\tcColA}{2.6cm}
\newlength{\tcColB}\setlength{\tcColB}{\dimexpr(\linewidth+3cm-\tcColA-6\tabcolsep-4\arrayrulewidth)/2\relax}
\newlength{\tcSpan}\setlength{\tcSpan}{\dimexpr2\tcColB+2\tabcolsep+\arrayrulewidth\relax}
\newcommand{\tcRow}[2]{\textbf{#1} & \multicolumn{2}{>{\raggedright\arraybackslash}p{\tcSpan}|}{#2} \\ \hline}
""")
for i, (feat, tcs) in enumerate(det, 1):
    refs = ", ".join(link_uc(u) for u in uc_of[feat])
    A.append(rf"""\subsection{{Test case tính năng {i:02d} -- {esc(feat)}}}
\label{{app:tc-{i:02d}}}

Bảng~\ref{{tab:tc-detail-{i:02d}}} mô tả {len(tcs)} test case của tính năng {esc(feat)[0].lower() + esc(feat)[1:]}, được xây dựng từ đặc tả {refs}.

{{\setlength{{\LTleft}}{{-1.5cm}}\setlength{{\LTright}}{{-1.5cm}}\small\renewcommand{{\arraystretch}}{{1.2}}
\begin{{longtable}}{{|P{{\tcColA}}|P{{\tcColB}}|P{{\tcColB}}|}}
    \caption{{Chi tiết test case -- {esc(feat)}}}
    \label{{tab:tc-detail-{i:02d}}} \\
    \hline
    \endfirsthead
    \caption[]{{Chi tiết test case -- {esc(feat)} (tiếp theo)}} \\
    \hline
    \endhead""")
    for j, t in enumerate(tcs):
        if j:
            A.append(r"    \noalign{\vskip 6pt}" + "\n" + r"    \hline")
        A.append(rf"    \tcRow{{Mã test case}}{{\textbf{{{esc(t['id'])}}}}}")
        A.append(rf"    \tcRow{{Tên test case}}{{{esc(t['name'])}}}")
        A.append(rf"    \tcRow{{Mô tả}}{{{esc(t['desc'])}}}")
        A.append(rf"    \tcRow{{Tiền điều kiện}}{{{esc(t['pre'])}}}")
        A.append(rf"    \tcRow{{Kỹ thuật}}{{{esc(t['tech'])}}}")
        A.append(rf"    \tcRow{{Tham chiếu}}{{{link_uc(esc(t['ref']))}}}")
        A.append(r"    \textbf{Bước} & \textbf{Thao tác} & \textbf{Kết quả mong đợi} \\" + "\n    \\hline")
        for k, (sn, sd, er) in enumerate(t["steps"]):
            num = re.sub(r"^Step\s*", "", sn or "")
            A.append(rf"    Bước {esc(num)} & {esc(sd)} & {esc(er)} \\" + "\n    \\hline")
    A.append(r"""\end{longtable}}
""")
open(out_app, "w").write("\n".join(A))
print("ok", n_total, tech_count, uc_of)
