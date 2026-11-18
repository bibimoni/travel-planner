"""Gọi tool của drawio MCP server (HTTP transport) trực tiếp, để nạp XML lớn từ file.

python3 mcp_call.py <tool> '<json args>'            # args thuần
python3 mcp_call.py import-diagram '{...}' data=@file.xml   # nhét nội dung file vào key 'data'
"""
import json, sys, urllib.request

URL = "http://localhost:3000/mcp"
HDR = {"Content-Type": "application/json", "Accept": "application/json, text/event-stream"}


def post(body, sid=None):
    h = dict(HDR)
    if sid:
        h["mcp-session-id"] = sid
    req = urllib.request.Request(URL, json.dumps(body).encode(), h)
    with urllib.request.urlopen(req, timeout=120) as r:
        sid = r.headers.get("mcp-session-id") or sid
        raw = r.read().decode()
    msgs = []
    for line in raw.splitlines():
        if line.startswith("data:"):
            msgs.append(json.loads(line[5:]))
    if not msgs and raw.strip():
        msgs.append(json.loads(raw))
    return sid, msgs


def main():
    tool, args = sys.argv[1], json.loads(sys.argv[2])
    for extra in sys.argv[3:]:
        k, v = extra.split("=", 1)
        args[k] = open(v[1:], encoding="utf-8").read() if v.startswith("@") else v
    sid, _ = post({"jsonrpc": "2.0", "id": 1, "method": "initialize", "params": {
        "protocolVersion": "2025-03-26", "capabilities": {},
        "clientInfo": {"name": "gen-mapping", "version": "1"}}})
    post({"jsonrpc": "2.0", "method": "notifications/initialized"}, sid)
    _, msgs = post({"jsonrpc": "2.0", "id": 2, "method": "tools/call",
                    "params": {"name": tool, "arguments": args}}, sid)
    for m in msgs:
        print(json.dumps(m, ensure_ascii=False)[:3000])


if __name__ == "__main__":
    main()
