import {
  useLayoutEffect,
  useState,
  type CSSProperties,
  type RefObject,
} from "react";
import type { ViewportMode } from "../../state/useViewportMode";
import { MIN_AI_WIDTH } from "../ai/aiPanelWidth";
import { useAiPanelResize } from "../ai/useAiPanelResize";
import {
  DEFAULT_MAIL_LIST_WIDTH,
  useMailListLayout,
} from "./useMailListLayout";
import { useSidebarLayout } from "./useSidebarLayout";

const MIN_READER_WIDTH = 340;
const initialSize = {
  width: Infinity,
  gap: 4,
  defaultList: DEFAULT_MAIL_LIST_WIDTH,
  dockedReader: 480,
};

export function useWorkspaceStageLayout(
  stageRef: RefObject<HTMLDivElement | null>,
  viewport: ViewportMode,
  enabled: boolean,
  dockAi: boolean,
  aiOpen: boolean,
) {
  const sidebar = useSidebarLayout(viewport, enabled);
  const [size, setSize] = useState(initialSize);

  useLayoutEffect(() => {
    const stage = stageRef.current;
    if (!stage || !enabled) return;
    // 舞台保留 CSS 断点默认值，用户宽度只写入下一级网格，避免反向影响测量。
    const measure = () => {
      const width = stage.clientWidth;
      if (!width) return;
      const style = getComputedStyle(stage);
      const px = (name: string, fallback: number) => {
        const value = Number.parseFloat(style.getPropertyValue(name));
        return Number.isFinite(value) ? value : fallback;
      };
      setSize({
        width,
        gap: px("--workspace-column-gap", initialSize.gap),
        defaultList: px("--mail-list-width", initialSize.defaultList),
        dockedReader: px("--ai-min-reader-width", initialSize.dockedReader),
      });
    };
    measure();
    const observer = new ResizeObserver(measure);
    observer.observe(stage);
    return () => observer.disconnect();
  }, [stageRef, enabled]);

  // 先给阅读区和停靠面板留出下限，再用列表的实际宽度计算 AI 面板上限。
  const sheet = size.width - sidebar.effectiveWidth - size.gap;
  const dockedSpace = sheet - size.dockedReader - size.gap;
  const mailList = useMailListLayout(
    size.defaultList,
    dockAi && aiOpen ? dockedSpace - MIN_AI_WIDTH : sheet - MIN_READER_WIDTH,
  );
  const aiPanel = useAiPanelResize(
    dockAi ? dockedSpace - mailList.effectiveWidth : size.width - 16,
  );
  const gridStyle = {
    "--mail-sidebar-width": `${sidebar.effectiveWidth}px`,
    "--mail-list-width": `${mailList.effectiveWidth}px`,
  } as CSSProperties;

  return { sidebar, mailList, aiPanel, gridStyle };
}
