#!/usr/bin/env python3
"""One 14-day trip over three cities on the real stack, through Nginx, as four members, from sign-up to the end.

    tools/final-trip.py [--keep] [--record benchmarks/final-trip/README.md]

Real: API, Postgres with the seeded places and roads, Redis, Synapse, the Harness and the Rust worker, on the isolated
stack of tools/e2e-stack.sh (project harmotrek-trip). Faked, by this script: the language model, TomTom and Open-Meteo.
The one thing done outside HTTP: after chốt the stored dates go back seven days, so that the trip is on its day 3.
At the end every plan goes to the worker's independent checker (cargo), and the stack is removed unless --keep.
A lịch trình changed by hand may break a rule the app warned about (RULE below); every other one must pass.
On any failure the docker events, container states and the logs of nginx, api, worker and harness stay in --work.
"""

import argparse
import datetime as dt
import importlib.util
import json
import os
import re
import subprocess
import sys
import tempfile
import threading
import time
import uuid
from http.server import BaseHTTPRequestHandler, ThreadingHTTPServer
from pathlib import Path
from urllib.parse import quote

WORKSPACE = Path(__file__).resolve().parent.parent
spec = importlib.util.spec_from_file_location("smoke", WORKSPACE / "tools" / "full-stack-smoke.py")
smoke = importlib.util.module_from_spec(spec)
spec.loader.exec_module(smoke)

ZONE = dt.timezone(dt.timedelta(hours=7))
FAKE_PORT = int(os.getenv("E2E_FAKE_PORT", "18390"))
ENV = {
    "E2E_PROJECT": os.getenv("E2E_PROJECT", "harmotrek-trip"),
    "E2E_SUBNET": os.getenv("E2E_SUBNET", "172.30"),
    "E2E_HTTP_PORT": os.getenv("E2E_HTTP_PORT", "18180"),
    "E2E_MAIL_PORT": os.getenv("E2E_MAIL_PORT", "18125"),
    "E2E_OVERRIDE": str(WORKSPACE / "compose.trip.yaml"),
    "E2E_FAKE_URL": f"http://host.docker.internal:{FAKE_PORT}",
}
BASE = f"http://127.0.0.1:{ENV['E2E_HTTP_PORT']}"
MAIL = f"http://127.0.0.1:{ENV['E2E_MAIL_PORT']}"
SHIFT_DAYS = 7
WAIT_MINUTES = 15  # a wait for the opening from this long on is listed in the record
LEAVES = "phải rời khách sạn lúc"
TIRED = re.compile(r"Ngày (\d+) quá sức với (\d+) người")
RULE = ("A `travel-*` lịch trình (a chặng changed by hand) may break a rule only if the app warned about it: F3 of a "
        f"day's first stop (arrive before the day starts) with \"{LEAVES}\", F7 with \"quá sức\" for as many members. "
        "A \"quá sức\" warning without F7 fails too. Every other lịch trình must pass without exception.")
BUDGET_VND = 80_000_000


def say(text: str) -> None:
    print(f"[{dt.datetime.now(ZONE):%H:%M:%S}] {text}", flush=True)


def stack(*args: str, capture: bool = False, stdin: str | None = None) -> str:
    result = subprocess.run([str(WORKSPACE / "tools" / "e2e-stack.sh"), *args], env={**os.environ, **ENV}, text=True,
                            input=stdin, stdout=subprocess.PIPE if capture else None, check=False)
    if result.returncode != 0:
        raise AssertionError(f"e2e-stack {' '.join(args)} exited {result.returncode}")
    return result.stdout or ""


def sql(statement: str) -> str:
    return stack("exec", "-T", "postgres", "psql", "-U", "postgres", "-d", "harmotrek", "-qAt", "-v", "ON_ERROR_STOP=1",
                 capture=True, stdin=statement).strip()


def rows(query: str) -> list[dict]:
    return json.loads(sql(f"SELECT coalesce(json_agg(q), '[]') FROM ({query}) q;"))


# ── Fakes: the model, TomTom and Open-Meteo ──────────────────────────────────

class Fakes:
    tool: tuple[str, dict] | None = None  # the tool the fake model calls next
    storm = False
    slow = False
    calls = {"llm": 0, "traffic": 0, "weather": 0}


class Handler(BaseHTTPRequestHandler):
    def log_message(self, *_):
        pass

    def send(self, body: bytes, kind: str = "application/json", status: int = 200) -> None:
        self.send_response(status)
        self.send_header("Content-Type", kind)
        self.send_header("Content-Length", str(len(body)))
        self.end_headers()
        self.wfile.write(body)

    def do_GET(self):
        if self.path.startswith("/routing/1/calculateRoute/"):
            Fakes.calls["traffic"] += 1
            # A slow road takes 90 minutes, whatever the chặng; a free one is over in a minute.
            seconds = 5400 if Fakes.slow else 60
            return self.send(json.dumps({"routes": [{"summary": {"travelTimeInSeconds": seconds}}]}).encode())
        if self.path.startswith("/v1/forecast"):
            Fakes.calls["weather"] += 1
            midnight = dt.datetime.now(ZONE).replace(hour=0, minute=0, second=0, microsecond=0)
            times = [int((midnight + dt.timedelta(hours=h)).timestamp()) for h in range(1, 49)]
            value = lambda storm, calm: [storm if Fakes.storm else calm] * len(times)
            return self.send(json.dumps({"hourly": {"time": times, "precipitation": value(12.0, 0.0),
                                                    "precipitation_probability": value(95, 5),
                                                    "wind_gusts_10m": value(75.0, 8.0),
                                                    "weather_code": value(95, 1)}}).encode())
        self.send(b"{}", status=404)

    def do_POST(self):
        request = json.loads(self.rfile.read(int(self.headers.get("Content-Length", 0))))
        if not self.path.endswith("/chat/completions"):
            return self.send(b"{}", status=404)
        Fakes.calls["llm"] += 1
        # The Harness sends the history as one user message, so a last message from a tool is this run's own result.
        if request["messages"][-1]["role"] == "tool" or Fakes.tool is None:
            delta, finish = {"role": "assistant", "content": "Đã xong."}, "stop"
        else:
            name, args = Fakes.tool
            delta = {"role": "assistant", "tool_calls": [{"index": 0, "id": f"call_{uuid.uuid4().hex[:12]}",
                                                          "type": "function",
                                                          "function": {"name": name, "arguments": json.dumps(args)}}]}
            finish = "tool_calls"
        head = {"id": "fake", "object": "chat.completion.chunk", "created": int(time.time()), "model": request["model"]}
        chunks = [{**head, "choices": [{"index": 0, "delta": delta, "finish_reason": None}]},
                  {**head, "choices": [{"index": 0, "delta": {}, "finish_reason": finish}],
                   "usage": {"prompt_tokens": 100, "completion_tokens": 20, "total_tokens": 120}}]
        body = "".join(f"data: {json.dumps(chunk)}\n\n" for chunk in chunks) + "data: [DONE]\n\n"
        self.send(body.encode(), "text/event-stream")


# ── HTTP as a member ─────────────────────────────────────────────────────────

class Member:
    def __init__(self, name: str):
        self.name = name
        self.email = f"trip-{name.lower()}-{uuid.uuid4().hex[:8]}@example.com"
        password = f"Trip!{uuid.uuid4().hex}"
        smoke.api("POST", BASE, "/api/v1/auth/register",
                  {"email": self.email, "accepted_terms_version": smoke.TERMS_VERSION}, expected=202)
        code = smoke.mail_code(MAIL, self.email)
        self.auth = smoke.api("POST", BASE, "/api/v1/auth/register/verify", {
            "email": self.email, "code": code, "password": password, "password_confirmation": password,
        }, expected=201)
        self.password = password

    def __call__(self, method: str, path: str, body=None, expected: int = 200):
        # Access tokens live 15 minutes, longer than a run.
        return smoke.api(method, BASE, "/api/v1" + path, body, self.auth["access_token"], expected)

    def ask(self, trip_id: str, text: str | None, answer: dict | None = None) -> list[dict]:
        """One yêu cầu hệ thống, to its end: its events."""
        status, raw = smoke.http("POST", f"{BASE}/api/v1/trips/{trip_id}/system-requests",
                                 smoke.run_agent_input(text, answer), self.auth["access_token"])
        if status != 200:
            raise AssertionError(f"system request: HTTP {status}: {raw[:500]}")
        events = [json.loads(line[5:]) for line in raw.splitlines() if line.startswith("data:")]
        if not events or events[-1].get("type") != "RUN_FINISHED":
            raise AssertionError(f"the run did not finish: {events[-2:]}")
        return events

    def form(self, trip_id: str) -> dict:
        """The form Gin put in front of this member, as the web app reads it."""
        entries = self("GET", f"/trips/{trip_id}/system-requests")["requests"]
        for entry in entries:
            pending = (entry.get("result") or {}).get("pending_question")
            for call in entry.get("tool_calls") or []:
                if pending and call["tool_call_id"] == pending:
                    return {"tool_call_id": pending, "args": call["args"]}
        raise AssertionError(f"no pending form: {json.dumps(entries[:2], ensure_ascii=False)[:1500]}")


def tool_result(events: list[dict], name: str) -> dict:
    names = {e["toolCallId"]: e.get("toolCallName") for e in events if e.get("type") == "TOOL_CALL_START"}
    for event in events:
        if event.get("type") == "TOOL_CALL_RESULT" and names.get(event["toolCallId"]) == name:
            return json.loads(event["content"])
    raise AssertionError(f"no result of {name} in {[e.get('type') for e in events]}: {events[-2:]}")


def find_place(member: Member, trip_id: str, query: str, destination: str) -> dict:
    Fakes.tool = ("search_places", {"q": query, "destination": destination})
    events = member.ask(trip_id, f"Tìm {query} ở {destination}")
    found = tool_result(events, "search_places")
    if not found.get("places"):
        raise AssertionError(f"no place for {query} in {destination}: {found}")
    return found["places"][0]


def wait_for(what: str, probe, seconds: int = 90):
    deadline = time.monotonic() + seconds
    while True:
        value = probe()
        if value:
            return value
        if time.monotonic() > deadline:
            raise AssertionError(f"timed out waiting for {what}")
        time.sleep(2)


# ── Matrix: the nhóm votes in its hội thoại ──────────────────────────────────

class Chat:
    def __init__(self, member: Member, trip_id: str):
        login = member("POST", "/matrix/login-token", expected=200)["token"]
        session = self.call("POST", "/login", {"type": "org.matrix.login.jwt", "token": login}, None)
        self.token = session["access_token"]
        self.room = member("POST", f"/trips/{trip_id}/matrix/join")["room_id"]

    @staticmethod
    def call(method: str, path: str, body, token: str | None) -> dict:
        status, raw = smoke.http(method, f"{BASE}/_matrix/client/v3{path}", body, token)
        if status != 200:
            raise AssertionError(f"matrix {method} {path}: HTTP {status}: {raw[:300]}")
        return json.loads(raw)

    def send(self, kind: str, content: dict) -> str:
        return self.call("PUT", f"/rooms/{quote(self.room)}/send/{kind}/{uuid.uuid4().hex}", content, self.token)["event_id"]

    def messages(self) -> list[dict]:
        return self.call("GET", f"/rooms/{quote(self.room)}/messages?dir=b&limit=100", None, self.token)["chunk"]


def vote(chats: list[Chat], question: str, answers: list[str]) -> int:
    """A Matrix bình chọn (MSC3381), as the web app sends it. Returns the index that won."""
    text = "org.matrix.msc1767.text"
    poll = chats[0].send("org.matrix.msc3381.poll.start", {
        "org.matrix.msc3381.poll.start": {
            "question": {text: question}, "kind": "org.matrix.msc3381.poll.disclosed", "max_selections": 1,
            "answers": [{"id": str(i), text: answer} for i, answer in enumerate(answers)]},
        text: question})
    for number, chat in enumerate(chats):
        choice = str(0 if number < len(chats) - 1 else len(answers) - 1)
        chat.send("org.matrix.msc3381.poll.response", {
            "m.relates_to": {"rel_type": "m.reference", "event_id": poll},
            "org.matrix.msc3381.poll.response": {"answers": [choice]}})
    tally: dict[str, int] = {}
    for event in chats[0].messages():
        if event.get("type") == "org.matrix.msc3381.poll.response":
            if event["content"]["m.relates_to"]["event_id"] == poll:
                picked = event["content"]["org.matrix.msc3381.poll.response"]["answers"][0]
                tally[picked] = tally.get(picked, 0) + 1
    if sum(tally.values()) != len(chats):
        raise AssertionError(f"the room holds {tally} of {len(chats)} votes")
    say(f"poll {question!r}: {tally}")
    return int(max(tally, key=tally.get))


# ── The stored lịch trình, for the record and the checker ────────────────────

def stored(plan_id: str) -> dict:
    """day -> (stops, way back) exactly as stored, the minutes unrounded."""
    items = rows(f"""SELECT i.day_no, i.seq_no, i.place_id, p.name, extract(epoch FROM i.arrive_at) AS arrive,
        extract(epoch FROM i.depart_at) AS depart, i.travel_mode, i.travel_minutes, i.travel_km, i.fare_low, i.fare_high
        FROM itinerary_items i JOIN places p USING (place_id) WHERE i.itinerary_id = '{plan_id}' ORDER BY 1, 2""")
    returns = rows(f"""SELECT day_no, base_place_id, travel_mode, travel_minutes, travel_km, fare_low, fare_high
        FROM itinerary_returns WHERE itinerary_id = '{plan_id}'""")
    days: dict[int, dict] = {}
    for item in items:
        days.setdefault(item["day_no"], {"items": [], "back": None})["items"].append(item)
    for row in returns:
        days.setdefault(row["day_no"], {"items": [], "back": None})["back"] = row
    return days


def solves() -> list[dict]:
    return rows("""SELECT p.itinerary_id AS id, p.input_snapshot AS instance, p.solve_output AS output,
        extract(epoch FROM p.solve_finished_at - i.created_at) AS seconds
        FROM itinerary_plans p JOIN itineraries i USING (itinerary_id)
        WHERE jsonb_typeof(p.input_snapshot) = 'object' ORDER BY i.created_at""")


def as_output(solve: dict, version: dict, first_day: dt.date) -> tuple[dict, bool]:
    """The days of a stored lịch trình that lie in one solve's stay, as that solve's output. True when a day differs."""
    instance, output = solve["instance"], json.loads(json.dumps(solve["output"]))
    start = dt.date.fromisoformat(instance["provenance"]["start_date"])
    midnight = dt.datetime.combine(start, dt.time(), ZONE).timestamp()
    durations = {place["id"]: place["duration"] for place in instance["places"]}
    changed = False
    for index, day in enumerate(output["plans"][0]["days"]):
        stored_day = version.get((start - first_day).days + day["day"], {"items": [], "back": None})
        solved = [v["place_id"] for v in day["visits"]]
        now = [item["place_id"] for item in stored_day["items"]]
        before, visits, leaves = day["visits"], [], None
        a_d = instance["config"]["day_start_abs"][index]
        for item in stored_day["items"]:
            arrive = (item["arrive"] - midnight) / 60
            depart = (item["depart"] - midnight) / 60
            # A stored time is whole seconds: put back the exact value it was rounded from, when within one second.
            if leaves is not None and abs(arrive - (leaves + item["travel_minutes"])) <= 1 / 60:
                arrive = leaves + item["travel_minutes"]
            was = next((v for v in before if v["place_id"] == item["place_id"]), None)
            if was and abs(was["depart"] - depart) <= 1 / 60:
                arrive, start_at, depart = was["arrive"], was["start"], was["depart"]
            else:
                duration = durations.get(item["place_id"], 0)
                start_at = depart - duration
                if abs(start_at - arrive) <= 1 / 60:
                    start_at = arrive
                depart = start_at + duration
            visits.append({"place_id": item["place_id"], "arrive": arrive, "start": start_at, "depart": depart,
                           "offset": start_at - a_d, "travel": {"mode": item["travel_mode"]}})
            leaves = depart
        back = stored_day["back"]
        if solved != now or any(v["travel"].get("mode") != i["travel_mode"] or abs(v["depart"] - n["depart"]) > 1 / 60
                                for v, i, n in zip(before, stored_day["items"], visits)):
            changed = True
        day["visits"] = visits
        if back:
            day["return_travel"] = {"mode": back["travel_mode"]}
    return output, changed


def check(out: Path, pairs: dict[str, dict]) -> dict[str, list[str]]:
    # A folder of its own: the checker judges every file in it.
    judged = Path(tempfile.mkdtemp(prefix="plans-", dir=out))
    for name, pair in pairs.items():
        (judged / f"{name}.json").write_text(json.dumps(pair))
    env = {**os.environ, "HARMOTREK_CHECK_DIR": str(judged)}
    run = subprocess.run(["cargo", "test", "--release", "-j", "4", "--test", "checker", "--", "--ignored", "--nocapture",
                          "recorded_plans"], cwd=WORKSPACE / "worker", env=env, text=True, stdout=subprocess.PIPE, check=True)
    found: dict[str, list[str]] = {}
    for line in run.stdout.splitlines():
        if line.startswith("CHECKED "):
            found.setdefault(line.split()[1], [])
        elif line.startswith("VIOLATION "):
            _, name, rest = line.split(" ", 2)
            found.setdefault(name, []).append(rest)
    if set(found) != set(pairs):
        raise AssertionError(f"the checker judged {len(found)} of {len(pairs)} files")
    return found


def judge(found: list[str], first_stops: dict[int, str], warnings: list[str]) -> list[str]:
    """What is wrong with a lịch trình changed by hand (RULE). first_stops is per trip day of the stay, and `day` in a
    violation is already a trip day."""
    leaves = {int(m[1]) for w in warnings if (m := re.match(rf"Ngày (\d+) {LEAVES}", w))}
    tired = {int(m[1]): int(m[2]) for w in warnings if (m := TIRED.match(w))}
    wrong, over = [], {}
    for violation in found:
        early = re.match(r"F3 (\S+) day (\d+): arrive \S+ < earliest", violation)
        energy = re.match(r"F7 member (\S+) day (\d+): ", violation)
        if early and int(early[2]) in leaves and first_stops.get(int(early[2])) == early[1]:
            continue
        if energy and int(energy[2]) in tired:
            over.setdefault(int(energy[2]), set()).add(energy[1])
            continue
        wrong.append(violation)
    for day, members in tired.items():
        if day in first_stops and len(over.get(day, ())) != members:
            wrong.append(f"the app warns of {members} too tired on day {day}, the checker finds {len(over.get(day, ()))}")
    return wrong


assert judge(["F3 a day 4: arrive 1 < earliest 2", "F7 member m day 4: return leg"], {4: "a"},
             [f"Ngày 4 {LEAVES} 07:50", "Ngày 4 quá sức với 1 người trong nhóm"]) == []
assert len(judge(["F3 b day 4: arrive 1 < earliest 2", "F7 member m day 4: x"], {4: "a"}, [])) == 2
assert judge([], {4: "a"}, ["Ngày 4 quá sức với 1 người trong nhóm"])


def waits(solve: dict, first_day: dt.date) -> list[str]:
    """The long waits for an opening, which a stored lịch trình shows as part of the visit."""
    start = dt.date.fromisoformat(solve["instance"]["provenance"]["start_date"])
    names = {place["id"]: place["name"] for place in solve["instance"]["places"]}
    of_day = lambda minutes: f"{int(minutes % 1440 // 60):02}:{int(minutes % 60):02}"
    return [f"- day {(start - first_day).days + day['day']}: {names[v['place_id']]} arrive {of_day(v['arrive'])}, "
            f"visit {of_day(v['start'])}-{of_day(v['depart'])}"
            for day in solve["output"]["plans"][0]["days"] for v in day["visits"] if v["start"] - v["arrive"] >= WAIT_MINUTES]


# ── The record ───────────────────────────────────────────────────────────────

def clock(epoch: float) -> str:
    return dt.datetime.fromtimestamp(epoch, ZONE).strftime("%H:%M")


def itinerary_table(version: dict, first_day: dt.date, stays: list[tuple[str, int, int]], rest_days: set[int]) -> list[str]:
    lines = []
    for city, first, last in stays:
        for day in range(first, last + 1):
            date = first_day + dt.timedelta(days=day - 1)
            stops = version.get(day, {"items": []})["items"]
            text = " → ".join(f"{s['name']} {clock(s['arrive'])}-{clock(s['depart'])} ({s['travel_mode']})" for s in stops)
            lines.append(f"| {day} | {date:%d/%m} | {city}{' (nghỉ)' if day in rest_days else ''} | {text or '—'} |")
    return lines


def travel_by_way(version: dict) -> str:
    ways: dict[str, list[float]] = {}
    for day in version.values():
        for leg in [*day["items"], day["back"]]:
            if leg and leg.get("travel_mode"):
                total = ways.setdefault(leg["travel_mode"], [0, 0, 0, 0, 0])
                for i, value in enumerate([1, leg["travel_minutes"], leg["travel_km"], leg["fare_low"] or 0, leg["fare_high"] or 0]):
                    total[i] += value
    return "; ".join(f"{way}: {n:.0f} chặng, {minutes:.0f} min, {km:.1f} km, {low:,.0f}-{high:,.0f} đ"
                     for way, (n, minutes, km, low, high) in sorted(ways.items()))


# ── The trip ─────────────────────────────────────────────────────────────────

def play(out: Path) -> tuple[str, dict[str, list[str]]]:
    record: dict = {"changes": [], "versions": []}
    today = dt.datetime.now(ZONE).date()
    start = today + dt.timedelta(days=SHIFT_DAYS - 2)
    day = lambda n: (start + dt.timedelta(days=n - 1)).isoformat()

    say("four accounts, a chuyến đi and its invite link")
    members = [Member(name) for name in ("An", "Binh", "Chi", "Dung")]
    leader = members[0]
    for member, name in zip(members, ("An", "Bình", "Chi", "Dũng")):
        member("PATCH", "/me", {"display_name": name})
    trip_id = leader("POST", "/trips", {"name": "Ba thành phố"}, expected=201)["id"]
    token = leader("POST", f"/trips/{trip_id}/invite-link", expected=201)["token"]
    for member in members[1:]:
        member("POST", f"/invitations/by-token/{token}/accept")

    say("khai báo of all four")
    destinations = {d["name"]: d for d in leader("GET", "/destinations")}
    wanted = [("Hỏa Lò", "Hà Nội"), ("Bảo tàng", "Đà Nẵng"), ("Chợ Bến Thành", "TP. Hồ Chí Minh"), ("Nhà hát Lớn", "Hà Nội")]
    places = [find_place(member, trip_id, query, city) for member, (query, city) in zip(members, wanted)]
    paces = ["normal", "relaxed", "fast", "normal"]
    likes = [(["museum"], []), (["park"], ["bar"]), (["monument"], []), (["place_of_worship"], [])]
    for member, place, pace, (types, avoid) in zip(members, places, paces, likes):
        member("PUT", "/me/preferences", {"place_types": types, "activities": [], "avoid": avoid, "travel_pace": pace,
                                          "free_text": ""})
        member("PUT", f"/trips/{trip_id}/requirements/me", {
            "dates": [{"start_date": day(1), "end_date": day(14)}], "budget_max": BUDGET_VND // 4,
            "constraints": "", "condition": "", "required_place_ids": [place["id"]] if member is leader else [],
            "preferred_place_ids": [] if member is leader else [place["id"]],
            "shared_fields": ["dates", "budget_max", "required_place_ids", "preferred_place_ids"], "status": "confirmed"})

    say("khung: 5 + 4 + 5 days, two flights, two ngày nghỉ")
    stays = [("Hà Nội", 1, 5), ("Đà Nẵng", 6, 9), ("TP. Hồ Chí Minh", 10, 14)]
    rest_days = {7, 12}
    flight = lambda code, n: {"mode": "flight", "code": code, "price_vnd": 6_000_000,
                              "depart_at": f"{day(n)}T19:00:00+07:00", "arrive_at": f"{day(n)}T20:30:00+07:00"}
    outline = leader("PUT", f"/trips/{trip_id}/outline", {
        "version": 0, "start_date": day(1), "budget_vnd": BUDGET_VND,
        "stays": [{"destination_id": destinations[city]["id"], "days": last - first + 1,
                   "rest_days": sorted(r - first + 1 for r in rest_days if first <= r <= last)}
                  for city, first, last in stays],
        "transfers": [flight("VN 181", 5), flight("VN 123", 9)]})
    if outline["problems"]:
        raise AssertionError(f"khung: {outline['problems']}")
    outline = leader("POST", f"/trips/{trip_id}/outline/confirm", {"version": outline["version"]})

    say("solve every stay")
    began = time.monotonic()
    plan = leader("POST", f"/trips/{trip_id}/plans/suggest", {"outline_version": outline["version"]})
    record["suggest_seconds"] = time.monotonic() - began
    failed = [stay for stay in plan["stays"] if stay.get("failed")]
    if failed or len(plan["days"]) != 14:
        raise AssertionError(f"plan has {len(plan['days'])} days, failed stays {failed}, notes {plan.get('notes')}")
    record["plan"] = plan
    record["base_solves"] = [s["id"] for s in solves()]
    leader("POST", f"/trips/{trip_id}/plans/{plan['id']}/keep", {"name": "Ba thành phố"})
    leader("POST", f"/trips/{trip_id}/plans/{plan['id']}/finalize")

    say(f"the clock: stored dates go back {SHIFT_DAYS} days, so today is day 3")
    dates = [start + dt.timedelta(days=n) for n in range(-1, 16)]
    for date in dates:  # ascending, so that a moved date is never moved again
        old, new = date.isoformat(), (date - dt.timedelta(days=SHIFT_DAYS)).isoformat()
        sql(f"""UPDATE trip_outlines SET content = replace(content::text, '{old}', '{new}')::jsonb;
            UPDATE itinerary_plans SET outline = replace(outline::text, '{old}', '{new}')::jsonb,
                input_snapshot = replace(input_snapshot::text, '{old}', '{new}')::jsonb;""")
    days = f"interval '{SHIFT_DAYS} days'"
    sql(f"""UPDATE trips SET start_date = start_date - {SHIFT_DAYS}, end_date = end_date - {SHIFT_DAYS};
        UPDATE itineraries SET start_date = start_date - {SHIFT_DAYS}, end_date = end_date - {SHIFT_DAYS};
        UPDATE itinerary_items SET arrive_at = arrive_at - {days}, depart_at = depart_at - {days};""")
    first_day = start - dt.timedelta(days=SHIFT_DAYS)
    live = wait_for("the trip to run", lambda: (lambda l: l["status"] == "in_progress" and l)(
        leader("GET", f"/trips/{trip_id}/live")))
    if live["today"] != 3:
        raise AssertionError(f"today is day {live['today']}, not 3")
    in_force = lambda: leader("GET", f"/trips/{trip_id}")["schedule_id"]
    snapshot = lambda label: record["versions"].append((label, stored(in_force())))
    cost = lambda: leader("GET", f"/trips/{trip_id}/plans/{in_force()}")["total_cost_vnd"]
    snapshot("chosen")
    record["cost_chosen"] = cost()

    say("one chặng of a later day changed by hand")
    member = members[1]
    current = in_force()
    later = ((day_no, seq) for day_no, ahead in sorted(record["versions"][0][1].items()) if day_no > 3
             for seq in range(1, len(ahead["items"]) + 2))
    for day_no, seq in later:
        answer = member("QUERY", f"/trips/{trip_id}/adjustments/alternatives",
                        {"plan_id": current, "day": day_no, "seq": seq, "kind": "travel"})
        # On foot or by car: the stay's instance, which the checker judges against, has no motorbike roads.
        chosen = next((a for a in answer["alternatives"] if a["travel_mode"] in ("walk", "car")), None)
        if chosen:
            break
        say(f"  day {day_no} seq {seq}: {answer.get('conflicts') or [a['travel_mode'] for a in answer['alternatives']]}")
    else:
        raise AssertionError("no later chặng can be travelled on foot or by car instead")
    before_cost = cost()
    proposal = member("POST", f"/trips/{trip_id}/adjustments", {
        "plan_id": current, "kind": "travel", "day": day_no, "seq": seq, "travel_mode": chosen["travel_mode"],
        "revision": chosen["revision"], "reason": "other", "note": ""}, expected=201)
    leader("POST", f"/trips/{trip_id}/adjustments/{proposal['id']}/apply")
    record["changes"].append((f"Chặng đổi tay (ngày {day_no})", proposal, before_cost, cost()))
    snapshot("travel")

    say("day 3: a lighter rest of the Hà Nội stay, through the assistant")
    wanted_rest = {"rest": True, "lighter": True, "to_day": 5, "inferred": {"members": [], "unapplied": []}}
    Fakes.tool = ("suggest_itinerary", {**wanted_rest, "check": True})
    member.ask(trip_id, "Mệt rồi, mấy ngày tới ở Hà Nội đi nhẹ thôi nhé")
    form = member.form(trip_id)
    answers = {q["id"]: q["value"] for q in form["args"]["questions"] if not q.get("read_only") and q.get("value") is not None}
    Fakes.tool = ("suggest_itinerary", {**wanted_rest, "check": False})
    began = time.monotonic()
    events = member.ask(trip_id, None, {"tool_call_id": form["tool_call_id"], "answers": answers})
    record["replan_seconds"] = time.monotonic() - began
    result = tool_result(events, "suggest_itinerary")
    if result.get("status") != "proposed":
        raise AssertionError(f"replan: {json.dumps(result, ensure_ascii=False)[:1500]}")
    proposal = result["adjustment"]
    before_cost = cost()
    Fakes.storm = Fakes.slow = True  # from here the road is slow and a storm is coming
    leader("POST", f"/trips/{trip_id}/adjustments/{proposal['id']}/apply")
    record["changes"].append(("Lập lại từ ngày 3 đến ngày 5 (nhẹ hơn)", proposal, before_cost, cost()))
    snapshot("replan")

    say("a live warning, a vote, the option applied")
    current = in_force()

    def warned():
        live = leader("GET", f"/trips/{trip_id}/live")
        for warning in live["warnings"]:
            if warning["plan_id"] == current:
                for problem in warning["problems"]:
                    if problem["options"]:
                        return live, warning, problem
        return None

    try:
        live, warning, problem = wait_for("a warning with options", warned)
    except AssertionError:
        raise AssertionError(f"no warning with options: {json.dumps(leader('GET', f'/trips/{trip_id}/live'), ensure_ascii=False)[:3000]}")
    record["warning"] = (warning, live["live_data"])
    Fakes.storm = Fakes.slow = False
    options = problem["options"]
    chats = [Chat(m, trip_id) for m in members]
    winner = options[vote(chats, problem["text"], [o["summary"] for o in options] + ["Giữ nguyên"])]
    before_cost = cost()
    body = {"plan_id": current, "kind": winner["kind"], "day": winner["day"], "seq": winner["seq"],
            "revision": winner["revision"], "reason": "late" if problem["kind"] in ("late", "booking") else "weather", "note": ""}
    body.update({key: winner[key] for key in ("place_id", "travel_mode") if winner.get(key)})
    proposal = members[2]("POST", f"/trips/{trip_id}/adjustments", body, expected=201)
    leader("POST", f"/trips/{trip_id}/adjustments/{proposal['id']}/apply")
    record["changes"].append((f"Cách đổi được bình chọn (ngày {winner['day']})", proposal, before_cost, cost()))
    snapshot("warning")
    record["cost_end"] = cost()

    say("end the chuyến đi")
    ended = leader("POST", f"/trips/{trip_id}/end")
    if ended["status"] != "ended":
        raise AssertionError(f"trip is {ended['status']}")

    say("the independent checker")
    all_solves = solves()
    pairs = {f"solve-{n}": {"instance": s["instance"], "output": s["output"]} for n, s in enumerate(all_solves, 1)}
    changed_stays = {}
    for label, version in record["versions"]:
        for number, solve in enumerate((s for s in all_solves if s["id"] in record["base_solves"]), 1):
            output, changed = as_output(solve, version, first_day)
            name = f"{label}-stay{number}"
            pairs[name], changed_stays[name] = {"instance": solve["instance"], "output": output}, changed
    found = check(out, pairs)
    # A changed day has no objective of its own: the solver's figures no longer describe it.
    for name, changed in changed_stays.items():
        if changed:
            found[name] = [v for v in found[name] if not v.startswith("OBJ ")]
    bad = {name: v for name, v in found.items() if v}
    by_hand = [c["text"] for c in record["changes"][0][1]["changes"] if c["kind"] == "warning"]
    for name in [name for name in found if name.startswith("travel-")]:
        instance, output = pairs[name]["instance"], pairs[name]["output"]
        offset = (dt.date.fromisoformat(instance["provenance"]["start_date"]) - first_day).days
        # The checker counts days from the start of the stay.
        found[name] = [re.sub(r"(?<= day )\d+(?=:)", lambda m: str(int(m[0]) + offset), v) for v in found[name]]
        first_stops = {offset + d["day"]: (d["visits"] or [{"place_id": None}])[0]["place_id"]
                       for d in output["plans"][0]["days"]}
        if wrong := judge(found[name], first_stops, by_hand):
            bad[name] = wrong
        else:
            bad.pop(name, None)

    lines = [
        "# The final trip on the real stack", "",
        f"Run of {dt.datetime.now(ZONE):%Y-%m-%d %H:%M} (+07), `tools/final-trip.py`. Four accounts, HTTP through Nginx.",
        "Real: API, Postgres with the seeded places and roads, Redis, Synapse, the Harness, one Rust worker.",
        "**Faked: the language model (it calls the tool the script names), TomTom, Open-Meteo.** The two flights are typed in.",
        f"The clock: after chốt the stored dates were moved back {SHIFT_DAYS} days (same weekdays), so that the trip was on day 3.",
        "Not covered: web screens, a real model, real TomTom/Open-Meteo, more than one worker.",
        f"The fake TomTom was asked {Fakes.calls['traffic']} times (it is asked only for a chặng about to be left, "
        "so this depends on the hour of the run).", "",
        "## Solve", "", "| stay | days | solve time (s) | L1 |", "| --- | --- | --- | --- |",
    ]
    base = [s for s in all_solves if s["id"] in record["base_solves"]]
    for (city, first, last), solve in zip(stays, sorted(base, key=lambda s: s["instance"]["provenance"]["start_date"])):
        lines.append(f"| {city} | {first}-{last} | {solve['seconds']:.1f} | {solve['output']['plans'][0]['objective']['L1']:.4f} |")
    later = [s for s in all_solves if s["id"] not in record["base_solves"]]
    waiting = [line for solve in base for line in waits(solve, first_day)]
    lines += ["", f"The whole request took {record['suggest_seconds']:.1f} s (times per stay include waiting for the one worker).",
              f"The replan on day 3: {record['replan_seconds']:.1f} s from the confirmed form to the đề xuất; solves "
              + ", ".join(f"{s['seconds']:.1f} s" for s in later) + ".", "",
              "## Lịch trình as chosen", "", "| day | date | city | stops (arrive-depart, way there) |", "| --- | --- | --- | --- |"]
    lines += itinerary_table(record["versions"][0][1], first_day, stays, rest_days)
    plan = record["plan"]
    empty = [n for n in range(1, 15) if not record["versions"][0][1].get(n, {}).get("items")]
    lines += ["", f"Days without a stop, as chosen: {', '.join(map(str, empty)) or 'none'}."]
    lines += ["", f"Waits of {WAIT_MINUTES} minutes or more for an opening, shown above as part of the visit:"]
    lines += waiting or ["- none"]
    lines += ["", f"Total for the four: {record['cost_chosen']:,} đ of a budget of {BUDGET_VND:,} đ (hotels {plan['lodging_vnd']:,} đ, "
              f"fares {plan['fare_low_vnd']:,}-{plan['fare_high_vnd']:,} đ; flights typed in: 12,000,000 đ). At the end: {record['cost_end']:,} đ.",
              f"Travel by way, as chosen: {travel_by_way(record['versions'][0][1])}.",
              f"Travel by way, at the end: {travel_by_way(record['versions'][-1][1])}.",
              "Served: " + ", ".join(f"{s['name']} {s['percent']}%" for s in plan.get("served", [])) + ".",
              "Notes of the plan: " + (" / ".join(plan.get("notes") or []) or "none"), "", "## Changes during the trip", ""]
    for label, proposal, before, after in record["changes"]:
        lines += [f"### {label}", "", f"{proposal['summary']} Total {before:,} → {after:,} đ.", ""]
        for change in proposal["changes"]:
            lines.append(f"- {json.dumps(change, ensure_ascii=False)}")
        lines.append("")
    lines += ["## Lịch trình at the end, Hà Nội", "", "| day | date | city | stops |", "| --- | --- | --- | --- |"]
    lines += itinerary_table(record["versions"][-1][1], first_day, stays[:1], rest_days)
    warning, live_data = record["warning"]
    lines += ["", "## Warning", "", f"Urgent: {warning['urgent']}. Sources: traffic {live_data['traffic']}, weather {live_data['weather']}."]
    for problem in warning["problems"]:
        lines.append(f"- day {problem['day']}, {problem['kind']}: {problem['text']} Options: "
                     + ("; ".join(o["summary"] for o in problem["options"]) or "none"))
    lines += ["", "The four voted in a Matrix poll (3 for the first option, 1 to keep), a member sent it, the leader applied it.", "",
              "## Independent checker (`worker/src/checker.rs`)", "",
              "`solve-N`: each solve's stored instance and output, as it is. `<version>-stayN`: the stored lịch trình after that",
              "step, rebuilt as the output of the stay's first solve (stored seconds put back to the exact minutes within 1 s);",
              "where a day differs from the solve, OBJ is not judged. Days below are days of the trip for `travel-*`.", "",
              RULE, "", "| plan | result |", "| --- | --- |"]
    result = lambda name, v: ("FAIL: " + "; ".join(bad[name]) if name in bad
                              else "breaks what the app warned about: " + "; ".join(v) if v else "pass")
    lines += [f"| {name} | {result(name, v)} |" for name, v in found.items()]
    (out / "record.md").write_text("\n".join(lines) + "\n")
    warned = sum(1 for name, v in found.items() if v and name not in bad)
    say(f"checker: {len(found) - len(bad) - warned} of {len(found)} pass, {warned} break only what was warned, "
        f"{len(bad)} fail; fakes asked {Fakes.calls}")
    if bad:
        say(json.dumps(bad, ensure_ascii=False, indent=1))
    return (out / "record.md").read_text(), bad


def save_evidence(out: Path, since: int) -> None:
    """What the stack was doing, before it is removed."""
    dest = Path(tempfile.mkdtemp(prefix="failure-", dir=out))
    label = f"label=com.docker.compose.project={ENV['E2E_PROJECT']}"

    def save(name: str, *command: str) -> str:
        done = subprocess.run(command, env={**os.environ, **ENV}, text=True, stdout=subprocess.PIPE,
                              stderr=subprocess.STDOUT, check=False, timeout=120)
        (dest / name).write_text(done.stdout)
        return done.stdout

    save("events.log", "docker", "events", "--since", str(since), "--until", str(int(time.time()) + 1), "--filter", label)
    ids = save("containers.txt", "docker", "ps", "-aq", "--filter", label).split()
    if ids:
        save("containers.txt", "docker", "inspect", "--format",
             "{{.Name}} status={{.State.Status}} restarts={{.RestartCount}} exit={{.State.ExitCode}} "
             "oom={{.State.OOMKilled}} started={{.State.StartedAt}} finished={{.State.FinishedAt}}", *ids)
    for service in ("nginx", "api", "worker", "harness"):
        save(f"{service}.log", str(WORKSPACE / "tools" / "e2e-stack.sh"), "logs", "--no-color", "--timestamps", service)
    say(f"evidence of the failure in {dest}")


def main() -> None:
    parser = argparse.ArgumentParser(description=__doc__, formatter_class=argparse.RawDescriptionHelpFormatter)
    parser.add_argument("--keep", action="store_true", help="leave the stack running")
    parser.add_argument("--record", help="write the record of the run here")
    parser.add_argument("--work", help="directory for the checker's files (default: a temporary one)")
    args = parser.parse_args()
    out = Path(args.work or tempfile.mkdtemp(prefix="final-trip-"))
    out.mkdir(parents=True, exist_ok=True)
    server = ThreadingHTTPServer(("127.0.0.1", FAKE_PORT), Handler)
    threading.Thread(target=server.serve_forever, daemon=True).start()
    since = int(time.time())
    try:
        stack("down")  # its own project only; every run starts from an empty database
        stack("up", "harness")
        smoke.wait_http(BASE + "/healthz")
        record, bad = play(out)
        if args.record:
            Path(args.record).parent.mkdir(parents=True, exist_ok=True)
            Path(args.record).write_text(record)
        if bad:
            raise AssertionError(f"the checker rejects {', '.join(bad)}")
    except BaseException:
        save_evidence(out, since)
        raise
    finally:
        if not args.keep:
            stack("down")
        server.shutdown()


if __name__ == "__main__":
    try:
        main()
    except (AssertionError, RuntimeError, KeyError, subprocess.CalledProcessError) as error:
        print(f"final trip: FAILED: {error!r}", file=sys.stderr)
        sys.exit(1)
