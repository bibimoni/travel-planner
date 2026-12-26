#!/usr/bin/env python3
"""Chat with the real agent (Pi + Gin's tools) as a member with the khai báo and sở thích of me.json.
Shows the thinking, the tool calls and their results. Run it through stack.sh, which says where the copy is.

  stack.sh chat                           chat; Enter on an empty line quits
  stack.sh chat "câu hỏi" ["câu hỏi"]     ask these and stop, forms are accepted as they are
  stack.sh chat --full                    do not shorten long prompts and results
"""
import datetime as dt
import importlib.util
import json
import os
import re
import subprocess
import sys
import threading
import time
import unicodedata
import uuid
from pathlib import Path

HERE = Path(__file__).resolve().parent
SMOKE = HERE.parents[2] / "tools/full-stack-smoke.py"
try:
    BASE, MAIL, HARNESS = (os.environ[name] for name in ("CHAT_WEB", "CHAT_MAIL", "CHAT_HARNESS"))
except KeyError:
    sys.exit("run it through: stack.sh chat")
ME = next(path for path in (HERE / "me.json", HERE / "me.example.json") if path.exists())
SHOWN = 1500
COLORS = {"PROMPT": 90, "THINKING": 35, "TOOL CALL": 36, "TOOL RESULT": 33, "ANSWER": 32, "ERROR": 31}

spec = importlib.util.spec_from_file_location("smoke", SMOKE)
smoke = importlib.util.module_from_spec(spec)
spec.loader.exec_module(smoke)

fold = lambda text: unicodedata.normalize("NFC", text).casefold()


class Member:
    def __init__(self):
        self.email, self.password = f"pi-{uuid.uuid4().hex[:8]}@example.com", f"Trip!1{uuid.uuid4().hex}"
        smoke.api("POST", BASE, "/api/v1/auth/register",
                  {"email": self.email, "accepted_terms_version": smoke.TERMS_VERSION}, expected=202)
        code = smoke.mail_code(MAIL, self.email)
        self.session = smoke.api("POST", BASE, "/api/v1/auth/register/verify", {
            "email": self.email, "code": code, "password": self.password, "password_confirmation": self.password}, expected=201)
        self.since = time.monotonic()

    def token(self):
        if time.monotonic() - self.since > 600:  # an access token lives 15 minutes
            self.session = smoke.api("POST", BASE, "/api/v1/auth/login", {"email": self.email, "password": self.password})
            self.since = time.monotonic()
        return self.session["access_token"]

    def __call__(self, method, path, body=None, expected=200):
        return smoke.api(method, BASE, "/api/v1" + path, body, self.token(), expected)


def set_up(member, me):
    places = member("GET", "/map/places")

    def ids(names):
        found = []
        for name in names:
            match = [p for p in places if fold(name) in fold(p["name"]) and not p.get("base")]
            if len(match) != 1:
                sys.exit(f"{ME.name}: {name!r} fits {len(match)} places, write one full name: {[p['name'] for p in match]}")
            found.append(match[0]["id"])
            print(f"  {name} → {match[0]['name']}")
        return found

    member("PUT", "/me/preferences", me["so_thich"])
    trip = member("POST", "/trips", {"name": me["destination"]}, 201)
    said = dict(me["khai_bao"])
    said["required_place_ids"], said["preferred_place_ids"] = ids(said.pop("must_visit", [])), ids(said.pop("prefer", []))
    member("PUT", f"/trips/{trip['id']}/requirements/me", {**said, "status": "confirmed"})
    return trip["id"]


def watch(full):
    """Prints the harness log from now on, one block per event."""
    now = dt.datetime.now(dt.timezone.utc).strftime("%Y-%m-%dT%H:%M:%SZ")
    log = subprocess.Popen(["docker", "logs", "-f", "--since", now, HARNESS], stdout=subprocess.PIPE,
                           stderr=subprocess.STDOUT, text=True, encoding="utf-8")

    def show(block):
        head = re.match(r"\[([A-Z ]+)\]", block)
        if not head or re.match(r"\[ERROR\] (Request|This operation was) aborted", block):  # Pi stops there because a form waits
            return
        text = block if full or head[1] in ("ANSWER", "THINKING") or len(block) <= SHOWN else \
            block[:SHOWN] + f"\n… ({len(block) - SHOWN} more characters, see them with --full)"
        print(f"\n\033[{COLORS.get(head[1], 0)}m{text}\033[0m", flush=True)

    def read():
        block = ""
        for line in log.stdout:
            if re.match(r"\[(PROMPT|THINKING|TOOL CALL|TOOL RESULT|ANSWER|ERROR)\]", line):
                show(block.strip())
                block = ""
            block += line
        show(block.strip())

    reader = threading.Thread(target=read, daemon=True)
    reader.start()

    def stop():
        time.sleep(1)
        log.terminate()
        reader.join(5)
    return stop


def ask(member, trip, text, answer, full):
    stop = watch(full)
    try:
        status, raw = smoke.http("POST", f"{BASE}/api/v1/trips/{trip}/system-requests",
                                 smoke.run_agent_input(text, answer), member.token())
    finally:
        stop()
    failed = [e for line in raw.splitlines() if line.startswith("data:") for e in [json.loads(line[5:])] if e.get("type") == "RUN_ERROR"]
    if status != 200 or failed:
        print(f"\n\033[31mHTTP {status}: {failed or raw[:500]}\033[0m")


def pending(member, trip):
    for entry in member("GET", f"/trips/{trip}/system-requests")["requests"]:
        waiting = (entry.get("result") or {}).get("pending_question")
        for call in entry.get("tool_calls") or []:
            if waiting and call["tool_call_id"] == waiting:
                return waiting, call["args"]
    return None


def fill(form, interactive):
    """The answers of a form: the values it came with, changed by lines like days=3."""
    tool_call, args = form
    questions = [q for q in args.get("questions", []) if not q.get("read_only")]
    print("\n\033[1m── The agent asks you to check ──\033[0m")
    if args.get("reason"):
        print(f"  Why: {args['reason']}")
    answers = {}
    for q in questions:
        value = q.get("value")
        if value is not None:
            answers[q["id"]] = value
        options = {o["value"]: o["label"] for o in q.get("options") or []}
        shown = [options.get(v, v) for v in value] if isinstance(value, list) else options.get(value, value) if isinstance(value, str) else value
        print(f"  {q['id']}: {q['prompt']} = {'(not answered)' if shown is None else shown}" + (f"   ({' / '.join(options)})" if 0 < len(options) <= 6 else ""))
    for key in ("warnings", "conflicts", "unapplied"):
        for notice in args.get(key) or []:
            print(f"  ! {notice.get('text', notice) if isinstance(notice, dict) else notice}")
    while interactive:
        line = input("Change something (days=3), or Enter to accept: ").strip()
        if not line:
            break
        name, _, value = line.partition("=")
        if name.strip() not in {q["id"] for q in questions} or not value:
            print("  write it as id=value, with an id from the list")
            continue
        try:
            answers[name.strip()] = json.loads(value)
        except ValueError:
            answers[name.strip()] = value.strip()
    return {"tool_call_id": tool_call, "answers": answers}


def main():
    full = "--full" in sys.argv
    asked = [a for a in sys.argv[1:] if a != "--full"]
    if subprocess.run(["docker", "inspect", HARNESS], capture_output=True).returncode:
        sys.exit("the test copy is not running; run: stack.sh up")
    print(f"Setting you up from {ME.name}…")
    member = Member()
    trip = set_up(member, json.loads(ME.read_text("utf-8")))
    print("Ready. Purple is the thinking, blue a tool call, yellow its result, green the answer.")
    queue = list(asked)
    while True:
        text = queue.pop(0) if queue else "" if asked else input("\nBạn: ").strip()
        if not text:
            return
        if asked:
            print(f"\nBạn: {text}")
        ask(member, trip, text, None, full)
        while form := pending(member, trip):
            ask(member, trip, None, fill(form, not asked), full)


try:
    main()
except (KeyboardInterrupt, EOFError):
    print()
