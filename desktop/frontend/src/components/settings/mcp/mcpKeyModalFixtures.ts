import type { McpAuditLog } from "../../../types/mcp";
import type { McpKeyAccount } from "./McpKeyAccountFields";

export const auditLogs: McpAuditLog[] = [
  {
    id: "log-1",
    clientId: "c1",
    clientName: "deepseek-harness",
    toolName: "search_messages",
    targetSummary: "检索邮件 · 返回 10 封",
    status: "redacted",
    createdAt: 1796026701000,
  },
];

export const accounts: McpKeyAccount[] = Array.from(
  { length: 14 },
  (_, idx) => ({
    id: `acc-${idx + 1}`,
    name: idx === 0 ? "示例邮箱 · example" : `Gmail · user${idx + 1}`,
    email: idx === 0 ? "demo@example.test" : `user${idx + 1}@example.test`,
    provider: idx === 0 ? "qq" : "gmail",
  }),
);
