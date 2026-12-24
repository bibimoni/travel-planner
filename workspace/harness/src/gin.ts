import type { AGUIEvent, RunAgentInput } from "@ag-ui/core";

export class HTTPStatusError extends Error {
  constructor(readonly status: number, readonly path: string) {
    super(`Gin answered ${status} for ${path}`);
    this.name = "HTTPStatusError";
  }
}

export interface HarnessRunInput extends RunAgentInput {
  trip_context?: string;
  context_summary?: string;
  context_summary_revision?: number;
  previous_summary?: string;
  fold?: RunAgentInput["messages"];
  recent?: RunAgentInput["messages"];
  last_folded_request_id?: string;
  summary_max_tokens?: number;
  max_input_tokens?: number;
}

export interface ClaimedRun {
  input: HarnessRunInput;
  token: string;
  deadline: Date;
}

export class GinTransport {
  constructor(readonly apiUrl: string, readonly httpTimeoutMs: number) {}

  async claim(serviceToken: string, signal?: AbortSignal): Promise<ClaimedRun | null> {
    const response = await this.request("/internal/harness/runs/claim", serviceToken, { method: "POST" }, signal);
    if (response.status === 204) return null;
    const envelope = await dataEnvelope(response, "/internal/harness/runs/claim");
    const data = envelope as {
      run_input?: HarnessRunInput; run_token?: string; deadline?: string;
    };
    if (!data.run_input || typeof data.run_input.runId !== "string" || data.run_input.runId === "" ||
        typeof data.run_token !== "string" || data.run_token === "" ||
        typeof data.deadline !== "string" || !Array.isArray(data.run_input.messages)) {
      throw new Error("Gin's claim response is missing its run input, token, deadline, or history");
    }
    const deadline = new Date(data.deadline);
    if (Number.isNaN(deadline.getTime())) throw new Error("Gin's claim deadline is invalid");
    return { input: data.run_input, token: data.run_token, deadline };
  }

  async postEvents(runID: string, runToken: string, events: AGUIEvent[]): Promise<void> {
    const path = `/internal/harness/runs/${encodeURIComponent(runID)}/events`;
    const response = await this.request(path, runToken, { method: "POST", body: JSON.stringify(events) });
    if (!response.ok) throw new HTTPStatusError(response.status, path);
  }

  async runStatus(runID: string, runToken: string): Promise<string> {
    const path = `/internal/harness/runs/${encodeURIComponent(runID)}`;
    const response = await this.request(path, runToken);
    const data = await dataEnvelope(response, path) as { status?: unknown };
    if (typeof data.status !== "string") throw new Error("Gin's run status is missing");
    return data.status;
  }

  private async request(path: string, token: string, init: RequestInit = {}, parentSignal?: AbortSignal): Promise<Response> {
    const headers = new Headers(init.headers);
    headers.set("authorization", `Bearer ${token}`);
    if (init.body) headers.set("content-type", "application/json");
    const signals = [AbortSignal.timeout(this.httpTimeoutMs)];
    if (parentSignal) signals.push(parentSignal);
    return fetch(new URL(path, this.apiUrl), {
      ...init, headers, signal: AbortSignal.any(signals),
    });
  }
}

export async function callGinTool(
  apiUrl: string,
  runToken: string,
  name: "faq" | "search_places" | "suggest_itinerary" | "draft_trip",
  args: Record<string, unknown>,
  timeoutMs: number,
  parentSignal?: AbortSignal,
): Promise<unknown> {
  // The two reads carry their text in the query, the planning calls their fields in the body.
  const reads = name === "faq" || name === "search_places";
  const path = reads
    ? `/api/v1/agent/${name === "faq" ? "faq" : "places"}?${new URLSearchParams(
      Object.entries(args).filter((entry): entry is [string, string] => typeof entry[1] === "string"))}`
    : `/api/v1/agent/${name === "draft_trip" ? "draft-trip" : "suggest-itinerary"}`;
  const signals = [AbortSignal.timeout(timeoutMs)];
  if (parentSignal) signals.push(parentSignal);
  const response = await fetch(new URL(path, apiUrl), {
    method: reads ? "GET" : "POST",
    headers: { authorization: `Bearer ${runToken}`, "content-type": "application/json" },
    ...(reads ? {} : { body: JSON.stringify(args) }),
    signal: AbortSignal.any(signals),
  });
  if (response.status === 410) throw new HTTPStatusError(response.status, path);
  if (!response.ok) return toolErrorEnvelope(response, path);
  return dataEnvelope(response, path);
}

async function toolErrorEnvelope(response: Response, path: string): Promise<unknown> {
  const text = await response.text();
  let body: { code?: unknown; message?: unknown; errors?: unknown } = {};
  try {
    body = JSON.parse(text) as typeof body;
  } catch {
    // A non-JSON proxy failure still becomes a result the model can report honestly.
  }
  return {
    status: "error",
    code: typeof body.code === "string" ? body.code : `HTTP_${response.status}`,
    message: typeof body.message === "string" ? body.message : (text || `Gin answered ${response.status} for ${path}`),
    ...(body.errors === undefined ? {} : { errors: body.errors }),
  };
}

async function dataEnvelope(response: Response, path: string): Promise<unknown> {
  if (!response.ok) throw new HTTPStatusError(response.status, path);
  const body = await response.json() as { success?: boolean; data?: unknown };
  if (body.success !== true || !("data" in body)) throw new Error(`Gin's response for ${path} has no data`);
  return body.data;
}
