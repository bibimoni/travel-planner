// Stub Harness: proves the OpenShell deployment shape until the real Harness lands (ticket 03).
// GET /health answers liveness; GET /probe makes one outbound call to the LLM host and to Gin.
import http from "node:http";

const port = Number(process.env.PORT ?? 8080);
const config = {
  host: process.env.HARNESS_HOST ?? "0.0.0.0",
  llmURL: process.env.HARNESS_LLM_URL ?? "",
  apiURL: process.env.HARNESS_API_URL ?? "",
  timeoutMs: Number(process.env.HARNESS_PROBE_TIMEOUT_MS ?? 5000),
};

async function reach(url, headers = {}) {
  const controller = new AbortController();
  const timer = setTimeout(() => controller.abort(), config.timeoutMs);
  try {
    const response = await fetch(url, { headers, signal: controller.signal });
    return { url, status: response.status };
  } catch (err) {
    return { url, error: String(err?.cause?.code ?? err?.message ?? err) };
  } finally {
    clearTimeout(timer);
  }
}

const routes = {
  "/health": () => [200, { status: "ok" }],
  "/probe": async () => {
    // The sandbox holds only a placeholder; the OpenShell proxy resolves it at the LLM host.
    const [llm, api] = await Promise.all([
      config.llmURL
        ? reach(config.llmURL, { authorization: `Bearer ${process.env.LLM_API_KEY ?? ""}` })
        : { skipped: true },
      config.apiURL ? reach(config.apiURL) : { skipped: true },
    ]);
    const reached = llm.status || api.status || llm.skipped || api.skipped;
    return [reached ? 200 : 502, { llm, api }];
  },
};

http
  .createServer(async (req, res) => {
    const route = routes[req.url];
    const [status, body] = route ? await route() : [404, { status: "not found" }];
    res.writeHead(status, { "content-type": "application/json" });
    res.end(JSON.stringify(body));
  })
  .listen(port, config.host, () => console.log(`stub harness listening on ${config.host}:${port}`));
