import type {
  AgentEngineStatus,
  AgentKnowledgeScan,
  AgentSkillMeta,
  AgentEngineId,
  SendAgentTurnResult,
} from "../types/agent";

export const DEFAULT_AGENT_SKILLS: AgentSkillMeta[] = [
  {
    id: "triage",
    slash: "/triage",
    title: "整理今日未读邮件",
    description: "汇总紧急客户邮件与待办，在收件箱中标记重点并生成行动清单。",
    prompt: "请检索最新未读邮件并在收件箱高亮紧急事项，生成待办清单。",
  },
  {
    id: "reply-with-library",
    slash: "/reply-with-library",
    title: "参考资料库起草回复",
    description: "根据资料库中的文件核对信息，在写信窗口中起草回复。",
    prompt:
      "请查阅资料库中的相关文件，核对这封邮件里的信息，并在写信窗口中起草回复。",
  },
  {
    id: "schedule",
    slash: "/schedule",
    title: "查日历空闲并附会议邀请",
    description: "结合本地日历查找空闲时段，并自动填入会议邀请卡片。",
    prompt: "请检查日历空闲时段并预填带会议邀请卡的回复草稿。",
  },
  {
    id: "batch-draft",
    slash: "/batch-draft",
    title: "批量起草跟进邮件",
    description:
      "按筛选结果批量生成回复草稿并保存到草稿箱，便于逐封确认后发送。",
    prompt: "请按筛选条件批量生成客户跟进草稿。",
  },
];

export const MOCK_AGENT_ENGINES: AgentEngineStatus[] = [
  {
    id: "codex",
    name: "OpenAI Codex CLI",
    protocolLabel: "本地命令行",
    installed: true,
    version: "v0.173.0",
    authenticated: true,
    credentialMode: "reuse_local",
    statusSummary: "v0.173.0 · 本地连接 · 已登录",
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
    name: "WorkBuddy",
    protocolLabel: "本地命令行 · MCP",
    installed: true,
    version: "v2.189.0",
    authenticated: true,
    credentialMode: "reuse_local",
    statusSummary: "v2.189.0 · 腾讯混元 / DeepSeek · 已登录",
    defaultModel: "auto",
    models: [
      {
        id: "auto",
        label: "Auto（自动选择）",
        isDefault: true,
      },
      { id: "deepseek-v3-2-volc", label: "DeepSeek V3.2" },
      { id: "hy4-preview", label: "混元 HY-4 Preview" },
    ],
  },
  {
    id: "agy",
    name: "Antigravity CLI",
    protocolLabel: "本地命令行",
    installed: true,
    version: "v2.0.4",
    authenticated: true,
    credentialMode: "reuse_local",
    statusSummary: "v2.0.4 · 本地连接 · 已登录",
    defaultModel: "gemini-2.5-pro",
    models: [
      { id: "gemini-2.5-pro", label: "Gemini 2.5 Pro", isDefault: true },
      { id: "gemini-2.5-flash", label: "Gemini 2.5 Flash" },
    ],
  },
  {
    id: "claude",
    name: "Claude Code CLI",
    protocolLabel: "本地命令行",
    installed: true,
    version: "v1.0.32",
    authenticated: true,
    credentialMode: "reuse_local",
    statusSummary: "v1.0.32 · 本地连接 · MCP 已配置",
    defaultModel: "sonnet",
    models: [
      { id: "sonnet", label: "Claude Sonnet", isDefault: true },
      { id: "opus", label: "Claude Opus" },
      { id: "haiku", label: "Claude Haiku" },
    ],
  },
  {
    id: "omni",
    name: "Omni AI",
    builtin: true,
    ready: true,
    toolMode: "tools",
    protocolLabel: "Omni AI",
    credentialMode: "reuse_local",
    installed: false,
    authenticated: false,
    statusSummary: "Omni AI",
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
  engine: AgentEngineId;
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
      content: "已收到你的请求。",
      toolTraces: [],
      status: "completed",
      createdAt: now + 1,
    },
  };
}
