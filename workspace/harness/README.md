# HarmoTrek Harness

TypeScript Harness for one Pi **1.7.0 RPC child per private system-request run**. The Harness never accepts a connection from Gin: it claims work and posts AG-UI batches outbound. The same loop runs in OpenShell and in the plain `dev` container.

```sh
npm ci --ignore-scripts
npm test               # build + fake-Pi JSONL behavioral suite
```

`HARNESS_SERVICE_TOKEN` authenticates claims; each claimed `run_token` is supplied only to that run's child as `AGENT_RUN_TOKEN` and is never shared between children. `src/gin-tools.ts` is the sole extension and exposes `faq`, `search_places`, `suggest_itinerary`, `adjust_itinerary` (a preview only; the member sends the proposal in the app), and the general `ask_user` clarification/choice/confirmation form tool. `ask_user` never opens a blocking `ctx.ui` dialog: it reports its call, aborts only that expected Pi turn, and the Harness translates that abort into a clean `RUN_FINISHED`. Pi gets `--no-session`; `RunAgentInput.messages` is rebuilt into each run's prompt, including standard assistant `toolCalls` and tool answers.

For plan review, a `suggest_itinerary` result carrying a `form` pauses the run and Gin stores that form itself as the run's pending `ask_user` question, so the model never retypes it. The form carries scalar values and sources, quote-bearing condition sentences and level pickers, preferred/required place flags, warnings, unapplied notes, and conflicts. The answered values are merged into Gin's normalized `input` for `check: false`; Gin recognizes the answer run and owns confirmation; the model has no confirmation flag. A new chat edit starts with a fresh check instead, so old confirmation cannot bypass review. Confirmed input is stored in the owning system request's existing JSON result and reused only while the trip's note fingerprint is unchanged.

Production settings and Pi resources live outside the image under `config/harness/`: `config.yaml`, `models.json`, `SYSTEM.md`, `COMPACT.md`, and `skills/`. `agent.ask_user.max_questions` bounds each form call independently of `max_tool_calls`. LLM credentials resolve from `LLM_BASE_URL` / `LLM_API_KEY`. Pi 1.7.0 does not interpolate `baseUrl`, so startup writes only that resolved field into a fresh mode-0700 temp directory and uses it as the agent directory; the API key remains environment-resolved and is never written to that file. Every usable model must have a local `models.json` entry. Before claiming work, startup rejects a selected `LLM_MODEL` absent from that file and verifies the declared id against `GET ${LLM_BASE_URL}/models`; introducing a model therefore means adding its entry and selecting it once so the check runs. The same temporary directory contains `settings.json` with `compaction.enabled: false`, so Pi cannot bypass Gin's cross-run budget. In OpenShell the provider resolves the key; the sandbox receives only a placeholder.

Gin includes `previous_summary`, `fold`, and `recent` only when its token estimate crosses `agent.context.compact_at_tokens`. The Harness then makes one no-tools completion with `COMPACT.md` and `summary_max_tokens`, emits `CUSTOM/context_summary`, and uses the result. A length-cut result is discarded; the old summary plus hard-trimmed recent history runs instead. `max_run_tokens` sums input and output from every usage event (including compaction); exceeding it ends lỗi with `Trợ lý đã dùng hết giới hạn cho yêu cầu này.`

The opt-in smoke test uses the actual Pi CLI and LLM but a throwaway fake Gin, and prints a verified transcript. Its planning case performs two runs: a missing budget produces one `vnd` form, then the replayed tool answer must reach the real solver call. A separate 30-turn case repeatedly compacts, changes the budget at turn 19, and requires the final answer to retain the new budget and kept `!id`.

```sh
HARNESS_LLM_SMOKE=1 LLM_BASE_URL=... LLM_API_KEY=... npm run test:llm
```

Without `HARNESS_LLM_SMOKE=1`, `LLM_API_KEY`, or (for the 30-turn case) `LLM_BASE_URL`, the corresponding test is skipped.

To watch the model, start the dev Harness with `HARNESS_DEBUG=true`: `docker logs -f` on it then shows each prompt, the thinking, the tool calls with their results and the answer. It prints what members wrote, so it is off by default.
