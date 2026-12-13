#!/usr/bin/env python3
"""Exercise the public Nginx path with a real Harness, LLM, worker, and kept plan."""

import argparse
import datetime
import json
import os
import re
import subprocess
import sys
import time
import urllib.error
import urllib.parse
import urllib.request
import uuid
from pathlib import Path

WORKSPACE = Path(__file__).resolve().parent.parent
TERMS_VERSION = "2026-12-01"


def compose(*args: str, capture: bool = False) -> str:
    result = subprocess.run(
        ["docker", "compose", *args], cwd=WORKSPACE, text=True,
        stdout=subprocess.PIPE if capture else None, check=False,
    )
    if result.returncode != 0:
        raise RuntimeError(f"docker compose {' '.join(args)} exited {result.returncode}")
    return result.stdout if capture else ""


def http(method: str, url: str, body=None, token: str | None = None, timeout: int = 240):
    headers = {"Accept": "application/json"}
    data = None
    if body is not None:
        data = json.dumps(body).encode()
        headers["Content-Type"] = "application/json"
    if token:
        headers["Authorization"] = f"Bearer {token}"
    request = urllib.request.Request(url, data=data, headers=headers, method=method)
    try:
        with urllib.request.urlopen(request, timeout=timeout) as response:
            return response.status, response.read().decode()
    except urllib.error.HTTPError as error:
        return error.code, error.read().decode()


def api(method: str, base: str, path: str, body=None, token: str | None = None, expected: int = 200):
    status, raw = http(method, base + path, body, token)
    try:
        payload = json.loads(raw) if raw else {}
    except json.JSONDecodeError as error:
        raise AssertionError(f"{method} {path}: HTTP {status}, non-JSON response {raw[:300]!r}") from error
    if status != expected or not payload.get("success", False):
        raise AssertionError(f"{method} {path}: expected HTTP {expected}, got {status}: {raw[:1000]}")
    return payload.get("data", {})


def wait_http(url: str, seconds: int = 120) -> None:
    deadline = time.monotonic() + seconds
    last = "no response"
    while time.monotonic() < deadline:
        try:
            status, _ = http("GET", url, timeout=5)
            if status == 200:
                return
            last = f"HTTP {status}"
        except (OSError, urllib.error.URLError) as error:
            last = str(error)
        time.sleep(1)
    raise AssertionError(f"{url} did not become ready: {last}")


def run_agent_input(text: str | None, answer: dict | None = None) -> dict:
    body = {
        "threadId": "full-stack-smoke", "runId": "",
        "messages": [{"id": f"user-{uuid.uuid4()}", "role": "user", "content": text}] if text else [],
        "tools": [], "context": [], "state": {}, "forwardedProps": {},
    }
    if answer:
        body["answer"] = answer
    return body


def ask(base: str, token: str, trip_id: str, text: str | None, answer: dict | None = None) -> tuple[str, list[dict]]:
    status, raw = http("POST", f"{base}/api/v1/trips/{trip_id}/system-requests", run_agent_input(text, answer), token)
    if status != 200:
        raise AssertionError(f"system request failed with HTTP {status}: {raw[:1000]}")
    events = []
    for line in raw.splitlines():
        if line.startswith("data:"):
            events.append(json.loads(line.removeprefix("data:").strip()))
    return summarize_events(events)


def summarize_events(events: list[dict]) -> tuple[str, list[dict]]:
    answers: dict[str, list[str]] = {}
    names: dict[str, str] = {}
    form_args: dict[str, list[str]] = {}
    plan_id = None
    terminal = None
    for event in events:
        kind = event.get("type")
        if kind == "TEXT_MESSAGE_CONTENT":
            answers.setdefault(event["messageId"], []).append(event.get("delta", ""))
        elif kind == "TOOL_CALL_START":
            names[event["toolCallId"]] = event.get("toolCallName", "")
        elif kind == "TOOL_CALL_ARGS" and names.get(event.get("toolCallId", "")) == "ask_user":
            form_args.setdefault(event["toolCallId"], []).append(event.get("delta", ""))
        elif kind == "TOOL_CALL_RESULT":
            call_id = event.get("toolCallId", "")
            if names.get(call_id) == "suggest_itinerary":
                content = event.get("content", "")
                try:
                    result = json.loads(content) if isinstance(content, str) else content
                    plans = result.get("plans") or []
                    plan_id = result.get("plan_id") or (plans[0].get("plan_id") if plans else None) or plan_id
                except (json.JSONDecodeError, AttributeError):
                    pass
        elif kind in ("RUN_FINISHED", "RUN_ERROR"):
            terminal = event
    if not terminal or terminal["type"] != "RUN_FINISHED":
        raise AssertionError(f"run did not complete: {terminal or events[-3:]}")
    answer = "\n".join("".join(parts) for parts in answers.values()).strip()
    form = None
    if form_args:
        call_id, parts = list(form_args.items())[-1]
        form = {"tool_call_id": call_id, "args": json.loads("".join(parts))}
    if not answer and not form:
        raise AssertionError("run completed without an assistant answer or a form")
    transcript = {
        "answer": answer or f"(form: {form['args'].get('kind', 'ask_user')})",
        "form": form,
        "tools": sorted(set(names.values())),
        "plan_id": plan_id,
        "event_count": len(events),
    }
    return answer, [transcript]


def mail_code(mailpit: str, email: str) -> str:
    deadline = time.monotonic() + 45
    while time.monotonic() < deadline:
        status, raw = http("GET", f"{mailpit}/api/v1/messages?limit=50", timeout=5)
        if status == 200:
            messages = json.loads(raw).get("messages", [])
            for message in messages:
                recipients = message.get("To", [])
                addresses = [entry.get("Address", "").lower() for entry in recipients]
                if email.lower() not in addresses:
                    continue
                detail_status, detail = http("GET", f"{mailpit}/api/v1/message/{message['ID']}", timeout=5)
                if detail_status == 200:
                    match = re.search(r"\b(\d{6})\b", json.loads(detail).get("Text", ""))
                    if match:
                        return match.group(1)
        time.sleep(1)
    raise AssertionError(f"Mailpit received no verification code for {email}")


def ensure_mailpit() -> bool:
    running = compose("ps", "--status", "running", "--services", capture=True).splitlines()
    if "mailpit" in running:
        return False
    # A stopped profile-scoped Mailpit may still point at a Compose network deleted by down.
    compose("up", "-d", "--force-recreate", "mailpit")
    return True


def print_run(label: str, question: str, summary: dict) -> None:
    print(f"\n{label}")
    print(f"  user: {question}")
    print(f"  assistant: {summary['answer']}")
    print(f"  tools: {', '.join(summary['tools']) or 'none'}; events: {summary['event_count']}")


def smoke(args) -> None:
    base = args.base_url.rstrip("/")
    started_mailpit = ensure_mailpit()
    try:
        wait_http(base + "/healthz")
        wait_http(args.mailpit_url + "/api/v1/messages?limit=1", 30)
        print(f"ok Nginx/API ready at {base}")

        status, raw = http("POST", base + "/internal/harness/runs/claim", {})
        if status != 404:
            raise AssertionError(f"Nginx exposed /internal/harness/*: expected 404, got {status}: {raw[:300]}")
        print("ok POST /internal/harness/runs/claim through Nginx -> 404")

        # Registration itself stays on the public API; only its disposable terms fixture uses DB access.
        compose("exec", "-T", "postgres", "psql", "--username", "postgres", "--dbname", "harmotrek",
                "--set", "ON_ERROR_STOP=1", "--command",
                f"INSERT INTO terms (version, content) VALUES ('{TERMS_VERSION}', 'Full-stack smoke terms') ON CONFLICT (version) DO NOTHING")
        email = os.getenv("SMOKE_TEST_EMAIL", f"s4-smoke-{uuid.uuid4().hex[:12]}@example.com")
        # Optional fixed disposable credentials let a follow-up browser check log in again.
        password = os.getenv("SMOKE_TEST_PASSWORD", f"S4t07!{uuid.uuid4().hex}")
        api("POST", base, "/api/v1/auth/register",
            {"email": email, "accepted_terms_version": TERMS_VERSION}, expected=202)
        code = mail_code(args.mailpit_url.rstrip("/"), email)
        auth = api("POST", base, "/api/v1/auth/register/verify", {
            "email": email, "code": code, "password": password, "password_confirmation": password,
        }, expected=201)
        token = auth["access_token"]
        trip = api("POST", base, "/api/v1/trips", {"name": "Full-stack smoke — Hoàn Kiếm"}, token, expected=201)
        trip_id = trip["id"]
        print(f"ok registered through Nginx and created trip {trip_id}")

        free_question = "Trả lời thật ngắn: thủ đô của Việt Nam là gì?"
        _, free_runs = ask(base, token, trip_id, free_question)
        print_run("FREE QUESTION (Nginx → Gin → sandboxed Harness → LLM)", free_question, free_runs[0])

        start_date = (datetime.date.today() + datetime.timedelta(days=7)).isoformat()
        planning_question = (
            f"Gợi ý phương án 2 ngày ở Hoàn Kiếm bắt đầu {start_date}, mỗi ngày 08:00 đến 20:00, "
            "ngân sách 1500000 VND. Bắt buộc dùng suggest_itinerary và trình bày kết quả từ solver."
        )
        _, planning_runs = ask(base, token, trip_id, planning_question)
        planning = planning_runs[0]
        print_run("PLANNING REQUEST (Nginx → Harness → Gin tool → worker → solver)", planning_question, planning)
        # Since plan-request ticket 07 the sender confirms tham số gợi ý first: accept the prefilled form.
        for _ in range(2):
            form = planning["form"]
            if planning["plan_id"] or not form:
                break
            questions = form["args"].get("questions", [])
            answers = {q["id"]: q["value"] for q in questions if not q.get("read_only") and q.get("value") is not None}
            for q in questions:
                if q.get("required") and q["id"] not in answers and q.get("type") == "date":
                    answers[q["id"]] = start_date
            _, planning_runs = ask(base, token, trip_id, None, {"tool_call_id": form["tool_call_id"], "answers": answers})
            planning = planning_runs[0]
            print_run(f"FORM ANSWER ({form['args'].get('kind', 'ask_user')}, {len(answers)} prefilled values)", "(xác nhận)", planning)
        plan_id = planning["plan_id"]
        if not plan_id:
            raise AssertionError("suggest_itinerary returned no plan_id in its AG-UI tool result")
        if "suggest_itinerary" not in planning["tools"]:
            raise AssertionError("planning run did not call suggest_itinerary")

        kept = api("POST", base, f"/api/v1/trips/{trip_id}/plans/{plan_id}/keep",
                   {"name": "Phương án smoke Compose"}, token)
        kept_list = api("GET", base, f"/api/v1/trips/{trip_id}/plans?kept=true", token=token)
        if not any(plan.get("id") == plan_id for plan in kept_list.get("plans", [])):
            raise AssertionError(f"kept plan {plan_id} is absent from the kept list")
        visits = sum(len(day.get("items", [])) for day in kept.get("days", []))
        if visits == 0:
            raise AssertionError("kept plan has no solver-produced visits")
        print(f"\nok kept plan {plan_id}: {visits} visits, {kept.get('total_cost_vnd')} VND; kept list verified")
        print("\nfull-stack smoke: all checks passed")
    finally:
        if started_mailpit:
            compose("stop", "mailpit")


def self_test() -> None:
    sample = [
        {"type": "TEXT_MESSAGE_START", "messageId": "m1", "role": "assistant"},
        {"type": "TEXT_MESSAGE_CONTENT", "messageId": "m1", "delta": "Hà Nội"},
        {"type": "TEXT_MESSAGE_END", "messageId": "m1"},
        {"type": "TOOL_CALL_START", "toolCallId": "t1", "toolCallName": "suggest_itinerary"},
        {"type": "TOOL_CALL_RESULT", "toolCallId": "t1", "content": '{"plan_id":"plan-1"}'},
        {"type": "RUN_FINISHED", "runId": "r1"},
    ]
    answer, runs = summarize_events(sample)
    assert answer == "Hà Nội"
    assert runs[0]["plan_id"] == "plan-1"
    assert runs[0]["tools"] == ["suggest_itinerary"]
    _, form_runs = summarize_events([
        {"type": "TOOL_CALL_START", "toolCallId": "f1", "toolCallName": "ask_user"},
        {"type": "TOOL_CALL_ARGS", "toolCallId": "f1", "delta": '{"kind":"plan_parameters",'},
        {"type": "TOOL_CALL_ARGS", "toolCallId": "f1", "delta": '"questions":[]}'},
        {"type": "RUN_FINISHED", "runId": "r2"},
    ])
    assert form_runs[0]["form"] == {"tool_call_id": "f1", "args": {"kind": "plan_parameters", "questions": []}}
    _, multi_runs = summarize_events([
        {"type": "TOOL_CALL_START", "toolCallId": "t2", "toolCallName": "suggest_itinerary"},
        {"type": "TOOL_CALL_RESULT", "toolCallId": "t2", "content": '{"plans":[{"plan_id":"plan-2"}]}'},
        {"type": "TEXT_MESSAGE_CONTENT", "messageId": "m2", "delta": "tìm được 1/1"},
        {"type": "RUN_FINISHED", "runId": "r3"},
    ])
    assert multi_runs[0]["plan_id"] == "plan-2"
    try:
        summarize_events([{"type": "RUN_ERROR", "message": "timeout"}])
    except AssertionError:
        pass
    else:
        raise AssertionError("RUN_ERROR must not pass as a completed run")
    print("full-stack smoke self-test: all checks passed")


def main() -> None:
    parser = argparse.ArgumentParser(description=__doc__)
    parser.add_argument("--base-url", default=os.getenv("SMOKE_BASE_URL", "http://127.0.0.1"))
    parser.add_argument("--mailpit-url", default=os.getenv("SMOKE_MAILPIT_URL", "http://127.0.0.1:8025"))
    parser.add_argument("--self-test", action="store_true")
    args = parser.parse_args()
    if args.self_test:
        self_test()
    else:
        smoke(args)


if __name__ == "__main__":
    try:
        main()
    except (AssertionError, RuntimeError, KeyError, urllib.error.URLError) as error:
        print(f"full-stack smoke: FAILED: {error}", file=sys.stderr)
        sys.exit(1)
