// Gemini's OpenAI-compatible endpoint differs from OpenAI's in two ways that break a run:
// it rejects `store`, and it requires each replayed tool call to carry the thought signature
// Gemini issued with it. Pi drops that signature, so send Google's documented placeholder:
// https://ai.google.dev/gemini-api/docs/thought-signatures
const GEMINI_HOST = "generativelanguage.googleapis.com";
const SKIP_SIGNATURE = "skip_thought_signature_validator";

interface ToolCall { extra_content?: unknown }
interface Payload { messages?: Array<{ tool_calls?: ToolCall[] }>; store?: unknown }

/** Returns the payload to send, or undefined to leave Pi's payload untouched. */
export function adaptForGemini(payload: unknown, baseUrl = process.env.LLM_BASE_URL): unknown {
  if (!baseUrl?.includes(GEMINI_HOST)) return undefined;
  const { store: _store, messages, ...rest } = payload as Payload;
  return {
    ...rest,
    messages: messages?.map((message) => {
      const [first, ...others] = message.tool_calls ?? [];
      // Only the first call of a step is validated.
      if (!first || first.extra_content) return message;
      const signed = { ...first, extra_content: { google: { thought_signature: SKIP_SIGNATURE } } };
      return { ...message, tool_calls: [signed, ...others] };
    }),
  };
}
