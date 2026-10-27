"""Tests for the use-case consistency check.

The check compares three artifacts that are supposed to agree:
the inventory (source of truth), the draw.io XML, and the report appendix.
"""
import sys
import textwrap
import unittest
from pathlib import Path

sys.path.insert(0, str(Path(__file__).parent))

import check_uc_consistency as chk


def inventory(rows, notes=""):
    """Build a minimal inventory markdown document."""
    return textwrap.dedent(f"""\
        ## UC-01 Tài khoản

        | ID | Use case | Actor | Relations | Source |
        | --- | --- | --- | --- | --- |
        {rows}

        {notes}
        """)


def diagram(pages):
    """Build a minimal draw.io mxfile from {page_name: [cells]}."""
    out = ['<mxfile host="app.diagrams.net">']
    for name, cells in pages.items():
        out.append(f'<diagram name="{name}" id="p-{abs(hash(name))}"><mxGraphModel><root>')
        out.extend(cells)
        out.append('</root></mxGraphModel></diagram>')
    out.append('</mxfile>')
    return "".join(out)


def boundary(bid, value="HarmoTrek", parent="1"):
    return (f'<mxCell id="{bid}" parent="{parent}" value="{value}" vertex="1" '
            f'style="rounded=0;fillColor=#FFFFFF;strokeColor=#333333;verticalAlign=top;">'
            f'<mxGeometry x="0" y="0" width="600" height="400" as="geometry"/></mxCell>')


def uc_cell(cid, value, parent):
    return (f'<mxCell id="{cid}" parent="{parent}" value="{value}" vertex="1" '
            f'style="ellipse;fillColor=#1ba1e2;strokeColor=#006EAF;fontColor=#ffffff;">'
            f'<mxGeometry x="20" y="20" width="200" height="80" as="geometry"/></mxCell>')


def actor_cell(aid, value="Khách"):
    return (f'<mxCell id="{aid}" parent="1" value="{value}" vertex="1" '
            f'style="shape=umlActor;fillColor=none;strokeColor=#344054;">'
            f'<mxGeometry x="0" y="0" width="40" height="80" as="geometry"/></mxCell>')


def edge(eid, source, target, label="", style="endArrow=none;"):
    return (f'<mxCell id="{eid}" edge="1" parent="1" source="{source}" target="{target}" '
            f'value="{label}" style="{style}"><mxGeometry relative="1" as="geometry"/></mxCell>')


class InventoryParsingTest(unittest.TestCase):
    def test_parses_use_case_rows(self):
        inv = chk.parse_inventory(inventory(
            "| UC-01-0001 | Đăng ký tài khoản | Khách | | FR-01, US-24 |\n"
            "| UC-01-0002 | Đăng nhập bằng Google | Khách; Google | gen → UC-01-0001 | FR-03 |"
        ))
        self.assertIn("UC-01-0001", inv.use_cases)
        uc = inv.use_cases["UC-01-0001"]
        self.assertEqual(uc.name, "Đăng ký tài khoản")
        self.assertEqual(uc.actors, ["Khách"])
        self.assertEqual(uc.relations, [])
        self.assertEqual(uc.family, "UC-01")

    def test_parses_roles_and_generalization(self):
        inv = chk.parse_inventory(inventory(
            "| UC-01-0002 | Đăng nhập bằng Google | Khách; Google | gen → UC-01-0001 | FR-03 |"
        ))
        uc = inv.use_cases["UC-01-0002"]
        self.assertEqual(uc.actors, ["Khách", "Google"])
        self.assertEqual(uc.relations, [("gen", "UC-01-0001")])

    def test_parses_include_and_extend(self):
        inv = chk.parse_inventory(inventory(
            "| UC-01-0003 | Khai báo | Khách du lịch | inc → UC-05-0007 | FR-15 |\n"
            "| UC-01-0004 | Xem | Khách du lịch | ext → UC-05-0007 | FR-13 |"
        ))
        self.assertEqual(inv.use_cases["UC-01-0003"].relations, [("inc", "UC-05-0007")])
        self.assertEqual(inv.use_cases["UC-01-0004"].relations, [("ext", "UC-05-0007")])

    def test_actor_parenthetical_is_not_used_as_actor(self):
        inv = chk.parse_inventory(inventory(
            "| UC-01-0005 | Tạo nhóm | Khách du lịch (becomes TN) | | FR-42 |"
        ))
        self.assertEqual(inv.use_cases["UC-01-0005"].actors, ["Khách du lịch"])

    def test_unknown_role_name_is_reported(self):
        inv = chk.parse_inventory(inventory(
            "| UC-01-0006 | Đăng xuất | KDL | | FR-06 |"
        ))
        self.assertTrue(any("KDL" in p.message for p in inv.problems))


class DiagramChecksTest(unittest.TestCase):
    def setUp(self):
        self.inv = chk.parse_inventory(inventory(
            "| UC-01-0001 | Đăng ký tài khoản | Khách | | FR-01 |\n"
            "| UC-01-0002 | Đăng nhập | Khách | | FR-02 |"
        ))

    def page(self, cells):
        return chk.parse_diagram(diagram({"UC-01 — Tài khoản (UC-01-0001–UC-01-0002)": cells}))

    def test_clean_page_has_no_problems(self):
        d = self.page([
            boundary("b1"),
            uc_cell("u1", "UC-01-0001\nĐăng ký tài khoản", "b1"),
            uc_cell("u2", "UC-01-0002\nĐăng nhập", "b1"),
            actor_cell("a1"),
            edge("e1", "a1", "u1"),
            edge("e2", "a1", "u2"),
        ])
        problems = chk.check_family(self.inv, d, "UC-01")
        self.assertEqual([p.message for p in problems], [])

    def test_missing_use_case_shape_is_reported(self):
        d = self.page([
            boundary("b1"),
            uc_cell("u1", "UC-01-0001\nĐăng ký tài khoản", "b1"),
            actor_cell("a1"), edge("e1", "a1", "u1"),
        ])
        problems = chk.check_family(self.inv, d, "UC-01")
        self.assertTrue(any("UC-01-0002" in p.message and "missing" in p.message
                            for p in problems))

    def test_name_mismatch_is_reported(self):
        d = self.page([
            boundary("b1"),
            uc_cell("u1", "UC-01-0001\nĐăng ký sai", "b1"),
            uc_cell("u2", "UC-01-0002\nĐăng nhập", "b1"),
            actor_cell("a1"), edge("e1", "a1", "u1"), edge("e2", "a1", "u2"),
        ])
        problems = chk.check_family(self.inv, d, "UC-01")
        self.assertTrue(any("name" in p.message.lower() and "UC-01-0001" in p.message
                            for p in problems))

    def test_missing_actor_association_is_reported(self):
        d = self.page([
            boundary("b1"),
            uc_cell("u1", "UC-01-0001\nĐăng ký tài khoản", "b1"),
            uc_cell("u2", "UC-01-0002\nĐăng nhập", "b1"),
            actor_cell("a1"), edge("e1", "a1", "u1"),
        ])
        problems = chk.check_family(self.inv, d, "UC-01")
        self.assertTrue(any("association" in p.message.lower() and "Khách" in p.message
                            for p in problems))

    def test_use_case_outside_boundary_is_reported(self):
        d = self.page([
            boundary("b1"),
            uc_cell("u1", "UC-01-0001\nĐăng ký tài khoản", "1"),
            uc_cell("u2", "UC-01-0002\nĐăng nhập", "b1"),
            actor_cell("a1"), edge("e1", "a1", "u1"), edge("e2", "a1", "u2"),
        ])
        problems = chk.check_family(self.inv, d, "UC-01")
        self.assertTrue(any("outside" in p.message.lower() for p in problems))

    def test_wrong_boundary_title_is_reported(self):
        d = self.page([
            boundary("b1", "Ứng dụng lập lịch trình du lịch"),
            uc_cell("u1", "UC-01-0001\nĐăng ký tài khoản", "b1"),
            uc_cell("u2", "UC-01-0002\nĐăng nhập", "b1"),
            actor_cell("a1"), edge("e1", "a1", "u1"), edge("e2", "a1", "u2"),
        ])
        problems = chk.check_family(self.inv, d, "UC-01")
        self.assertTrue(any("HarmoTrek" in p.message for p in problems))

    def test_two_boundaries_is_reported(self):
        d = self.page([
            boundary("b1"), boundary("b2"),
            uc_cell("u1", "UC-01-0001\nĐăng ký tài khoản", "b1"),
            uc_cell("u2", "UC-01-0002\nĐăng nhập", "b2"),
            actor_cell("a1"), edge("e1", "a1", "u1"), edge("e2", "a1", "u2"),
        ])
        problems = chk.check_family(self.inv, d, "UC-01")
        self.assertTrue(any("boundar" in p.message.lower() and "one" in p.message.lower()
                            for p in problems))

    def test_actors_are_not_counted_as_boundaries(self):
        # The contract's actor style puts the label at the top, as a boundary does.
        d = self.page([
            boundary("b1"),
            uc_cell("u1", "UC-01-0001\nĐăng ký tài khoản", "b1"),
            uc_cell("u2", "UC-01-0002\nĐăng nhập", "b1"),
            actor_cell("a1"), edge("e1", "a1", "u1"), edge("e2", "a1", "u2"),
        ])
        self.assertEqual([p.message for p in chk.check_family(self.inv, d, "UC-01")], [])

    def test_include_direction_is_checked(self):
        inv = chk.parse_inventory(inventory(
            "| UC-01-0001 | Gửi | Khách | | FR-01 |\n"
            "| UC-01-0002 | Khai báo | Khách | inc → UC-01-0001 | FR-02 |"
        ))
        d = self.page([
            boundary("b1"),
            uc_cell("u1", "UC-01-0001\nGửi", "b1"),
            uc_cell("u2", "UC-01-0002\nKhai báo", "b1"),
            actor_cell("a1"), edge("e1", "a1", "u1"), edge("e2", "a1", "u2"),
            # reversed: base -> included is what the inventory says
            edge("e3", "u2", "u1", "«include»", "dashed=1;endArrow=open;endFill=0;"),
        ])
        self.assertEqual(chk.check_family(inv, d, "UC-01"), [])
        reversed_ = self.page([
            boundary("b1"),
            uc_cell("u1", "UC-01-0001\nGửi", "b1"),
            uc_cell("u2", "UC-01-0002\nKhai báo", "b1"),
            actor_cell("a1"), edge("e1", "a1", "u1"), edge("e2", "a1", "u2"),
            edge("e3", "u1", "u2", "«include»", "dashed=1;endArrow=open;endFill=0;"),
        ])
        problems = chk.check_family(inv, reversed_, "UC-01")
        self.assertTrue(any("include" in p.message.lower() for p in problems))

    def test_include_drawn_as_association_is_reported(self):
        inv = chk.parse_inventory(inventory(
            "| UC-01-0001 | Gửi | Khách | | FR-01 |\n"
            "| UC-01-0002 | Khai báo | Khách | inc → UC-01-0001 | FR-02 |"
        ))
        d = self.page([
            boundary("b1"),
            uc_cell("u1", "UC-01-0001\nGửi", "b1"),
            uc_cell("u2", "UC-01-0002\nKhai báo", "b1"),
            actor_cell("a1"), edge("e1", "a1", "u1"), edge("e2", "a1", "u2"),
            edge("e3", "u1", "u2", "", "endArrow=none;"),
        ])
        problems = chk.check_family(inv, d, "UC-01")
        self.assertTrue(any("include" in p.message.lower() for p in problems))

    def test_dashed_use_case_oval_is_reported(self):
        """Every use-case oval uses the one contract style, borrowed ones too."""
        d = self.page([
            boundary("b1"),
            uc_cell("u1", "UC-01-0001\nĐăng ký tài khoản", "b1"),
            uc_cell("u2", "UC-01-0002\nĐăng nhập", "b1").replace(
                "fillColor=#1ba1e2", "fillColor=#FFFFFF;dashed=1"),
            actor_cell("a1"), edge("e1", "a1", "u1"), edge("e2", "a1", "u2"),
        ])
        problems = chk.check_family(self.inv, d, "UC-01")
        self.assertTrue(any("dashed" in p.message.lower() or "style" in p.message.lower()
                            for p in problems))

    def _two_role_page(self, extra):
        return self.page([
            boundary("b1"),
            uc_cell("u1", "UC-01-0001\nTạo nhóm", "b1"),
            uc_cell("u2", "UC-01-0002\nLoại thành viên", "b1"),
            actor_cell("a1", "Khách du lịch"), actor_cell("a2", "Phó nhóm"),
            edge("e1", "a1", "u1"), edge("e2", "a2", "u2"),
        ] + extra)

    def _two_role_inventory(self):
        return chk.parse_inventory(inventory(
            "| UC-01-0001 | Tạo nhóm | Khách du lịch | | FR-01 |\n"
            "| UC-01-0002 | Loại thành viên | Phó nhóm | | FR-02 |"
        ))

    def test_actor_generalization_must_be_drawn(self):
        problems = chk.check_family(self._two_role_inventory(), self._two_role_page([]), "UC-01")
        self.assertTrue(any("Phó nhóm" in p.message and "Khách du lịch" in p.message
                            and "generalization" in p.message for p in problems), problems)

    def test_actor_generalization_child_to_parent_passes(self):
        page = self._two_role_page(
            [edge("g1", "a2", "a1", "", "endArrow=block;endFill=0;endSize=16;")])
        self.assertEqual(chk.check_family(self._two_role_inventory(), page, "UC-01"), [])

    def test_actor_generalization_in_wrong_direction_is_reported(self):
        page = self._two_role_page(
            [edge("g1", "a1", "a2", "", "endArrow=block;endFill=0;endSize=16;")])
        problems = chk.check_family(self._two_role_inventory(), page, "UC-01")
        self.assertTrue(any("generalization" in p.message for p in problems), problems)

    def test_actor_generalization_skips_absent_roles(self):
        # Trưởng nhóm generalizes straight to Khách du lịch when Phó nhóm is not shown.
        inv = chk.parse_inventory(inventory(
            "| UC-01-0001 | Theo dõi | Khách du lịch | | FR-01 |\n"
            "| UC-01-0002 | Kết thúc | Trưởng nhóm | | FR-02 |"
        ))
        page = self.page([
            boundary("b1"),
            uc_cell("u1", "UC-01-0001\nTheo dõi", "b1"),
            uc_cell("u2", "UC-01-0002\nKết thúc", "b1"),
            actor_cell("a1", "Khách du lịch"), actor_cell("a2", "Trưởng nhóm"),
            edge("e1", "a1", "u1"), edge("e2", "a2", "u2"),
            edge("g1", "a2", "a1", "", "endArrow=block;endFill=0;endSize=16;"),
        ])
        self.assertEqual(chk.check_family(inv, page, "UC-01"), [])

    def test_generalization_arrow_must_be_hollow_triangle(self):
        inv = chk.parse_inventory(inventory(
            "| UC-01-0001 | Đăng nhập | Khách | | FR-02 |\n"
            "| UC-01-0002 | Đăng nhập Google | Khách; Google | gen → UC-01-0001 | FR-03 |"
        ))
        ok = self.page([
            boundary("b1"),
            uc_cell("u1", "UC-01-0001\nĐăng nhập", "b1"),
            uc_cell("u2", "UC-01-0002\nĐăng nhập Google", "b1"),
            actor_cell("a1"), actor_cell("a2", "Google"),
            edge("e1", "a1", "u1"), edge("e2", "a1", "u2"), edge("e4", "a2", "u2"),
            edge("e3", "u2", "u1", "", "endArrow=block;endFill=0;endSize=16;"),
        ])
        self.assertEqual(chk.check_family(inv, ok, "UC-01"), [])
        bad = self.page([
            boundary("b1"),
            uc_cell("u1", "UC-01-0001\nĐăng nhập", "b1"),
            uc_cell("u2", "UC-01-0002\nĐăng nhập Google", "b1"),
            actor_cell("a1"), actor_cell("a2", "Google"),
            edge("e1", "a1", "u1"), edge("e2", "a1", "u2"), edge("e4", "a2", "u2"),
            edge("e3", "u2", "u1", "", "endArrow=open;endFill=0;"),
        ])
        problems = chk.check_family(inv, bad, "UC-01")
        self.assertTrue(any("generalization" in p.message.lower() for p in problems))


class ReportChecksTest(unittest.TestCase):
    def setUp(self):
        self.inv = chk.parse_inventory(inventory(
            "| UC-01-0001 | Đăng ký tài khoản | Khách | | FR-01, US-24 |"
        ))

    def test_table_with_twelve_rows_passes(self):
        tex = chk.parse_appendix(TWELVE_ROW_TABLE)
        problems = chk.check_report(self.inv, tex, "UC-01", {"US-24"})
        self.assertEqual([p.message for p in problems], [])

    def test_missing_use_case_table_is_reported(self):
        tex = chk.parse_appendix("")
        problems = chk.check_report(self.inv, tex, "UC-01", {"US-24"})
        self.assertTrue(any("UC-01-0001" in p.message and "missing" in p.message
                            for p in problems))

    def test_rows_out_of_order_are_reported(self):
        tex = chk.parse_appendix(shuffled_rows())
        problems = chk.check_report(self.inv, tex, "UC-01", {"US-24"})
        self.assertTrue(any("order" in p.message.lower() for p in problems))

    def test_unknown_user_story_is_reported(self):
        bad = TWELVE_ROW_TABLE.replace("US-24", "US-99")
        tex = chk.parse_appendix(bad)
        problems = chk.check_report(self.inv, tex, "UC-01", {"US-24"})
        self.assertTrue(any("US-99" in p.message for p in problems))

    def test_tabularx_table_is_parsed(self):
        tex = chk.parse_appendix(tabularx_table(standard_rows()))
        self.assertEqual(len(tex), 1)
        self.assertEqual(tex[0]["title"], "Đăng ký tài khoản")
        self.assertEqual(tex[0]["cells"].get("Use Case ID"), "UC-01-0001")
        problems = chk.check_report(self.inv, tex, "UC-01", {"US-24"})
        self.assertEqual([p.message for p in problems], [])

    def test_name_must_equal_subsubsection_title(self):
        bad = TWELVE_ROW_TABLE.replace("\\subsubsection{Đăng ký tài khoản}",
                                       "\\subsubsection{Đăng ký}")
        problems = chk.check_report(self.inv, chk.parse_appendix(bad), "UC-01", {"US-24"})
        self.assertTrue(any("name" in p.message.lower() for p in problems))


TWELVE_ROW_HEADERS = [
    "Use Case ID", "Use Case Name", "Related User Stories", "Description",
    "Actor", "Pre-Condition", "Trigger", "Basic Flow", "Alternative Flow",
    "Post-Condition", "Exception Flow", "Special Requirement",
]


def table(rows):
    body = "\n".join(f"\\textbf{{{k}}} & {v} \\\\" for k, v in rows)
    return textwrap.dedent(f"""\
        \\subsubsection{{Đăng ký tài khoản}}
        \\begin{{longtable}}{{|p{{3cm}}|p{{6cm}}|}}
        \\hline
        {body}
        \\hline
        \\end{{longtable}}
        """)


def standard_rows():
    return [
        ("Use Case ID", "UC-01-0001"),
        ("Use Case Name", "Đăng ký tài khoản"),
        ("Related User Stories", "US-24"),
        ("Description", "Khách tạo tài khoản mới."),
        ("Actor", "Khách"),
        ("Pre-Condition", "Khách chưa đăng nhập."),
        ("Trigger", "Khách chọn đăng ký."),
        ("Basic Flow", "Khách nhập thông tin. Hệ thống kiểm tra."),
        ("Alternative Flow", "Khách hủy."),
        ("Post-Condition", "Tài khoản được tạo."),
        ("Exception Flow", "Tại bước 1: email đã tồn tại."),
        ("Special Requirement", "FR-01"),
    ]


TWELVE_ROW_TABLE = table(standard_rows())


def tabularx_table(rows):
    """The real appendix writes each table as a tabularx inside a float."""
    body = "\n".join(f"    \\textbf{{{k}}} & {v} \\\\\n    \\hline" for k, v in rows)
    return textwrap.dedent(f"""\
        \\subsubsection{{Đăng ký tài khoản}}
        \\label{{subsubsec:uc-01-0001}}

        Một đoạn mô tả.

        \\begin{{table}}[H]
          \\centering
          \\small
          \\begin{{tabularx}}{{\\linewidth}}{{|P{{3.2cm}}|>{{\\raggedright\\arraybackslash}}X|}}
            \\hline
        {body}
          \\end{{tabularx}}
        \\end{{table}}
        \\FloatBarrier
        """)


def shuffled_rows():
    rows = standard_rows()
    rows[1], rows[7] = rows[7], rows[1]
    return table(rows)


if __name__ == "__main__":
    unittest.main()
