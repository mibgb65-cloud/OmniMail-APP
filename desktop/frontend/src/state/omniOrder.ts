import type { AgentTurnDeltaEvent, CodexProgress } from "../types/agent";

export type OmniOrder = Pick<
  NonNullable<CodexProgress["omni"]>,
  "seq" | "streamSeq"
>;

// 同一步内的正文使用临时序号。下一个已保存的步骤始终优先。
export function compareOmniOrder(a?: OmniOrder | null, b?: OmniOrder | null) {
  return (
    (a?.seq ?? -1) - (b?.seq ?? -1) || (a?.streamSeq ?? 0) - (b?.streamSeq ?? 0)
  );
}

// 清除记忆时旧消息只更新进度。空字符串快照则表示清除正在显示的正文。
export function isOmniProgressOnly(event: AgentTurnDeltaEvent) {
  return (
    !!event.progress?.omni &&
    event.contentSnapshot == null &&
    !event.contentDelta
  );
}
