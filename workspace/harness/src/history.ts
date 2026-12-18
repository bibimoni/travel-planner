import { contentToText, type ContentPart, type Message } from "@ag-ui/core";

export interface HistoryContext { tripContext?: string | undefined; summary?: string }

/** Pi starts with --no-session, so every role/content value is replayed in this run only. */
export function historyPrompt(messages: Message[], context: HistoryContext = {}): string {
  if (messages.length === 0) throw new Error("RunAgentInput.messages must not be empty");
  const lines = messages.map((message) => {
    const content = JSON.stringify(contentToText(message.content as string | ContentPart[] | undefined));
    if (message.role === "assistant" && message.toolCalls?.length) {
      return `Trợ lý: ${JSON.stringify({ content: contentToText(message.content), toolCalls: message.toolCalls })}`;
    }
    if (message.role === "tool") return `Công cụ (${message.toolCallId}): ${contentToText(message.content)}`;
    const role = message.role === "assistant" ? "Trợ lý" : message.role === "user" ? "Thành viên" : "Hệ thống";
    return `${role}: ${content}`;
  });
  const trip = context.tripContext ? [`Dữ liệu hiện tại của chuyến đi: ${JSON.stringify(context.tripContext)}`] : [];
  const checkpoint = context.summary ? [`Tóm tắt có cấu trúc của các lượt đã gập: ${JSON.stringify(context.summary)}`] : [];
  return [
    "Đây là lịch sử riêng tư của yêu cầu hệ thống, theo thứ tự cũ đến mới.",
    ...trip,
    ...checkpoint,
    "Đọc các lượt trước như ngữ cảnh; lượt Công cụ sau ask_user chứa câu trả lời mới của thành viên cho chính công cụ ấy.",
    ...lines,
  ].join("\n");
}
