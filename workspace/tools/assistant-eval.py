#!/usr/bin/env python3
"""Real-LLM evaluation of how the assistant understands natural planning requests.

Each case is something a member might type, with no mention of tools or fields. The script sends
it through Nginx to the running stack, accepts any review form with its prefilled values (filling
only required fields the user truly never gave), and checks:

- the first `suggest_itinerary` check carries what the user said (days, dates, budget, places);
- the assistant never asks about something the user already said (e.g. an area name sent as a
  must-visit place, or the budget again);
- the run ends with a solver plan.

Usage: python3 tools/assistant-eval.py [--only N] [--repeat K]
Creates one disposable user and one trip per case (persistent rows, like the full-stack smoke).
"""
import argparse
import datetime
import importlib.util
import json
import os
import sys
import threading
import time
from concurrent.futures import ThreadPoolExecutor
import uuid
import zoneinfo
from pathlib import Path

_spec = importlib.util.spec_from_file_location("smoke", Path(__file__).with_name("full-stack-smoke.py"))
smoke = importlib.util.module_from_spec(_spec)
_spec.loader.exec_module(smoke)

TODAY = datetime.datetime.now(zoneinfo.ZoneInfo(os.getenv("EVAL_TZ", "Asia/Ho_Chi_Minh"))).date()
D7 = (TODAY + datetime.timedelta(days=7)).isoformat()
TOMORROW = (TODAY + datetime.timedelta(days=1)).isoformat()


def week_after(start) -> bool:
    if not isinstance(start, str):
        return False
    day = datetime.date.fromisoformat(start)
    return TODAY < day <= TODAY + datetime.timedelta(days=14)


def this_weekend(start) -> bool:
    if not isinstance(start, str):
        return False
    day = datetime.date.fromisoformat(start)
    return TODAY <= day <= TODAY + datetime.timedelta(days=7) and day.weekday() >= 5


CASES = [
    {"text": f"Gợi ý giúp mình lịch trình 2 ngày ở Hoàn Kiếm bắt đầu {D7}, ngân sách 1,5 triệu.",
     "expect": {"days": 2, "start_date": D7, "budget_vnd": 1_500_000, "must_visit": []}},
    {"text": "Cuối tuần này mình muốn đi dạo phố cổ 2 ngày, tầm 2 triệu thôi",
     "expect": {"days": 2, "budget_vnd": 2_000_000, "must_visit": [], "start_date": this_weekend}},
    {"text": f"Mình muốn đi 1 ngày vào {D7}, nhất định phải ghé Nhà tù Hỏa Lò với Tháp Rùa, khoảng 500 nghìn",
     "expect": {"days": 1, "start_date": D7, "budget_vnd": 500_000,
                "must_visit": lambda v: {"Nhà tù Hỏa Lò", "Tháp Rùa"} <= set(v or [])}},
    {"text": "Tuần sau đi chơi Hà Nội 3 ngày, ngân sách 3tr, cho mình 2 lựa chọn để so sánh nhé",
     "expect": {"days": 3, "budget_vnd": 3_000_000, "plan_count": 2, "must_visit": [], "start_date": week_after}},
    {"text": f"Đi 2 ngày từ {D7}, 1tr5, mình không thích bảo tàng lắm",
     "expect": {"days": 2, "start_date": D7, "budget_vnd": 1_500_000, "must_visit": []}},
    {"text": "ngày mai đi dạo một ngày, budget 800 nghìn",
     "expect": {"days": 1, "start_date": TOMORROW, "budget_vnd": 800_000, "must_visit": []}},
    {"text": "Gợi ý lịch trình đi", "expect": {"must_visit": []}},
    {"text": "Cho mình lịch trình 2 ngày ở Hoàn Kiếm", "expect": {"days": 2, "must_visit": []}},
]

FILL = {"date": D7, "integer": 2, "vnd": 1_500_000, "number": 2}


def fill(question):
    """A plausible answer for a required question Gin left empty."""
    options = [o.get("value", o) if isinstance(o, dict) else o for o in question.get("options") or []]
    kind = question.get("type")
    if kind == "multi_choice":
        return options[:1]
    if kind == "choice" and options:
        return options[0]
    return FILL.get(kind, "")


def stream(base: str, token: str, trip_id: str, text: str | None, answer: dict | None) -> list[dict]:
    status, raw = smoke.http("POST", f"{base}/api/v1/trips/{trip_id}/system-requests",
                             smoke.run_agent_input(text, answer), token)
    if status != 200:
        raise AssertionError(f"HTTP {status}: {raw[:400]}")
    return [json.loads(line[5:].strip()) for line in raw.splitlines() if line.startswith("data:")]


def calls(events: list[dict]) -> list[tuple[str, str, dict | str]]:
    names, args, results, order = {}, {}, {}, []
    for event in events:
        call_id = event.get("toolCallId", "")
        if event.get("type") == "TOOL_CALL_START":
            names[call_id] = event.get("toolCallName", "")
            order.append(call_id)
        elif event.get("type") == "TOOL_CALL_ARGS":
            args[call_id] = args.get(call_id, "") + event.get("delta", "")
        elif event.get("type") == "TOOL_CALL_RESULT":
            results[call_id] = event.get("content", "")
    out = []
    for call_id in order:
        try:
            parsed = json.loads(args.get(call_id) or "{}")
        except json.JSONDecodeError:
            parsed = args.get(call_id, "")
        out.append((call_id, names[call_id], parsed, results.get(call_id, "")))
    return out


def check_expect(first: dict, expect: dict) -> list[str]:
    problems = []
    for field, want in expect.items():
        got = first.get(field, [] if field == "must_visit" else None)
        ok = want(got) if callable(want) else (got or []) == want if field == "must_visit" else got == want
        if not ok:
            problems.append(f"{field}: got {got!r}")
    return problems


def run_case(base: str, token: str, case: dict) -> dict:
    trip = smoke.api("POST", base, "/api/v1/trips", {"name": f"Eval {uuid.uuid4().hex[:6]}"}, token, expected=201)
    text, answer, first, problems, asked, plan, transcript = case["text"], None, None, [], [], None, ""
    trace: list[str] = []
    for _turn in range(4):
        events = stream(base, token, trip["id"], text, answer)
        text, answer = None, None
        # Trace every run, the failed one included.
        trace += [f"{name} {json.dumps(args, ensure_ascii=False)[:220]} → {str(result)[:160]}" for _, name, args, result in calls(events)]
        terminal = next((e for e in reversed(events) if e.get("type") in ("RUN_FINISHED", "RUN_ERROR")), None)
        if not terminal or terminal["type"] != "RUN_FINISHED":
            problems.append(f"run did not finish: {terminal}")
            break
        transcript = "".join(e.get("delta", "") for e in events if e.get("type") == "TEXT_MESSAGE_CONTENT").strip()
        form = None
        for call_id, name, args, result in calls(events):
            if name == "suggest_itinerary" and isinstance(args, dict):
                if first is None and args.get("check") is True:
                    first = args
                try:
                    parsed = json.loads(result) if isinstance(result, str) and result else {}
                except json.JSONDecodeError:
                    parsed = {}
                plans = parsed.get("plans") or []
                plan = parsed.get("plan_id") or (plans[0].get("plan_id") if plans else None) or plan
                if isinstance(parsed.get("form"), dict):
                    # Gin asks its own review form under this id; the run pauses there.
                    form = (f"{call_id}-form", parsed["form"])
            if name == "ask_user" and isinstance(args, dict):
                form = (call_id, args)
        if plan:
            break
        if not form:
            problems.append(f"ended without a plan or form: {transcript[:200]!r}")
            break
        call_id, args = form
        answers = {}
        for q in args.get("questions", []):
            asked.append(f"{q.get('id')}: {q.get('prompt', '')[:70]}")
            if "Không tìm thấy" in q.get("prompt", "") or "Không tìm thấy" in args.get("reason", ""):
                problems.append(f"asked to fix a place the user never named as a place: {q.get('prompt')!r}")
            if q.get("read_only"):
                continue
            if q.get("value") is not None:
                answers[q["id"]] = q["value"]
            elif q.get("required"):
                answers[q["id"]] = fill(q)
        answer = {"tool_call_id": call_id, "answers": answers}
    if first is None:
        problems.append("never called suggest_itinerary")
    else:
        problems += check_expect(first, case["expect"])
    if not plan and not problems:
        problems.append("no plan")
    return {"text": case["text"], "first": first, "asked": asked, "plan": plan, "problems": problems, "trace": trace,
            "answer": transcript[:160]}


def main() -> None:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--base-url", default=os.getenv("SMOKE_BASE_URL", "http://127.0.0.1"))
    parser.add_argument("--mailpit-url", default=os.getenv("SMOKE_MAILPIT_URL", "http://127.0.0.1:8025"))
    parser.add_argument("--only", type=int, action="append")
    parser.add_argument("--repeat", type=int, default=1)
    # Keep at or below the Harness max_concurrent_runs, or extra runs wait in Gin's claim queue.
    parser.add_argument("--parallel", type=int, default=1)
    args = parser.parse_args()
    base = args.base_url.rstrip("/")
    smoke.compose("exec", "-T", "postgres", "psql", "--username", "postgres", "--dbname", "harmotrek", "--set",
                  "ON_ERROR_STOP=1", "--command",
                  f"INSERT INTO terms (version, content) VALUES ('{smoke.TERMS_VERSION}', 'Eval terms') ON CONFLICT (version) DO NOTHING")
    email, password = f"eval-{uuid.uuid4().hex[:10]}@example.com", f"Ev!{uuid.uuid4().hex}"
    smoke.api("POST", base, "/api/v1/auth/register", {"email": email, "accepted_terms_version": smoke.TERMS_VERSION}, expected=202)
    code = smoke.mail_code(args.mailpit_url.rstrip("/"), email)
    token = smoke.api("POST", base, "/api/v1/auth/register/verify", {
        "email": email, "code": code, "password": password, "password_confirmation": password}, expected=201)["access_token"]
    selected = [(i, c) for i, c in enumerate(CASES, 1) if not args.only or i in args.only]
    # Gin allows few logins per window, so cases share one token, renewed before it expires.
    session = {"token": token, "at": time.monotonic()}
    lock = threading.Lock()

    def fresh_token() -> str:
        with lock:
            if time.monotonic() - session["at"] > 600:
                session["token"] = smoke.api("POST", base, "/api/v1/auth/login",
                                             {"email": email, "password": password})["access_token"]
                session["at"] = time.monotonic()
            return session["token"]

    def evaluate(case: dict) -> dict:
        try:
            return run_case(base, fresh_token(), case)
        except (AssertionError, TypeError, ValueError, KeyError) as error:
            return {"text": case["text"], "problems": [str(error)], "first": None, "asked": [], "answer": ""}

    jobs = [(index, case) for _ in range(args.repeat) for index, case in selected]
    with ThreadPoolExecutor(max_workers=args.parallel) as pool:
        results = list(pool.map(lambda job: evaluate(job[1]), jobs))
    passed, total = 0, len(jobs)
    for (index, case), result in zip(jobs, results):
        ok = not result["problems"]
        passed += ok
        print(f"\n[{'PASS' if ok else 'FAIL'}] {index}. {case['text']}")
        first = {k: v for k, v in (result["first"] or {}).items() if k not in ("check",)}
        print(f"   extracted: {json.dumps(first, ensure_ascii=False)}")
        for line in result["asked"]:
            print(f"   form: {line}")
        for problem in result["problems"]:
            print(f"   ✗ {problem}")
        if not ok:
            for line in result.get("trace", []):
                print(f"   · {line}")
        if ok:
            print(f"   answer: {result['answer']!r}")
    print(f"\nassistant eval: {passed}/{total} passed (today {TODAY})")
    sys.exit(0 if passed == total else 1)


if __name__ == "__main__":
    main()
