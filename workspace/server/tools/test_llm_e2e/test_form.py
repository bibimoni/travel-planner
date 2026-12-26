"""python3 -m unittest discover -s server/tools/test_llm_e2e"""
import contextlib
import io
import unittest
from unittest import mock

import form

DROP = {"id": "relax", "prompt": "Bỏ bảo tàng?", "type": "choice", "required": True,
        "options": [{"value": "museum", "label": "Bỏ bảo tàng"}]}
WAYS = {"id": "ways", "prompt": "Cách đi", "type": "multi_choice",
        "options": [{"value": "walk", "label": "đi bộ"}, {"value": "car", "label": "ô tô"}], "value": ["walk"]}
DAYS = {"id": "days", "prompt": "Số ngày", "type": "integer", "min": 1, "max": 7, "value": 2}


def fill(questions, *lines, interactive=True):
    with mock.patch("builtins.input", side_effect=lines), contextlib.redirect_stdout(io.StringIO()):
        return form.fill({"questions": questions}, interactive)


class FormTest(unittest.TestCase):
    def test_each_type_gives_what_gin_takes(self):
        for kind, line, value in [("integer", "3", 3), ("vnd", "3.000.000", 3000000), ("number", "1,5", 1.5),
                                  ("date", "09/01/2027", "2027-01-09"), ("time", "8:30", "08:30"), ("confirm", "có", True),
                                  ("confirm", "no", False), ("text", " a ", "a"), ("place", "Hồ Gươm", "Hồ Gươm")]:
            self.assertEqual(form.parse({"type": kind}, line), value)
        self.assertEqual(form.parse(WAYS, "2,đi bộ"), ["car", "walk"])
        self.assertEqual(form.parse(WAYS, "-"), [])

    def test_a_wrong_answer_is_refused(self):
        for question, line in [(DAYS, "9"), (DAYS, "yes"), (WAYS, "3"), (DROP, "no"), ({"type": "date"}, "mai"), ({"type": "confirm"}, "x")]:
            with self.assertRaises(ValueError):
                form.parse(question, line)

    def test_yes_takes_the_only_option(self):
        self.assertEqual(fill([DROP], "", "hm", "yes"), {"relax": "museum"})

    def test_values_are_kept_unless_changed(self):
        self.assertEqual(fill([DAYS, WAYS], "1", "3", ""), {"days": 3, "ways": ["walk"]})

    def test_a_message_replaces_the_form(self):
        with self.assertRaises(form.Said) as said:
            fill([DROP], "/Không, giữ lại")
        self.assertEqual(str(said.exception), "Không, giữ lại")

    def test_nobody_answers_a_required_question_for_the_member(self):
        with self.assertRaises(SystemExit):
            fill([DROP], interactive=False)


if __name__ == "__main__":
    unittest.main()
