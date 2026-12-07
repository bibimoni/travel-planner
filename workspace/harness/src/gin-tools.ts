import { type ExtensionAPI } from "@earendil-works/pi-coding-agent";
import { Type } from "typebox";
import { callGinTool } from "./gin.js";

function runConfig() {
  const token = process.env.AGENT_RUN_TOKEN;
  const apiUrl = process.env.HARNESS_API_URL;
  const timeoutMs = Number(process.env.HARNESS_TOOL_TIMEOUT_MS);
  const maxToolCalls = Number(process.env.HARNESS_MAX_TOOL_CALLS);
  if (!token || !apiUrl || !Number.isSafeInteger(timeoutMs) || timeoutMs <= 0 || !Number.isSafeInteger(maxToolCalls) || maxToolCalls <= 0) {
    throw new Error("This run is missing its Gin endpoint, run token, or tool timeout");
  }
  return { token, apiUrl, timeoutMs, maxToolCalls };
}

export default function ginTools(pi: ExtensionAPI) {
  let calls = 0;
  const reserveCall = (limit: number) => {
    calls += 1;
    if (calls > limit) throw new Error(`The assistant exceeded the limit of ${limit} tool calls.`);
  };
  pi.registerTool({
    name: "faq",
    label: "HarmoTrek FAQ and policies",
    description: "Read HarmoTrek's own FAQ, terms, and privacy pages, including links to cite.",
    parameters: Type.Object({ q: Type.Optional(Type.String({ description: "Question or keywords to look up" })) }),
    async execute(_toolCallId, params, signal) {
      const config = runConfig();
      reserveCall(config.maxToolCalls);
      const data = await callGinTool(config.apiUrl, config.token, "faq", params, config.timeoutMs, signal);
      return { content: [{ type: "text", text: JSON.stringify(data) }], details: data };
    },
  });

  pi.registerTool({
    name: "suggest_itinerary",
    label: "Suggest a solver-checked itinerary",
    description: "Check planning fields, then build and solve an itinerary; never invent feasibility or itinerary details yourself.",
    parameters: Type.Object({
      check: Type.Optional(Type.Boolean({ description: "Validate only; always use true before the real solve" })),
      days: Type.Optional(Type.Integer({ description: "Trip duration in days" })),
      start_date: Type.Optional(Type.String({ description: "First trip date, YYYY-MM-DD" })),
      budget_vnd: Type.Optional(Type.Integer({ description: "Total budget in VND" })),
      must_visit: Type.Optional(Type.Array(Type.String(), { description: "Place names that must be visited" })),
      avoid: Type.Optional(Type.Array(Type.String(), { description: "Place names to exclude" })),
    }),
    async execute(_toolCallId, params, signal) {
      const config = runConfig();
      reserveCall(config.maxToolCalls);
      const data = await callGinTool(config.apiUrl, config.token, "suggest_itinerary", params, config.timeoutMs, signal);
      return { content: [{ type: "text", text: JSON.stringify(data) }], details: data };
    },
  });
}
