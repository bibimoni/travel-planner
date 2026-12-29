import { mkdtemp, readFile, writeFile } from "node:fs/promises";
import { tmpdir } from "node:os";
import { join } from "node:path";

type ModelSelection = { provider: string; model: string; httpTimeoutMs?: number };

/** Pi 1.7.0 expands credentials but not provider baseUrl, so materialize that one field locally. */
export async function materializeAgentDir(
  sourceDir: string,
  selection: ModelSelection,
  env = process.env,
  request: typeof fetch = fetch,
): Promise<string> {
  const modelConfig = JSON.parse(await readFile(join(sourceDir, "models.json"), "utf8")) as {
    providers?: Record<string, { baseUrl?: unknown; models?: Array<{ id?: unknown }> }>;
  };
  for (const provider of Object.values(modelConfig.providers ?? {})) {
    if (provider.baseUrl === "${LLM_BASE_URL}" || provider.baseUrl === "$LLM_BASE_URL") {
      if (!env.LLM_BASE_URL) throw new Error("LLM_BASE_URL is required for models.json");
      provider.baseUrl = env.LLM_BASE_URL;
    }
  }
  const provider = modelConfig.providers?.[selection.provider];
  if (!provider) throw new Error(`models.json must declare provider ${selection.provider}`);
  const label = `${selection.provider}/${selection.model}`;
  if (!provider.models?.some((model) => model.id === selection.model)) {
    throw new Error(`Model ${label} is not declared in models.json`);
  }
  if (typeof provider.baseUrl !== "string" || provider.baseUrl === "") {
    throw new Error(`Provider ${selection.provider} must declare a baseUrl`);
  }
  if (!env.LLM_API_KEY) throw new Error(`LLM_API_KEY is required to validate ${label}`);
  await validateModel(provider.baseUrl, label, selection, env.LLM_API_KEY, request);

  const destination = await mkdtemp(join(tmpdir(), "harmotrek-harness-models-"));
  await writeFile(join(destination, "models.json"), JSON.stringify(modelConfig), { mode: 0o600, flag: "wx" });
  await writeFile(join(destination, "settings.json"), JSON.stringify({ compaction: { enabled: false } }), { mode: 0o600, flag: "wx" });
  return destination;
}

async function validateModel(
  baseUrl: string,
  label: string,
  selection: ModelSelection,
  apiKey: string,
  request: typeof fetch,
): Promise<void> {
  let response: Response;
  try {
    response = await request(`${baseUrl.replace(/\/+$/, "")}/models`, {
      headers: { Authorization: `Bearer ${apiKey}` },
      signal: AbortSignal.timeout(selection.httpTimeoutMs ?? 30_000),
    });
  } catch (error) {
    const message = error instanceof Error ? error.message : String(error);
    throw new Error(`Could not validate ${label} with the LLM gateway: ${message}`);
  }
  if (!response.ok) throw new Error(`Validation of ${label} returned HTTP ${response.status}`);
  const available = await response.json() as { data?: Array<{ id?: unknown }> };
  if (!Array.isArray(available.data) || !available.data.some((model) => model.id === selection.model)) {
    throw new Error(`Model ${label} is not available from the configured LLM gateway`);
  }
}
