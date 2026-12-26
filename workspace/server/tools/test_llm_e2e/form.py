"""Answers an ask_user call in the terminal. The types and their rules are those of Gin (model/askuser.go)."""
import datetime as dt

YES, NO = {"y", "yes", "có", "co", "ok"}, {"n", "no", "không", "khong"}
HINTS = {"integer": "a whole number", "vnd": "an amount in đồng", "number": "a number", "date": "a day such as 2027-01-09",
         "time": "a time such as 08:30", "confirm": "yes or no", "choice": "its number",
         "multi_choice": "their numbers such as 1,3, or - for none"}


class Said(Exception):
    """The member wrote a message instead of filling the form; Gin then skips the form."""


def parse(question, line):
    """The value Gin takes for this line; ValueError says what to write instead."""
    kind, options, word = question["type"], question.get("options") or [], line.strip().casefold()

    def pick(text):
        text = text.strip().casefold()
        if text.isdigit() and 1 <= int(text) <= len(options):
            return options[int(text) - 1]["value"]
        for option in options:
            if text in (option["value"].casefold(), option["label"].casefold()):
                return option["value"]
        raise ValueError
    try:
        if kind == "choice":
            return options[0]["value"] if len(options) == 1 and word in YES else pick(line)
        if kind == "multi_choice":
            return [] if word == "-" else list(dict.fromkeys(pick(part) for part in line.split(",")))
        if kind == "confirm":
            if word not in YES | NO:
                raise ValueError
            return word in YES
        if kind == "date":
            return dt.datetime.strptime(line.strip(), "%d/%m/%Y" if "/" in line else "%Y-%m-%d").strftime("%Y-%m-%d")
        if kind == "time":
            return dt.datetime.strptime(line.strip(), "%H:%M").strftime("%H:%M")
        if kind in ("integer", "vnd", "number"):
            value = float(word.replace(",", ".")) if kind == "number" else int(word.replace(".", "").replace(",", ""))
            low, high = question.get("min"), question.get("max")
            if low is not None and value < low or high is not None and value > high:
                raise ValueError
            return value
        return line.strip()  # text, place
    except ValueError:
        limits = [f"{name} {question[key]:g}" for name, key in (("from", "min"), ("to", "max")) if question.get(key) is not None]
        raise ValueError(" ".join(["write", HINTS[kind], *limits])) from None


def shown(question, value):
    labels = {option["value"]: option["label"] for option in question.get("options") or []}
    if value is None:
        return "(not answered)"
    if isinstance(value, bool):
        return "yes" if value else "no"
    if isinstance(value, list):
        return ", ".join(labels.get(v, str(v)) for v in value) or "(none)"
    return labels.get(value, str(value)) if isinstance(value, str) else f"{value:,}".replace(",", ".") if question["type"] == "vnd" else str(value)


def read(prompt):
    line = input(prompt).strip()
    if line.startswith("/") and line[1:].strip():
        raise Said(line[1:].strip())
    return line


def ask_one(question, answers):
    """Asks until the answer fits; an empty line leaves the question as it was."""
    print(f"\n  {question['prompt']}")
    for number, option in enumerate(question.get("options") or [], 1):
        print(f"    {number}) {option['label']}")
    if len(question.get("options") or []) == 1 and question["type"] == "choice":
        print("    yes takes it; to refuse, write a message such as /Không, giữ lại địa điểm đó")
    while True:
        line = read("  > ")
        if not line:
            if not question.get("required") or question["id"] in answers:
                return
            print("  this one needs an answer, or write /message to say something else")
            continue
        try:
            answers[question["id"]] = parse(question, line)
            return
        except ValueError as problem:
            print(f"  {problem}")


def fill(args, interactive):
    """The answers of an ask_user call: the values it came with, and what the member changes."""
    questions = [q for q in args["questions"] if not q.get("read_only")]
    answers = {q["id"]: q["value"] for q in questions if q.get("value") is not None}
    missing = [q for q in questions if q.get("required") and q["id"] not in answers]
    print("\n\033[1m── The agent asks you ──\033[0m")
    if args.get("reason"):
        print(f"  Why: {args['reason']}")
    for key in ("warnings", "conflicts", "unapplied"):
        for notice in args.get(key) or []:
            print(f"  ! {notice['text']}")
    if not interactive:
        if missing:
            raise SystemExit("This form needs your answer; run the chat without a question: stack.sh chat")
        return answers
    for question in missing or (questions if len(questions) == 1 else []):
        ask_one(question, answers)
    while len(questions) > 1:
        print()
        for number, question in enumerate(questions, 1):
            print(f"  {number:2}. {question['prompt']}: {shown(question, answers.get(question['id']))}")
        line = read("Enter to send, a number to change that line, or /message to say something else: ")
        if not line:
            break
        if line.isdigit() and 1 <= int(line) <= len(questions):
            ask_one(questions[int(line) - 1], answers)
        else:
            print("  that is not a line of the list")
    return answers
