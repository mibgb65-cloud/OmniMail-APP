import assert from "node:assert/strict";
import { test } from "node:test";
import {
  buildLocalAPIExample,
  buildMcpClientSnippet,
  normalizeMcpEndpointUrl,
} from "./mcpSnippets.ts";

test("HTTP API 示例按权限选路径并始终使用回环与密钥占位符", () => {
  assert.match(
    buildLocalAPIExample("http://127.0.0.1:44999/api/v1", true),
    /127\.0\.0\.1:44999\/api\/v1\/messages.*Bearer YOUR_OMNIMAIL_API_TOKEN/,
  );
  assert.match(
    buildLocalAPIExample("https://example.invalid/api/v1", false),
    /127\.0\.0\.1:42891\/api\/v1\/threads\/MAIL_OR_THREAD_ID.*Bearer YOUR_OMNIMAIL_API_TOKEN/,
  );
});

test("强制将非回环或非法端口归一化至 127.0.0.1 安全端点", () => {
  assert.equal(normalizeMcpEndpointUrl(45000), "http://127.0.0.1:45000/mcp");
  assert.equal(
    normalizeMcpEndpointUrl("http://localhost:43111/mcp/"),
    "http://127.0.0.1:43111/mcp",
  );
  assert.equal(
    normalizeMcpEndpointUrl("http://0.0.0.0:42891/mcp"),
    "http://127.0.0.1:42891/mcp",
  );
  assert.equal(
    normalizeMcpEndpointUrl("https://evil.example.com/mcp"),
    "http://127.0.0.1:42891/mcp",
  );
  assert.equal(normalizeMcpEndpointUrl(80), "http://127.0.0.1:42891/mcp");
});

test("生成 Claude Code / Codex / Cursor / 通用 HTTP 四类合法 JSON 接入片段", () => {
  const token = "om_mcp_personal.8f3a1122334492c4";

  const claude = buildMcpClientSnippet(
    "claude_code",
    "http://127.0.0.1:42891/mcp",
    token,
  );
  const claudeObj = JSON.parse(claude.json) as {
    mcpServers: {
      omnimail: {
        type: string;
        url: string;
        headers: { Authorization: string };
      };
    };
  };
  assert.equal(claudeObj.mcpServers.omnimail.type, "http");
  assert.equal(claudeObj.mcpServers.omnimail.url, "http://127.0.0.1:42891/mcp");
  assert.equal(
    claudeObj.mcpServers.omnimail.headers.Authorization,
    `Bearer ${token}`,
  );

  const deepseek = buildMcpClientSnippet(
    "deepseek",
    "http://127.0.0.1:42891/mcp",
    token,
  );
  assert.ok(deepseek.comment.includes("DeepSeek Harness"));
  assert.ok(deepseek.json.includes('"type": "http"'));

  const codex = buildMcpClientSnippet(
    "codex",
    "http://127.0.0.1:42899/mcp",
    token,
  );
  const codexObj = JSON.parse(codex.json) as {
    mcpServers: { omnimail: { transport: string; url: string } };
  };
  assert.equal(codexObj.mcpServers.omnimail.transport, "streamable-http");
  assert.equal(codexObj.mcpServers.omnimail.url, "http://127.0.0.1:42899/mcp");

  const cursor = buildMcpClientSnippet(
    "cursor",
    "http://127.0.0.1:42891/mcp",
    token,
  );
  const cursorObj = JSON.parse(cursor.json) as {
    mcpServers: {
      omnimail: { url: string; headers: { Authorization: string } };
    };
  };
  assert.equal(cursorObj.mcpServers.omnimail.url, "http://127.0.0.1:42891/mcp");

  const openclaw = buildMcpClientSnippet(
    "openclaw",
    "http://evil.host:9999/mcp",
    "",
  );
  const genericObj = JSON.parse(openclaw.json) as {
    mcpServers: {
      omnimail: {
        type: string;
        url: string;
        headers: { Authorization: string };
      };
    };
  };
  assert.equal(genericObj.mcpServers.omnimail.type, "streamable-http");
  assert.equal(
    genericObj.mcpServers.omnimail.url,
    "http://127.0.0.1:42891/mcp",
  );
  assert.ok(
    genericObj.mcpServers.omnimail.headers.Authorization.includes("Bearer "),
  );
});
