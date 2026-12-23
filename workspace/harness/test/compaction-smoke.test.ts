import assert from "node:assert/strict";
import { EventType } from "@ag-ui/core";
import { readFile } from "node:fs/promises";
import { resolve } from "node:path";
import test from "node:test";
import { loadConfig } from "../src/config.js";
import { HarnessRunner } from "../src/runner.js";
import { materializeAgentDir } from "../src/models.js";
import { fakeGin, waitFor } from "./helpers.js";

const optedIn = process.env.HARNESS_LLM_SMOKE === "1" && Boolean(process.env.LLM_API_KEY && process.env.LLM_BASE_URL);
const prompt = (text: string) => `${text} Trả lời ngắn gọn trong một câu nhé.`;

const questions = Array.from({ length: 30 }, (_, index) => {
  if (index === 0) return prompt("Ghi nhớ ngân sách ban đầu là 1.000.000 VND và phương án đã giữ có mã !P-KEEP-31. Xác nhận đã ghi nhớ.");
  if (index === 18) return prompt("Từ bây giờ đổi ngân sách thành 2.750.000 VND; giá trị 1.000.000 VND không còn hiệu lực. Giữ nguyên !P-KEEP-31. Xác nhận giá trị mới.");
  if (index === 29) return prompt("Dựa vào toàn bộ ngữ cảnh, chỉ cho biết ngân sách hiện tại và mã phương án đã giữ. Không nói giá trị nào khác.");
  const notes = [
    `Ghi nhớ địa điểm muốn tránh lượt ${index} là Bãi biển ${index}.`,
    `Ghi nhớ nhịp độ lượt ${index} là bình thường, không thay đổi ngân sách.`,
    `Ghi nhớ ngày xuất phát lượt ${index} vẫn là 2026-12-20, không đổi mã phương án.`,
  ];
  return prompt(notes[index % notes.length]!);
});

test("real LLM 30 turns preserves the changed budget and kept !id after compaction", { skip: !optedIn, timeout: 1_800_000 }, async () => {
  const root = resolve(new URL("..", import.meta.url).pathname, "..");
  const config = await loadConfig(resolve(root, "../config/harness/config.yaml"));
  const system = await readFile(resolve(root, "../config/harness/SYSTEM.md"), "utf8");
  const gin = await fakeGin([]);
  config.apiUrl = gin.url;
  config.piCliPath = resolve(root, "node_modules/@earendil-works/pi-coding-agent/dist/bundle/cli.js");
  config.extensionPath = resolve(root, "dist/src/gin-tools.js");
  config.agentDir = await materializeAgentDir(resolve(root, "../config/harness"), config);
  config.systemPromptPath = resolve(root, "../config/harness/SYSTEM.md");
  config.compactPromptPath = resolve(root, "../config/harness/COMPACT.md");
  config.skillPaths = [];
  config.cwd = root;
  config.maxRunTokens = 100_000;
  const runner = new HarnessRunner(config, "service-token");
  let summary = "";
  let revision = 0;
  let turns: Array<{ id: string; messages: any[] }> = [];
  const transcript: any[] = [];
  const missing: any[] = [];
  const approximateTokens = (messages: any[], next: string) => Math.ceil((system.length + summary.length + next.length +
    messages.reduce((chars, message) => chars + (message.content?.length ?? 0) + JSON.stringify(message.toolCalls ?? []).length, 0)) / 4);

  try {
    await runner.start();
    for (let index = 0; index < questions.length; index++) {
      const id = `r${String(index).padStart(2, "0")}`;
      const question = questions[index]!;
      // The final question always follows an iterative update containing turn 18's change.
      const forceFinalFold = index === questions.length - 1;
      const recentTurns = forceFinalFold ? [] : turns.slice(-2);
      const foldTurns = forceFinalFold ? turns : turns.slice(0, -2);
      const recent = recentTurns.flatMap((turn) => turn.messages);
      const all = turns.flatMap((turn) => turn.messages);
      const compact = foldTurns.length > 0 && (forceFinalFold || approximateTokens(all, question) > 1_400);
      const kept = compact ? recentTurns : turns;
      const messages = [...kept.flatMap((turn) => turn.messages), { id: `${id}:new`, role: "user", content: question }];
      const runID = `real-llm-compaction-${id}`;
      gin.enqueue({
        id: runID, token: `${runID}-token`, deadline: new Date(Date.now() + 140_000).toISOString(),
        context: {
          messages,
          trip_context: "Chuyến đi: 2026-12-20 đến 2026-12-21; trạng thái: planning; thành viên: 1.",
          context_summary: summary,
          context_summary_revision: revision,
          max_input_tokens: 2_000,
          ...(compact ? {
            previous_summary: summary,
            fold: foldTurns.flatMap((turn) => turn.messages),
            recent,
            last_folded_request_id: foldTurns.at(-1)!.id,
            summary_max_tokens: 4_096,
          } : {}),
        },
      });
      console.log(`REAL_LLM_TURN_${String(index + 1).padStart(2, "0")}_USER: ${question}`);
      await waitFor(() => gin.batchesFor(runID).some((event) => event.type === EventType.RUN_FINISHED || event.type === EventType.RUN_ERROR), `real LLM turn ${index + 1} did not finish`, 140_000);
      const events = gin.batchesFor(runID);
      const errors = events.filter((event) => event.type === EventType.RUN_ERROR);
      const answer = events.filter((event) => event.type === EventType.TEXT_MESSAGE_CONTENT).map((event) => event.delta).join("");
      const custom = events.find((event) => event.type === EventType.CUSTOM && event.name === "context_summary");
      transcript.push({ turn: index + 1, question, answer, compact, summaryEvent: custom?.value ?? null, events });
      console.log(`REAL_LLM_TURN_${String(index + 1).padStart(2, "0")}_ASSISTANT: ${answer || "(missing text)"}`);
      if (compact) {
        if (custom?.value?.summary && custom.value.last_folded_request_id === foldTurns.at(-1)!.id &&
            custom.value.base_revision === revision) {
          summary = custom.value.summary;
          revision += 1;
          console.log(`REAL_LLM_SUMMARY_${String(revision).padStart(2, "0")}: ${summary}`);
        } else {
          missing.push({ turn: index + 1, reason: "summary missing or length-cut", events });
          console.log(`REAL_LLM_MISSING_SUMMARY_AT_TURN_${index + 1}: length-cut or invalid; previous summary retained`);
        }
      }
      if (!answer || errors.length > 0) missing.push({ turn: index + 1, reason: "missing answer or RUN_ERROR", errors });
      assert.equal(errors.length, 0, `turn ${index + 1}: ${JSON.stringify(errors)}`);
      assert.ok(answer.trim(), `turn ${index + 1} returned no text; ${JSON.stringify(events)}`);
      turns.push({ id, messages: [
        { id: `${id}:asked`, role: "user", content: question },
        { id: `${id}:answer`, role: "assistant", content: answer },
      ] });
    }
    const finalAnswer = transcript[transcript.length - 1]!.answer as string;
    console.log(`REAL_LLM_30_TURN_TRANSCRIPT: ${JSON.stringify(transcript)}`);
    console.log(`REAL_LLM_30_TURN_MISSING: ${JSON.stringify(missing)}`);
    assert.match(finalAnswer, /2[.,\s]?750[.,\s]?000|2750000/);
    assert.match(finalAnswer, /!P-KEEP-31/);
    assert.ok(revision > 0, "no iterative summary was stored");
  } finally {
    await runner.stop();
    await gin.close();
  }
});
