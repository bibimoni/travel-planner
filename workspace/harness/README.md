# HarmoTrek Harness

TypeScript Harness for one Pi **1.7.0 RPC child per private system-request run**. The Harness never accepts a connection from Gin: it claims work and posts AG-UI batches outbound. The same loop runs in OpenShell and in the plain `dev` container.

```sh
npm ci --ignore-scripts
npm test               # build + fake-Pi JSONL behavioral suite
```

`HARNESS_SERVICE_TOKEN` authenticates claims; each claimed `run_token` is supplied only to that run's child as `AGENT_RUN_TOKEN` and is never shared between children. `src/gin-tools.ts` is the sole extension and exposes `faq`, `suggest_itinerary`, and the general `ask_user` clarification/choice/confirmation form tool. `ask_user` never opens a blocking `ctx.ui` dialog: it reports its call, aborts only that expected Pi turn, and the Harness translates that abort into a clean `RUN_FINISHED`. Pi gets `--no-session`; `RunAgentInput.messages` is rebuilt into each run's prompt, including standard assistant `toolCalls` and tool answers.

Production settings and Pi resources live outside the image under `config/harness/`: `config.yaml`, `models.json`, `SYSTEM.md`, and `skills/`. `agent.ask_user.max_questions` bounds each form call independently of `max_tool_calls`. LLM credentials resolve from `LLM_BASE_URL` / `LLM_API_KEY`. Pi 1.7.0 does not interpolate `baseUrl`, so startup writes only that resolved field into a fresh mode-0700 temp directory and uses it as the agent directory; the API key remains environment-resolved and is never written to that file. In OpenShell the provider resolves the key; the sandbox receives only a placeholder.

The opt-in smoke test uses the actual Pi CLI and LLM but a throwaway fake Gin, and prints a verified transcript. Its planning case performs two runs: a missing budget produces one `vnd` form, then the replayed tool answer must reach the real solver call.

```sh
HARNESS_LLM_SMOKE=1 LLM_BASE_URL=... LLM_API_KEY=... npm run test:llm
```

Without both `HARNESS_LLM_SMOKE=1` and `LLM_API_KEY`, it is skipped.
