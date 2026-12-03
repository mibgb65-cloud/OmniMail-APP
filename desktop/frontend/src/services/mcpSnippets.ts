import type { McpClientKey, McpClientPreset } from "../types/mcp.ts";

export type McpSnippetPreset =
  "claude_code" | "deepseek" | "codex" | "cursor" | "generic";

export function normalizeMcpEndpointUrl(
  endpointOrPort?: string | number,
): string {
  if (typeof endpointOrPort === "number") {
    const p =
      endpointOrPort >= 1024 && endpointOrPort <= 65535
        ? Math.floor(endpointOrPort)
        : 42891;
    return `http://127.0.0.1:${p}/mcp`;
  }
  const raw = (endpointOrPort ?? "").trim();
  const m = /^https?:\/\/(?:127\.0\.0\.1|localhost):(\d{4,5})\/mcp\/?$/i.exec(
    raw,
  );
  if (m) {
    const p = Number(m[1]);
    if (p >= 1024 && p <= 65535) return `http://127.0.0.1:${p}/mcp`;
  }
  return "http://127.0.0.1:42891/mcp";
}

export function buildLocalAPIExample(
  endpoint: string,
  canSearch: boolean,
): string {
  const mcpEndpoint = normalizeMcpEndpointUrl(
    endpoint.replace(/\/api\/v1\/?$/, "/mcp"),
  );
  const path = canSearch ? "/messages" : "/threads/MAIL_OR_THREAD_ID";
  const url = mcpEndpoint.replace(/\/mcp$/, `/api/v1${path}`);
  return `curl "${url}" -H "Authorization: Bearer YOUR_OMNIMAIL_API_TOKEN"`;
}

export function buildKeySetupExample(key: McpClientKey, endpoint: string) {
  return key.transport === "api"
    ? {
        json: buildLocalAPIExample(endpoint, key.scopes.includes("read_meta")),
        comment: "",
      }
    : buildMcpClientSnippet(key.preset, endpoint, "");
}

export function buildMcpClientSnippet(
  preset: McpClientPreset | McpSnippetPreset,
  endpointUrl: string,
  tokenOrPlaceholder: string,
): { comment: string; json: string } {
  const safeUrl = normalizeMcpEndpointUrl(endpointUrl);
  const safeTok = (tokenOrPlaceholder || "<YOUR_OMNIMAIL_MCP_TOKEN>").trim();
  const bearer = `Bearer ${safeTok}`;
  const kind: McpSnippetPreset =
    preset === "codex" ||
    preset === "cursor" ||
    preset === "claude_code" ||
    preset === "deepseek"
      ? preset
      : "generic";

  if (kind === "claude_code" || kind === "deepseek") {
    return {
      comment:
        kind === "deepseek"
          ? "// DeepSeek Harness 本地 HTTP MCP 配置"
          : "// ~/.claude.json 或项目 .mcp.json",
      json: JSON.stringify(
        {
          mcpServers: {
            omnimail: {
              type: "http",
              url: safeUrl,
              headers: { Authorization: bearer },
            },
          },
        },
        null,
        2,
      ),
    };
  }
  if (kind === "cursor") {
    return {
      comment: "// ~/.cursor/mcp.json",
      json: JSON.stringify(
        {
          mcpServers: {
            omnimail: {
              url: safeUrl,
              headers: { Authorization: bearer },
            },
          },
        },
        null,
        2,
      ),
    };
  }
  if (kind === "codex") {
    return {
      comment: "// Codex / OpenAI Agents Streamable HTTP MCP",
      json: JSON.stringify(
        {
          mcpServers: {
            omnimail: {
              transport: "streamable-http",
              url: safeUrl,
              headers: { Authorization: bearer },
            },
          },
        },
        null,
        2,
      ),
    };
  }
  return {
    comment: "// 通用 Streamable HTTP MCP (OpenClaw / 自定义客户端)",
    json: JSON.stringify(
      {
        mcpServers: {
          omnimail: {
            type: "streamable-http",
            url: safeUrl,
            headers: { Authorization: bearer },
          },
        },
      },
      null,
      2,
    ),
  };
}
