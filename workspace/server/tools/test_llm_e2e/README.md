# test_llm_e2e

Talk to the real agent (Pi with Gin's tools) in the terminal and watch its thinking, tool calls and results. No web
screens needed. It runs on its own copy of the stack, so your normal `harmotrek` data is not touched.

## Start

Needs Docker, Python 3, and `LLM_BASE_URL`, `LLM_API_KEY`, `LLM_MODEL` in `workspace/.env` (see `.env.example`).
From `workspace/`:

```sh
server/tools/test_llm_e2e/stack.sh up      # the first build takes a while
cp server/tools/test_llm_e2e/me.example.json server/tools/test_llm_e2e/me.json   # git-ignored, edit it
server/tools/test_llm_e2e/stack.sh chat
server/tools/test_llm_e2e/stack.sh down    # removes the copy and everything in it
```

Run `up` again after changing the server, the harness or `config/harness/`.

## Chat

- `me.json` holds your sở thích and khai báo. Add `"destination": "Đà Nẵng"` to fix the city of the trip;
  without it you can name any city in the chat. Every start signs up a new member with them. Place names must match
  one place in our data; the script says so when they do not.
- Purple is the thinking, blue a tool call, yellow its result, green the answer. `--full` shows long ones uncut.
- When the agent asks something (`ask_user`), answer by its type: a number of the list, `yes`, an amount, a day. A form
  that is already filled in is sent with Enter; type the number of a line to change it. `/message` says something
  else instead of answering.
- `stack.sh chat "Gợi ý lịch trình theo khai báo của mình"` asks once and stops.

The web app of the copy is http://localhost:18080 and its mail http://localhost:18026.

## Limits

- Every question is a real, paid model call, and sends what is in `me.json` to that model.
- The copy runs without embeddings, so the `free_text` of sở thích stays "đang được xử lý" and does not shape the plan.
- The copy shares `workspace/.e2e/` with the browser journey (`tools/e2e-stack.sh`): take one down before starting
  the other.
