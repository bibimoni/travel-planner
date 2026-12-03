// Stub Harness: proves the OpenShell deployment shape until the real Harness lands (ticket 03).
// GET /health answers liveness; GET /probe makes one outbound call to the LLM host and to Gin.
import http from "node:http";
import { pathToFileURL } from "node:url";

const timeoutMs = Number(process.env.HARNESS_PROBE_TIMEOUT_MS ?? 5000);

async function reach(url, headers) {
  if (!url) return { url, error: "not configured" };
  const controller = new AbortController();
  const timer = setTimeout(() => controller.abort(), timeoutMs);
  try {
    const response = await fetch(url, { headers, signal: controller.signal });
    return { url, status: response.status };
  } catch (err) {
    return { url, error: String(err?.cause?.code ?? err?.message ?? err) };
  } finally {
    clearTimeout(timer);
  }
}

const ok = (result) => result.status >= 200 && result.status < 300;

// Both configured destinations must answer 2xx; a skip is a failure, so nothing hides.
export async function probe({ llmURL, apiURL, headers }) {
  const [llm, api] = await Promise.all([reach(llmURL, headers), reach(apiURL)]);
  return [ok(llm) && ok(api) ? 200 : 502, { llm, api }];
}

export function routes(config) {
  return {
    "/health": () => [200, { status: "ok" }],
    "/probe": () => probe(config),
  };
}

export function createServer(config) {
  const handlers = routes(config);
  return http.createServer(async (req, res) => {
    const handler = handlers[req.url];
    const [status, body] = handler ? await handler() : [404, { status: "not found" }];
    res.writeHead(status, { "content-type": "application/json" });
    res.end(JSON.stringify(body));
  });
}

// Only listen when started as a program, so the tests can import it.
if (import.meta.url === pathToFileURL(process.argv[1] ?? "").href) {
  const port = Number(process.env.PORT ?? 8080);
  createServer({
    llmURL: process.env.HARNESS_LLM_URL ?? "",
    apiURL: process.env.HARNESS_API_URL ?? "",
    // The sandbox holds only a placeholder; the OpenShell proxy resolves it at the LLM host.
    headers: { authorization: `Bearer ${process.env.LLM_API_KEY ?? ""}` },
  }).listen(port, process.env.HARNESS_HOST ?? "0.0.0.0", () =>
    console.log(`stub harness listening on ${process.env.HARNESS_HOST ?? "0.0.0.0"}:${port}`),
  );
}
