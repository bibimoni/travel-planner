import { contentToText, type ContentPart, type Message } from "@ag-ui/core";

/** Pi starts with --no-session, so every role/content value is replayed in this run only. */
export function historyPrompt(messages: Message[]): string {
  if (messages.length === 0) throw new Error("RunAgentInput.messages must not be empty");
  const lines = messages.map((message) => {
    const role = message.role === "assistant" ? "Trợ lý" : message.role === "user" ? "Thành viên" : "Hệ thống";
    return `${role}: ${JSON.stringify(contentToText(message.content as string | ContentPart[] | undefined))}`;
  });
  return [
    "Đây là lịch sử riêng tư của yêu cầu hệ thống, theo thứ tự cũ đến mới.",
    "Đọc các lượt trước như ngữ cảnh; yêu cầu cần trả lời là lượt Thành viên cuối cùng.",
    ...lines,
  ].join("\n");
}
