import type {
  AgentEngineStatus,
  AgentKnowledgeScan,
  AgentSkillMeta,
  LocalCliEngineId,
  SendAgentTurnResult,
} from "../types/agent";

export const DEFAULT_AGENT_SKILLS: AgentSkillMeta[] = [
  {
    id: "triage",
    slash: "/triage",
    title: "今日未读智能分拣",
    description: "聚合紧急客户邮件与待办，在收件箱高亮并生成行动清单",
    prompt: "请检索最新未读邮件并在收件箱高亮紧急事项，生成待办清单。",
  },
  {
    id: "reply-with-kb",
    slash: "/reply-with-kb",
    title: "结合知识库拟稿弹窗",
    description: "检索挂载目录报价/FAQ 事实，自动打开写信窗填入带依据的正文",
    prompt: "请结合知识库核对当前邮件事实，并弹出写信窗预填回复。",
  },
  {
    id: "schedule",
    slash: "/schedule",
    title: "查日历空闲并附会议邀请",
    description: "联动本地日历检测空闲时段，自动预填内联会议邀请卡",
    prompt: "请检查日历空闲时段并预填带会议邀请卡的回复草稿。",
  },
  {
    id: "batch-draft",
    slash: "/batch-draft",
    title: "客户跟进批量草稿队列",
    description: "按筛选结果批量生成定制化草稿入草稿箱，逐封可视化审阅发送",
    prompt: "请按筛选条件批量生成定制化客户跟进草稿。",
  },
];

export const MOCK_AGENT_ENGINES: AgentEngineStatus[] = [
  {
    id: "codex",
    name: "OpenAI Codex CLI",
    protocolLabel: "codex app-server",
    installed: true,
    version: "v0.173.0",
    authenticated: true,
    credentialMode: "reuse_local",
    statusSummary: "v0.173.0 · JSON-RPC stdio · 已登录",
    defaultModel: "gpt-5.4",
    models: [
      {
        id: "gpt-5.4",
        label: "GPT-5.4",
        isDefault: true,
        efforts: ["low", "medium", "high", "xhigh"],
        defaultEffort: "medium",
      },
      { id: "gpt-5.4-mini", label: "GPT-5.4 Mini" },
    ],
  },
  {
    id: "codebuddy",
    name: "WorkBuddy / CodeBuddy",
    protocolLabel: "stream-json · MCP",
    installed: true,
    version: "v2.189.0",
    authenticated: true,
    credentialMode: "reuse_local",
    statusSummary: "v2.189.0 · 腾讯混元/DeepSeek · 凭据已就绪",
    defaultModel: "auto",
    models: [
      {
        id: "auto",
        label: "Auto · 智能路由 (auto)",
        isDefault: true,
      },
      { id: "deepseek-v3-2-volc", label: "DeepSeek V3.2" },
      { id: "hy4-preview", label: "混元 HY-4 Preview" },
    ],
  },
  {
    id: "agy",
    name: "Antigravity CLI",
    protocolLabel: "agy acp",
    installed: true,
    version: "v2.0.4",
    authenticated: true,
    credentialMode: "reuse_local",
    statusSummary: "v2.0.4 · 原生 ACP JSON-RPC 2.0 · 凭据已就绪",
    defaultModel: "gemini-2.5-pro",
    models: [
      { id: "gemini-2.5-pro", label: "Gemini 2.5 Pro", isDefault: true },
      { id: "gemini-2.5-flash", label: "Gemini 2.5 Flash" },
    ],
  },
  {
    id: "claude",
    name: "Claude Code CLI",
    protocolLabel: "stream-json",
    installed: true,
    version: "v1.0.32",
    authenticated: true,
    credentialMode: "reuse_local",
    statusSummary: "v1.0.32 · 双向 NDJSON + --mcp-config 0600 注入",
    defaultModel: "sonnet",
    models: [
      { id: "sonnet", label: "Claude Sonnet", isDefault: true },
      { id: "opus", label: "Claude Opus" },
      { id: "haiku", label: "Claude Haiku" },
    ],
  },
];

export function emptyKnowledgeScan(): AgentKnowledgeScan {
  return {
    dir: "",
    name: "",
    docCount: 0,
    mdCount: 0,
    pdfCount: 0,
    txtCount: 0,
    csvCount: 0,
    skills: DEFAULT_AGENT_SKILLS,
  };
}

export function buildMockTurnResult(input: {
  sessionId: string;
  engine: LocalCliEngineId;
  prompt: string;
  skillId?: string;
}): SendAgentTurnResult {
  const now = Date.now();
  const sessionId = input.sessionId || `agsess-${now}`;
  return {
    session: {
      id: sessionId,
      engine: input.engine,
      title: input.prompt.slice(0, 24),
      remoteSessionId: "",
      kbDir: "",
      createdAt: now,
      updatedAt: now,
    },
    userTurn: {
      id: `turn-u-${now}`,
      sessionId,
      role: "user",
      skillId: input.skillId,
      content: input.prompt,
      toolTraces: [],
      status: "completed",
      createdAt: now,
    },
    assistantTurn: {
      id: `turn-a-${now}`,
      sessionId,
      role: "assistant",
      skillId: input.skillId,
      content: "已收到你的邮件协同指令。",
      toolTraces: [],
      status: "completed",
      createdAt: now + 1,
    },
  };
}
