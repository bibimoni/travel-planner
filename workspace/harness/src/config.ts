import { readFile } from "node:fs/promises";
import { parse } from "yaml";

export interface HarnessConfig {
  apiUrl: string;
  piCliPath: string;
  extensionPath: string;
  agentDir: string;
  systemPromptPath: string;
  compactPromptPath: string;
  skillPaths: string[];
  cwd: string;
  model: string;
  provider: string;
  runTimeoutMs: number;
  flushIntervalMs: number;
  cancelPollIntervalMs: number;
  retryIntervalMs: number;
  httpTimeoutMs: number;
  maxConcurrentRuns: number;
  maxToolCalls: number;
  maxRunTokens: number;
  askUserMaxQuestions: number;
  debug: boolean;
}

type Durations = "runTimeoutMs" | "flushIntervalMs" | "cancelPollIntervalMs" | "retryIntervalMs" | "httpTimeoutMs";
const durationKeys: Record<Durations, string> = {
  runTimeoutMs: "run_timeout", flushIntervalMs: "flush_interval",
  cancelPollIntervalMs: "cancel_poll_interval", retryIntervalMs: "retry_interval", httpTimeoutMs: "http_timeout",
};
const stringKeys = {
  apiUrl: "api_url", piCliPath: "pi_cli_path", extensionPath: "extension_path", agentDir: "agent_dir",
  systemPromptPath: "system_prompt", compactPromptPath: "compact_prompt",
  cwd: "cwd", model: "model", provider: "provider",
} as const;

export async function loadConfig(path: string): Promise<HarnessConfig> {
  const raw = parse(await readFile(path, "utf8")) as Record<string, unknown>;
  if (!raw || typeof raw !== "object") throw new Error("Harness config must be a YAML object");
  const result: Partial<HarnessConfig> = {};
  for (const [field, key] of Object.entries(stringKeys) as Array<[keyof typeof stringKeys, string]>) {
    result[field] = requiredString(raw, key);
  }
  for (const [field, key] of Object.entries(durationKeys) as Array<[Durations, string]>) {
    result[field] = durationMs(raw[key], key);
  }
  // LLM_MODEL switches provider models without editing this file; the id must be in models.json.
  if (process.env.LLM_MODEL) result.model = process.env.LLM_MODEL;
  // Prints what members wrote, so only a developer turns it on.
  result.debug = process.env.HARNESS_DEBUG === "true";
  result.skillPaths = stringList(raw.skills, "skills");
  result.maxConcurrentRuns = positiveInteger(raw.max_concurrent_runs, "max_concurrent_runs");
  result.maxToolCalls = positiveInteger(raw.max_tool_calls, "max_tool_calls");
  result.maxRunTokens = positiveInteger(raw.max_run_tokens, "max_run_tokens");
  const agent = raw.agent as Record<string, unknown> | undefined;
  const askUser = agent?.ask_user as Record<string, unknown> | undefined;
  result.askUserMaxQuestions = positiveInteger(askUser?.max_questions, "agent.ask_user.max_questions");
  return result as HarnessConfig;
}

export function durationMs(value: unknown, name: string): number {
  if (typeof value !== "string") throw new Error(`${name} must be a duration string`);
  const match = /^(\d+)(ms|s|m|h)$/.exec(value);
  if (!match) throw new Error(`${name} must use ms, s, m, or h`);
  const multiplier = { ms: 1, s: 1_000, m: 60_000, h: 3_600_000 }[match[2] as "ms" | "s" | "m" | "h"];
  const duration = Number(match[1]) * multiplier;
  if (!Number.isSafeInteger(duration) || duration <= 0) throw new Error(`${name} must be positive`);
  return duration;
}

function requiredString(raw: Record<string, unknown>, key: string): string {
  const value = raw[key];
  if (typeof value !== "string" || value.trim() === "") throw new Error(`${key} must be a non-empty string`);
  return value;
}
function positiveInteger(value: unknown, name: string): number {
  if (!Number.isInteger(value) || (value as number) <= 0) throw new Error(`${name} must be a positive integer`);
  return value as number;
}
function stringList(value: unknown, name: string): string[] {
  if (!Array.isArray(value) || value.some((entry) => typeof entry !== "string" || entry === "")) {
    throw new Error(`${name} must be a list of paths`);
  }
  return value as string[];
}
