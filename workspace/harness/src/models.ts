import { mkdtemp, readFile, writeFile } from "node:fs/promises";
import { tmpdir } from "node:os";
import { join } from "node:path";

/** Pi 1.7.0 expands credentials but not provider baseUrl, so materialize that one field locally. */
export async function materializeAgentDir(sourceDir: string, env = process.env): Promise<string> {
  const modelConfig = JSON.parse(await readFile(join(sourceDir, "models.json"), "utf8")) as {
    providers?: Record<string, { baseUrl?: unknown }>;
  };
  let templateFound = false;
  for (const provider of Object.values(modelConfig.providers ?? {})) {
    if (provider.baseUrl === "${LLM_BASE_URL}" || provider.baseUrl === "$LLM_BASE_URL") {
      templateFound = true;
      if (!env.LLM_BASE_URL) throw new Error("LLM_BASE_URL is required for models.json");
      provider.baseUrl = env.LLM_BASE_URL;
    }
  }
  if (!templateFound && Object.keys(modelConfig.providers ?? {}).length === 0) {
    throw new Error("models.json must declare the HarmoTrek provider");
  }
  const destination = await mkdtemp(join(tmpdir(), "harmotrek-harness-models-"));
  await writeFile(join(destination, "models.json"), JSON.stringify(modelConfig), { mode: 0o600, flag: "wx" });
  await writeFile(join(destination, "settings.json"), JSON.stringify({ compaction: { enabled: false } }), { mode: 0o600, flag: "wx" });
  return destination;
}
